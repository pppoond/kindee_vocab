package main

import (
	"flag"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strings"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type publicWordRow struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey;column:id"`
	Word      string    `gorm:"column:word"`
	Type      *string   `gorm:"column:type"`
	Meaning   string    `gorm:"column:meaning"`
	V2        *string   `gorm:"column:v2"`
	V3        *string   `gorm:"column:v3"`
	Example   *string   `gorm:"column:example"`
	Category  string    `gorm:"column:category"`
	CEFRLevel *string   `gorm:"column:cefr_level"`
}

func (publicWordRow) TableName() string {
	return "public_word_bank"
}

type seedWord struct {
	Word      string
	Type      string
	Meaning   string
	V2        string
	V3        string
	Example   string
	CEFRLevel string
}

const targetCategory = "stories"

// Curated Thai translations for every missing word found in interactive stories
var storyVocabWords = []seedWord{
	// Core function words & irregular forms
	{"am", "verb", "เป็น, อยู่, คือ (ใช้กับ I)", "was", "been", "I am ready to start learning English today.", "A1"},
	{"an", "determiner", "หนึ่ง, อันหนึ่ง (ใช้นำหน้าคำนามขึ้นต้นเสียงสระ)", "", "", "She ordered an espresso and a slice of cake.", "A1"},
	{"was", "verb", "เป็น, อยู่, คือ (รูปอดีตของ am/is)", "", "", "The street was quiet after the rain stopped.", "A1"},
	{"were", "verb", "เป็น, อยู่, คือ (รูปอดีตของ are)", "", "", "There were only twenty minutes left until departure.", "A1"},
	{"had", "verb", "มี, เคยได้ทำ (รูปอดีตของ have)", "", "", "She had planned to visit a temple in the morning.", "A1"},
	{"woke", "verb", "ตื่นนอน (รูปอดีตของ wake)", "woke", "woken", "Mint woke up early to the soft sound of rain.", "A1"},
	{"began", "verb", "เริ่มต้น (รูปอดีตของ begin)", "began", "begun", "Panic began to rise when she couldn't find her ticket.", "A1"},
	{"chose", "verb", "เลือก (รูปอดีตของ choose)", "chose", "chosen", "He chose a seat near the window.", "A2"},
	{"froze", "verb", "หยุดนิ่ง, แข็งตัว (รูปอดีตของ freeze)", "froze", "frozen", "Ploy froze in the middle of the hallway.", "B1"},
	{"held", "verb", "ถือ, จับ, จัดขึ้น (รูปอดีตของ hold)", "held", "held", "A polite staff member held up a white boarding pass.", "A2"},
	{"hung", "verb", "แขวน (รูปอดีตของ hang)", "hung", "hung", "Warm lanterns hung beside the wooden door.", "B1"},
	{"paid", "verb", "จ่ายเงิน (รูปอดีตของ pay)", "paid", "paid", "Did you drop this when you paid for your snacks?", "A1"},
	{"toward", "preposition", "มุ่งหน้าไปยัง, ไปทาง", "", "", "She walked quickly toward the departure gate.", "A2"},
	{"o'clock", "adverb", "นาฬิกา (ใช้บอกเวลาตรงชั่วโมง)", "", "", "The cafe opens at ten o'clock at night.", "A1"},
	{"pm", "adverb", "ช่วงบ่ายถึงก่อนเที่ยงคืน (หลังเที่ยงวัน)", "", "", "Our flight arrives at 8:30 pm.", "A1"},

	// Story vocabulary words (curated natural Thai meanings)
	{"alley", "noun", "ตรอก, ซอยเล็กๆ", "", "", "He discovered a cozy cafe tucked inside a narrow alley.", "B1"},
	{"announcement", "noun", "ประกาศ, คำประกาศ", "", "", "An announcement echoed through Terminal 2.", "B1"},
	{"apron", "noun", "ผ้ากันเปื้อน", "", "", "The barista wore a clean dark-green apron.", "B1"},
	{"barista", "noun", "บาริสต้า, พนักงานชงกาแฟ", "", "", "The friendly barista recommended a fresh pour-over coffee.", "B1"},
	{"bean", "noun", "เมล็ดถั่ว, เมล็ดกาแฟ", "", "", "She ordered a sweet red bean cake with her tea.", "A2"},
	{"bench", "noun", "ม้านั่งยาว", "", "", "She set her bag down on a bench to check every pocket.", "A2"},
	{"buzz", "verb", "ส่งเสียงหึ่งๆ, สั่นแจ้งเตือนไม่หยุด", "", "", "His phone kept buzzing with late-night notifications.", "B2"},
	{"cedar", "noun", "ไม้ซีดาร์ (ไม้สนหอม)", "", "", "The fresh scent of wet cedar filled the morning air.", "C1"},
	{"cozy", "adjective", "อบอุ่น, น่านั่ง, สบายเป็นกันเอง", "", "", "She stepped inside and discovered a cozy tea house.", "B1"},
	{"echo", "verb", "ก้องกังวาน, สะท้อนเสียง", "", "", "The boarding call echoed across the airport terminal.", "B2"},
	{"embrace", "verb", "โอบรับ, ยอมรับด้วยความยินดี", "", "", "Sometimes the best memories happen when you embrace the unexpected.", "B2"},
	{"glow", "verb", "เปล่งแสงนวล, เรืองแสง", "", "", "A warm lantern was glowing beside the sliding door.", "B1"},
	{"greet", "verb", "ทักทาย, ต้อนรับ", "", "", "The elderly owner greeted her with a gentle smile.", "A2"},
	{"halfway", "adverb", "ครึ่งทาง, กึ่งกลาง", "", "", "He was halfway through his book when the rain stopped.", "B1"},
	{"hallway", "noun", "ทางเดินในอาคาร, โถงทางเดิน", "", "", "She stopped in the middle of the airport hallway.", "B1"},
	{"intrigue", "verb", "ทำให้สนใจใคร่รู้, ดึงดูดความสนใจ", "", "", "Intrigued by the warm light, he stepped inside the shop.", "C1"},
	{"jazz", "noun", "ดนตรีแจ๊ส", "", "", "Soft jazz music played quietly in the background.", "A2"},
	{"jog", "verb", "วิ่งเหยาะๆ", "", "", "She jogged all the way to Gate C5 just in time.", "B1"},
	{"lantern", "noun", "โคมไฟ", "", "", "A red paper lantern hung outside the traditional tea house.", "B1"},
	{"latte", "noun", "ลาเต้ (กาแฟใส่นม)", "", "", "He ordered a hot latte to warm up on a chilly evening.", "A2"},
	{"matcha", "noun", "มัทฉะ (ชาเขียวผงญี่ปุ่น)", "", "", "Mint ordered a cup of matcha and a sweet red bean cake.", "B1"},
	{"mint", "noun", "สะระแหน่, มินต์", "", "", "Fresh mint leaves add a cool aroma to iced tea.", "A2"},
	{"modest", "adjective", "เรียบง่าย, พอประมาณ, ถ่อมตัว", "", "", "It was a modest little cafe with only six wooden seats.", "B2"},
	{"neighborhood", "noun", "ย่านที่พักอาศัย, ละแวกใกล้เคียง", "", "", "She decided to explore the quiet neighborhood nearby.", "B1"},
	{"nod", "verb", "พยักหน้า", "", "", "The barista smiled and nodded politely.", "B1"},
	{"notification", "noun", "การแจ้งเตือน (บนมือถือ/แอป)", "", "", "He turned off his phone notifications to focus on reading.", "B1"},
	{"panic", "noun", "ความตื่นตระหนก, อาการตกใจสุดขีด", "", "", "Panic began to rise when she realized her ticket was missing.", "B1"},
	{"postcard", "noun", "โปสการ์ด, ไปรษณียบัตร", "", "", "Every corner of the old street looked like a postcard.", "A2"},
	{"productive", "adjective", "มีประสิทธิภาพ, ได้เนื้องานมาก", "", "", "A quiet hour without distractions can be surprisingly productive.", "B2"},
	{"queue", "noun", "แถว, คิว", "", "", "She reached the boarding queue just in time.", "B1"},
	{"raindrop", "noun", "หยดน้ำฝน", "", "", "She watched the raindrops dance on the tiny garden outside.", "B1"},
	{"retrace", "verb", "เดินย้อนกลับไปตามทางเดิม", "", "", "She retraced her steps back toward the duty-free shop.", "C1"},
	{"sanctuary", "noun", "ที่พักพิงอันสงบ, พื้นที่ปลอดภัยทางใจ", "", "", "The tiny midnight cafe felt like a sanctuary from the busy city.", "C1"},
	{"scent", "noun", "กลิ่นหอม, กลิ่นอ่อนๆ", "", "", "The fresh scent of roasted coffee filled the room.", "B2"},
	{"seatbelt", "noun", "เข็มขัดนิรภัย", "", "", "Please fasten your seatbelt before takeoff.", "A2"},
	{"sigh", "verb", "ถอนหายใจ", "", "", "Ploy sighed with huge relief when she found her boarding pass.", "B2"},
	{"sip", "verb", "จิบ (เครื่องดื่ม)", "", "", "He slowly sipped his warm coffee while reading.", "B2"},
	{"snack", "noun", "ของว่าง, ขนมขบเคี้ยว", "", "", "Did you drop your ticket when you paid for your snacks?", "A2"},
	{"temple", "noun", "วัด, วิหาร", "", "", "Although she had planned to visit a crowded temple, she went to a tea house instead.", "A2"},
	{"unfinished", "adjective", "ยังไม่เสร็จ, ค้างคา", "", "", "He finally finished the unfinished novel in his bag.", "B2"},
	{"unhurried", "adjective", "ไม่เร่งรีบ, สบายๆ เนิบนาบ", "", "", "The morning street felt peaceful and unhurried.", "C1"},
	{"vintage", "adjective", "วินเทจ, คลาสสิกแบบย้อนยุค", "", "", "Vintage jazz records lined the shelf behind the counter.", "B2"},
	{"zipper", "noun", "ซิป (กระเป๋า/เสื้อ)", "", "", "She checked every zipper of her carry-on bag.", "B1"},

	// Added from stories 4–8 (core verbs, irregular forms, food, business, travel & life vocab)
	{"is", "verb", "เป็น, อยู่, คือ (ใช้กับ he/she/it)", "was", "been", "This bakery is famous for its butter croissants.", "A1"},
	{"are", "verb", "เป็น, อยู่, คือ (ใช้กับ you/we/they)", "were", "been", "Vendors are already cooking breakfast at six.", "A1"},
	{"has", "verb", "มี (ใช้กับ he/she/it)", "had", "had", "The cat has a soft cushion next to the counter.", "A1"},
	{"last", "adjective", "สุดท้าย, ล่าสุด, ที่แล้ว", "", "", "She took the last tray of bread out of the oven.", "A1"},
	{"took", "verb", "หยิบ, นำ, ใช้เวลา (รูปอดีตของ take)", "took", "taken", "She took the warm bread out of the oven.", "A1"},
	{"ran", "verb", "วิ่ง (รูปอดีตของ run)", "ran", "run", "At first, the shy cat ran away when the door opened.", "A1"},
	{"sat", "verb", "นั่ง (รูปอดีตของ sit)", "sat", "sat", "The cat sat quietly on the doormat.", "A1"},
	{"felt", "verb", "รู้สึก (รูปอดีตของ feel)", "felt", "felt", "She felt sorry for the little stray cat.", "A1"},
	{"made", "verb", "ทำ, สร้าง, ไปทัน (รูปอดีตของ make)", "made", "made", "He was relieved that he had made the final train.", "A1"},
	{"caught", "verb", "จับ, ติดหวัด (รูปอดีตของ catch)", "caught", "caught", "His manager caught a bad cold overnight.", "A2"},
	{"grew", "verb", "เติบโต, เพิ่มขึ้น (รูปอดีตของ grow)", "grew", "grown", "His confidence grew steadily during the presentation.", "A2"},
	{"gone", "verb", "ไป, ผ่านไป (รูป V3 ของ go)", "went", "gone", "Not everything had gone according to his teenage plan.", "A1"},
	{"according", "preposition", "ตาม, ตามที่ (ใช้คู่กับ to: according to)", "", "", "Not everything went according to plan.", "A2"},
	{"aisle", "noun", "ทางเดินระหว่างที่นั่ง (บนเครื่องบิน/รถไฟ/ซูเปอร์มาร์เก็ต)", "", "", "A passenger sitting across the aisle offered to help.", "B1"},
	{"alpine", "adjective", "เกี่ยวกับเทือกเขาแอลป์, บนภูเขาสูง", "", "", "The train glided past mirror-like alpine lakes.", "C1"},
	{"analyze", "verb", "วิเคราะห์", "", "", "He helped analyze the budget before the client meeting.", "B1"},
	{"baht", "noun", "บาท (สกุลเงินไทย)", "", "", "The grilled pork and sticky rice cost fifty baht.", "A1"},
	{"bakery", "noun", "ร้านเบเกอรี่, ร้านขนมปัง", "", "", "The little bakery smelled like fresh butter croissants.", "A2"},
	{"barely", "adverb", "แทบจะไม่, เกือบจะไม่", "", "", "She had a bad cold and could barely speak.", "B1"},
	{"basket", "noun", "ตะกร้า", "", "", "He walked past baskets of bright yellow mangoes.", "A2"},
	{"bold", "adjective", "กล้าหาญ, เด่นชัด, ทะเยอทะยาน", "", "", "The page was filled with the bold dreams of his youth.", "B1"},
	{"carriage", "noun", "ตู้โดยสารรถไฟ", "", "", "He realized he was sitting in the wrong train carriage.", "B2"},
	{"conductor", "noun", "พนักงานตรวจตั๋วบนรถไฟ/รถบัส", "", "", "The ticket conductor inspected his reservation politely.", "B2"},
	{"croissant", "noun", "ครัวซองต์ (ขนมปังเนยสดฝรั่งเศส)", "", "", "She baked a fresh tray of butter croissants every evening.", "A2"},
	{"cross-legged", "adverb", "ขัดสมาธิ", "", "", "He sat cross-legged on the wooden floor to read the letter.", "B2"},
	{"cushion", "noun", "เบาะรองนั่ง, หมอนอิง", "", "", "The cat now sleeps on a soft cushion beside the counter.", "B1"},
	{"delicious", "adjective", "อร่อย", "", "", "The street food smelled delicious in the morning air.", "A1"},
	{"detour", "noun", "การอ้อมเส้นทาง, การออกนอกเส้นทาง", "", "", "Even a stressful detour can turn into a great memory.", "B2"},
	{"dining", "noun", "การรับประทานอาหาร (เช่น dining car = ตู้เสบียง)", "", "", "He sipped hot chocolate in the dining car at sunrise.", "B1"},
	{"doormat", "noun", "พรมเช็ดเท้าหน้าประตู", "", "", "The orange cat sat patiently on the doormat.", "B1"},
	{"dusty", "adjective", "เต็มไปด้วยฝุ่น, มีฝุ่นเกาะ", "", "", "He sorted through dusty cardboard boxes before moving.", "B1"},
	{"eighteen-year-old", "adjective", "อายุสิบแปดปี", "", "", "He found a letter written by his eighteen-year-old self.", "A2"},
	{"endure", "verb", "อดทนผ่านพ้น (ความยากลำบาก)", "", "", "He endured seasons of self-doubt before achieving his goals.", "B2"},
	{"english", "noun", "ภาษาอังกฤษ", "", "", "One of his dreams was to speak English fluently.", "A1"},
	{"exhausted", "adjective", "เหนื่อยล้าหมดแรง", "", "", "Exhausted from sightseeing, he rushed onto the night train.", "B1"},
	{"fluently", "adverb", "อย่างคล่องแคล่ว (ภาษา)", "", "", "Daily practice helped him speak English fluently.", "B1"},
	{"frown", "verb", "ขมวดคิ้ว", "", "", "The conductor inspected the ticket and frowned gently.", "B2"},
	{"glide", "verb", "แล่นไปอย่างนุ่มนวล, ลื่นไหล", "", "", "By sunrise, the train was gliding past snow-covered peaks.", "B2"},
	{"inspect", "verb", "ตรวจสอบอย่างละเอียด", "", "", "A ticket conductor inspected his reservation carefully.", "B2"},
	{"lime", "noun", "มะนาว", "", "", "Fresh green limes were stacked in woven baskets.", "A2"},
	{"mango", "noun", "มะม่วง", "", "", "He bought two ripe yellow mangoes for his mother.", "A1"},
	{"meaningful", "adjective", "มีความหมาย, มีคุณค่า", "", "", "He wanted to spend his career on meaningful work.", "B2"},
	{"meow", "verb", "ร้องเหมียว (เสียงแมว)", "", "", "The shy orange cat never meowed loudly.", "A2"},
	{"messy", "adjective", "ยุ่งเหยิง, ไม่เป็นระเบียบ", "", "", "Across the envelope was his own messy handwriting.", "B1"},
	{"mirror-like", "adjective", "ใสเรียบราวกับกระจก", "", "", "The train passed mirror-like alpine lakes at dawn.", "C1"},
	{"overnight", "adverb", "ข้ามคืน, ตลอดคืน", "", "", "She caught a bad cold overnight and lost her voice.", "B1"},
	{"percent", "noun", "เปอร์เซ็นต์, ร้อยละ", "", "", "The new feature reduced wait times by forty percent.", "A2"},
	{"perfection", "noun", "ความสมบูรณ์แบบ", "", "", "He wrote the letter not to demand perfection from himself.", "B2"},
	{"pineapple", "noun", "สับปะรด", "", "", "Sweet pineapples and mangoes filled the fruit stall.", "A1"},
	{"pork", "noun", "เนื้อหมู", "", "", "He bought grilled pork skewers with warm sticky rice.", "A2"},
	{"relieved", "adjective", "โล่งใจ, โล่งอก", "", "", "He felt relieved that he had caught the final train.", "B1"},
	{"ripe", "adjective", "สุก (ผลไม้)", "", "", "He picked two ripe mangoes from the market stall.", "B1"},
	{"second", "noun", "วินาที, ลำดับที่สอง", "", "", "He rushed onto the train just seconds before the doors shut.", "A1"},
	{"self-doubt", "noun", "ความสงสัยในความสามารถของตัวเอง", "", "", "Everyone goes through moments of self-doubt when learning.", "C1"},
	{"skewer", "noun", "ไม้เสียบ (อาหารปิ้งย่าง)", "", "", "Grilled pork skewers are a favorite Thai street food.", "B2"},
	{"sniff", "verb", "ดมกลิ่น", "", "", "The cat sniffed her hand carefully before coming closer.", "B1"},
	{"snow-covered", "adjective", "ปกคลุมไปด้วยหิมะ", "", "", "They admired the snow-covered peaks through the train window.", "B2"},
	{"stall", "noun", "แผงลอย, ร้านแผงขายของ", "", "", "He stopped at a small food stall near the corner.", "B1"},
	{"stressful", "adjective", "น่าเครียด, กดดัน", "", "", "A stressful travel mix-up turned into a heartwarming memory.", "B1"},
	{"sunrise", "noun", "พระอาทิตย์ขึ้น, ยามรุ่งอรุณ", "", "", "By sunrise, the night train had crossed into Switzerland.", "B1"},
	{"swiss", "adjective", "ชาวสวิส, ของประเทศสวิตเซอร์แลนด์", "", "", "A kind Swiss passenger offered to guide him to the platform.", "A2"},
	{"switzerland", "noun", "ประเทศสวิตเซอร์แลนด์", "", "", "His night train was heading toward Switzerland.", "A2"},
	{"teenage", "adjective", "วัยรุ่น", "", "", "Not everything went according to his teenage plan.", "B1"},
	{"thai", "adjective", "ไทย, ชาวไทย, ภาษาไทย", "", "", "He ordered a tall cup of Thai iced tea with less sugar.", "A1"},
	{"timeline", "noun", "กรอบเวลา, แผนกำหนดการ", "", "", "The client praised the clear data and practical timeline.", "B2"},
	{"tray", "noun", "ถาด", "", "", "She pulled the last tray of croissants out of the oven.", "B1"},
	{"tremble", "verb", "สั่น (ด้วยความตื่นเต้นหรือกลัว)", "", "", "His hands trembled slightly during the first two minutes.", "B2"},
	{"tuck", "verb", "สอด, เก็บซุกไว้", "", "", "The old envelope was tucked inside his yearbook.", "B2"},
	{"tuna", "noun", "ปลาทูน่า", "", "", "She placed a few pieces of plain tuna beside the door.", "A2"},
	{"twenty-eight", "number", "ยี่สิบแปด (28)", "", "", "Do not open this letter until you are twenty-eight.", "A1"},
	{"yearbook", "noun", "หนังสือรุ่น (โรงเรียน/มหาวิทยาลัย)", "", "", "He found the envelope tucked inside his high school yearbook.", "B1"},
}

func strPtr(s string) *string {
	v := strings.TrimSpace(s)
	if v == "" {
		return nil
	}
	return &v
}

func buildCandidates(word string) []string {
	seen := map[string]bool{}
	var list []string
	add := func(w string) {
		w = strings.TrimSpace(w)
		if len(w) < 2 || seen[w] {
			return
		}
		seen[w] = true
		list = append(list, w)
	}
	add(word)
	if strings.HasSuffix(word, "'s") || strings.HasSuffix(word, "’s") {
		add(strings.TrimSuffix(strings.TrimSuffix(word, "'s"), "’s"))
	}
	if strings.HasSuffix(word, "ies") && len(word) > 4 {
		add(word[:len(word)-3] + "y")
	}
	if strings.HasSuffix(word, "es") && len(word) > 3 {
		add(word[:len(word)-2])
		add(word[:len(word)-1])
	}
	if strings.HasSuffix(word, "s") && len(word) > 3 && !strings.HasSuffix(word, "ss") {
		add(word[:len(word)-1])
	}
	if strings.HasSuffix(word, "ied") && len(word) > 4 {
		add(word[:len(word)-3] + "y")
	}
	if strings.HasSuffix(word, "ed") && len(word) > 3 {
		stem := word[:len(word)-2]
		add(stem)
		add(stem + "e")
		if len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] {
			add(stem[:len(stem)-1])
		}
	}
	if strings.HasSuffix(word, "ing") && len(word) > 4 {
		stem := word[:len(word)-3]
		add(stem)
		add(stem + "e")
		if len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] {
			add(stem[:len(stem)-1])
		}
	}
	if strings.HasSuffix(word, "ly") && len(word) > 4 {
		add(word[:len(word)-2])
	}
	if strings.HasSuffix(word, "er") && len(word) > 4 {
		add(word[:len(word)-2])
		add(word[:len(word)-1])
	}
	if strings.HasSuffix(word, "est") && len(word) > 5 {
		add(word[:len(word)-3])
		add(word[:len(word)-2])
	}
	return list
}

func runCheckMissing(db *gorm.DB) {
	var contents []string
	if err := db.Raw(`SELECT content FROM stories`).Scan(&contents).Error; err != nil {
		log.Fatal(err)
	}
	type bankRow struct {
		Word string `gorm:"column:word"`
		V2   string `gorm:"column:v2"`
		V3   string `gorm:"column:v3"`
	}
	var bank []bankRow
	if err := db.Raw(`SELECT LOWER(word) AS word, LOWER(COALESCE(v2,'')) AS v2, LOWER(COALESCE(v3,'')) AS v3 FROM public_word_bank`).Scan(&bank).Error; err != nil {
		log.Fatal(err)
	}
	known := make(map[string]bool, len(bank)*2)
	for _, r := range bank {
		if r.Word != "" {
			known[r.Word] = true
		}
		if r.V2 != "" {
			known[r.V2] = true
		}
		if r.V3 != "" {
			known[r.V3] = true
		}
	}
	re := regexp.MustCompile(`[A-Za-z]+(?:['’-][A-Za-z]+)*`)
	unique := map[string]bool{}
	for _, c := range contents {
		for _, tok := range re.FindAllString(c, -1) {
			w := strings.ToLower(strings.Trim(tok, "'’-"))
			if len(w) >= 2 {
				unique[w] = true
			}
		}
	}
	var words, missing []string
	for w := range unique {
		words = append(words, w)
	}
	sort.Strings(words)
	for _, w := range words {
		ok := false
		for _, cand := range buildCandidates(w) {
			if known[cand] {
				ok = true
				break
			}
		}
		if !ok {
			missing = append(missing, w)
		}
	}
	fmt.Printf("Total unique words across all stories: %d | Missing: %d\n", len(words), len(missing))
	fmt.Println("MISSING:", strings.Join(missing, ", "))
}

func main() {
	checkOnly := flag.Bool("check", false, "Only check which story words are missing from public_word_bank")
	flag.Parse()

	cfg := config.Load()
	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
	}

	if *checkOnly {
		runCheckMissing(db)
		return
	}

	type existingRow struct {
		ID   uuid.UUID `gorm:"column:id"`
		Word string    `gorm:"column:word"`
	}
	var existing []existingRow
	if err := db.Raw(
		`SELECT id, word FROM public_word_bank WHERE category = ?`,
		targetCategory,
	).Scan(&existing).Error; err != nil {
		log.Fatalf("Failed to fetch existing story words: %v", err)
	}

	existingByWord := make(map[string]uuid.UUID, len(existing))
	for _, r := range existing {
		existingByWord[strings.ToLower(strings.TrimSpace(r.Word))] = r.ID
	}

	inserted := 0
	updated := 0

	for _, w := range storyVocabWords {
		key := strings.ToLower(strings.TrimSpace(w.Word))
		if id, ok := existingByWord[key]; ok {
			if err := db.Model(&publicWordRow{}).Where("id = ?", id).Updates(map[string]interface{}{
				"word":       w.Word,
				"type":       strPtr(w.Type),
				"meaning":    w.Meaning,
				"v2":         strPtr(w.V2),
				"v3":         strPtr(w.V3),
				"example":    strPtr(w.Example),
				"cefr_level": strPtr(w.CEFRLevel),
			}).Error; err != nil {
				log.Fatalf("Failed to update '%s': %v", w.Word, err)
			}
			updated++
		} else {
			row := publicWordRow{
				ID:        uuid.New(),
				Word:      w.Word,
				Type:      strPtr(w.Type),
				Meaning:   w.Meaning,
				V2:        strPtr(w.V2),
				V3:        strPtr(w.V3),
				Example:   strPtr(w.Example),
				Category:  targetCategory,
				CEFRLevel: strPtr(w.CEFRLevel),
			}
			if err := db.Create(&row).Error; err != nil {
				log.Fatalf("Failed to insert '%s': %v", w.Word, err)
			}
			existingByWord[key] = row.ID
			inserted++
		}
	}

	fmt.Printf("Done! category=%q inserted=%d updated=%d total=%d\n",
		targetCategory, inserted, updated, len(storyVocabWords))
}

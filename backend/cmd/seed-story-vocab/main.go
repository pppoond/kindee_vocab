package main

import (
	"fmt"
	"log"
	"strings"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/database"

	"github.com/google/uuid"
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
}

func strPtr(s string) *string {
	v := strings.TrimSpace(s)
	if v == "" {
		return nil
	}
	return &v
}

func main() {
	cfg := config.Load()
	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("DB connect failed: %v", err)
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

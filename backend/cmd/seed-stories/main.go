package main

import (
	"encoding/json"
	"fmt"
	"log"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/database"
)

type VocabHighlight struct {
	Word    string `json:"word"`
	Type    string `json:"type"`
	Meaning string `json:"meaning"`
	Example string `json:"example"`
}

type seedStory struct {
	Slug               string
	Title              string
	TitleTH            string
	Summary            string
	SummaryTH          string
	Content            string
	ContentTH          string
	Level              string
	Category           string
	ReadingTimeMinutes int
	VocabHighlights    []VocabHighlight
}

const createStoriesTableSQL = `
CREATE TABLE IF NOT EXISTS stories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    title_th TEXT NOT NULL,
    summary TEXT NOT NULL,
    summary_th TEXT NOT NULL,
    content TEXT NOT NULL,
    content_th TEXT NOT NULL,
    level TEXT NOT NULL DEFAULT 'A2',
    category TEXT NOT NULL DEFAULT 'daily-life',
    reading_time_minutes INT NOT NULL DEFAULT 3,
    vocab_highlights JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_published BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_stories_published_created
    ON stories (is_published, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_stories_category
    ON stories (category);
`

var initialStories = []seedStory{
	{
		Slug:      "a-rainy-morning-in-kyoto",
		Title:     "A Rainy Morning in Kyoto",
		TitleTH:   "เช้าวันฝนพรำในเกียวโต",
		Summary:   "Mint takes a quiet walk through old wooden streets in Kyoto and discovers a tiny tea house.",
		SummaryTH: "มิ้นท์เดินเล่นยามเช้าท่ามกลางสายฝนในย่านบ้านไม้เก่าของเกียวโต และได้พบกับร้านน้ำชาเล็กๆ แห่งหนึ่ง",
		Level:     "A2",
		Category:  "travel",
		ReadingTimeMinutes: 3,
		Content: `Mint woke up early to the soft sound of rain tapping on her hotel window. Although she had planned to visit a crowded temple, she decided to change her itinerary and explore the quiet neighborhood nearby.

Holding a clear umbrella, she walked along a narrow stone street lined with traditional wooden houses. The fresh scent of wet cedar filled the air. Every corner looked like a postcard, peaceful and unhurried.

After twenty minutes, Mint noticed a warm lantern glowing beside a small sliding door. Curious, she stepped inside and discovered a cozy tea house. An elderly owner greeted her with a gentle smile and offered a complimentary hot towel.

Mint ordered a cup of matcha and a sweet red bean cake. Sitting by the window, she watched the raindrops dance on the tiny garden outside. Sometimes, the best memories of a journey happen when you slow down and embrace the unexpected.`,
		ContentTH: `มิ้นท์ตื่นแต่เช้าเพราะเสียงฝนเบาๆ ที่ตกกระทบหน้าต่างโรงแรม แม้ว่าเธอจะวางแผนไปเที่ยววัดที่มีคนพลุกพล่าน แต่เธอตัดสินใจเปลี่ยนกำหนดการเดินทางและออกไปสำรวจย่านเงียบสงบใกล้ๆ แทน

เธอถือร่มใสเดินไปตามถนนหินแคบๆ ที่เรียงรายไปด้วยบ้านไม้แบบดั้งเดิม กลิ่นหอมสดชื่นของไม้ซีดาร์เปียกฝนลอยอบอวลในอากาศ ทุกมุมถนนดูเหมือนภาพในโปสการ์ด ทั้งเงียบสงบและไม่เร่งรีบ

ผ่านไปยี่สิบนาที มิ้นท์สังเกตเห็นโคมไฟสีอุ่นส่องแสงอยู่ข้างประตูบานเลื่อนเล็กๆ ด้วยความอยากรู้อยากเห็น เธอจึงก้าวเข้าไปข้างในและพบกับร้านน้ำชาสุดอบอุ่น เจ้าของร้านสูงวัยทักทายเธอด้วยรอยยิ้มอ่อนโยนพร้อมยื่นผ้าร้อนให้ฟรี

มิ้นท์สั่งมัทฉะหนึ่งถ้วยกับขนมถั่วแดงหวาน เธอนั่งริมหน้าต่างมองหยดน้ำฝนเต้นระบำบนสวนเล็กๆ ด้านนอก บางครั้งความทรงจำที่ดีที่สุดของการเดินทางก็เกิดขึ้นเมื่อเราชะลอฝีเท้าลงและเปิดรับสิ่งที่ไม่คาดฝัน`,
		VocabHighlights: []VocabHighlight{
			{Word: "itinerary", Type: "noun", Meaning: "กำหนดการเดินทาง, แผนการท่องเที่ยว", Example: "She decided to change her itinerary because of the rain."},
			{Word: "neighborhood", Type: "noun", Meaning: "ย่าน, ละแวกใกล้เคียง", Example: "This neighborhood is very quiet in the morning."},
			{Word: "traditional", Type: "adjective", Meaning: "ดั้งเดิม, ตามประเพณี", Example: "Kyoto is famous for its traditional wooden houses."},
			{Word: "cozy", Type: "adjective", Meaning: "อบอุ่น, สบายๆ", Example: "We found a cozy tea house near the station."},
			{Word: "complimentary", Type: "adjective", Meaning: "ฟรี, อภินันทนาการ", Example: "The owner offered a complimentary hot towel."},
			{Word: "embrace", Type: "verb", Meaning: "เปิดรับ, โอบรับ", Example: "Learn to embrace unexpected moments when traveling."},
		},
	},
	{
		Slug:      "the-midnight-coffee-shop",
		Title:     "The Midnight Coffee Shop",
		TitleTH:   "ร้านกาแฟเที่ยงคืน",
		Summary:   "After a long day at work, Ton discovers a hidden café that only opens after dark.",
		SummaryTH: "หลังเลิกงานดึก ต้นบังเอิญพบคาเฟ่ลับที่เปิดให้บริการเฉพาะหลังพระอาทิตย์ตกดินเท่านั้น",
		Level:     "B1",
		Category:  "daily-life",
		ReadingTimeMinutes: 4,
		Content: `It was nearly eleven o'clock when Ton finally left his office. His shoulders were stiff, and his mind was still racing with unfinished deadlines. Instead of taking the usual bus home, he chose to walk through a quiet alley to clear his head.

Halfway down the alley, the rich aroma of freshly roasted coffee stopped him in his tracks. Above a modest wooden door hung a handwritten sign: "Open from 9 PM to 2 AM." Intrigued, Ton pushed the door open.

Inside, soft jazz played from a vintage speaker, and only three other customers were seated at the counter. The barista, a calm man in a dark apron, nodded and asked, "Long day?" Ton let out a tired laugh and ordered a warm decaf latte.

As he sipped his drink, the tension slowly melted away. There was no rush, no notifications buzzing on his phone, and no pressure to be productive. Before leaving, Ton realized that everyone needs a small sanctuary in the city—a place where time pauses just long enough for you to breathe.`,
		ContentTH: `เกือบห้าทุ่มแล้วตอนที่ต้นเดินออกจากออฟฟิศ ไหล่ของเขาตึงไปหมด และในหัวยังคงคิดวนเวียนอยู่กับงานที่ยังไม่เสร็จ แทนที่จะขึ้นรถเมล์กลับบ้านตามปกติ เขาเลือกเดินผ่านซอยเงียบๆ เพื่อพักสมอง

เดินไปได้ครึ่งซอย กลิ่นหอมเข้มข้นของกาแฟคั่วสดใหม่ก็ทำให้เขาหยุดชะงัก เหนือประตูไม้เรียบๆ มีป้ายเขียนด้วยลายมือแขวนไว้ว่า "เปิด 3 ทุ่ม ถึง ตี 2" ต้นรู้สึกสนใจจึงผลักประตูเข้าไป

ข้างในมีเพลงแจ๊สเบาๆ เปิดจากลำโพงวินเทจ และมีลูกค้าอีกเพียงสามคนนั่งอยู่ที่เคาน์เตอร์ บาริสต้าชายท่าทางสงบในผ้ากันเปื้อนสีเข้มพยักหน้าแล้วถามว่า "เหนื่อยมาทั้งวันเลยใช่ไหมครับ?" ต้นหัวเราะเบาๆ อย่างอ่อนล้าแล้วสั่งลาเต้ดีแคฟอุ่นๆ หนึ่งแก้ว

ขณะที่เขาจิบเครื่องดื่ม ความตึงเครียดก็ค่อยๆ จางหายไป ไม่มีความเร่งรีบ ไม่มีเสียงแจ้งเตือนจากมือถือ และไม่มีแรงกดดันว่าต้องทำงานให้คุ้มเวลา ก่อนเดินออกจากร้าน ต้นก็ตระหนักได้ว่าทุกคนต่างต้องการพื้นที่ปลอดภัยเล็กๆ ในเมืองใหญ่—สถานที่ที่เวลาหยุดนิ่งนานพอให้เราได้หายใจ`,
		VocabHighlights: []VocabHighlight{
			{Word: "deadline", Type: "noun", Meaning: "กำหนดส่งงาน, เส้นตาย", Example: "His mind was still racing with unfinished deadlines."},
			{Word: "aroma", Type: "noun", Meaning: "กลิ่นหอม", Example: "The rich aroma of freshly roasted coffee filled the room."},
			{Word: "intrigued", Type: "adjective", Meaning: "รู้สึกสนใจ, ใคร่รู้", Example: "Intrigued by the sign, Ton pushed the door open."},
			{Word: "tension", Type: "noun", Meaning: "ความตึงเครียด", Example: "As he sipped his drink, the tension slowly melted away."},
			{Word: "productive", Type: "adjective", Meaning: "มีประสิทธิภาพ, ได้เนื้องาน", Example: "There was no pressure to be productive at midnight."},
			{Word: "sanctuary", Type: "noun", Meaning: "พื้นที่ปลอดภัย, ที่พักใจ", Example: "Everyone needs a small sanctuary in a busy city."},
		},
	},
	{
		Slug:      "the-missing-boarding-pass",
		Title:     "The Missing Boarding Pass",
		TitleTH:   "บัตรขึ้นเครื่องที่หายไป",
		Summary:   "With only twenty minutes before departure, Ploy searches the airport terminal for her boarding pass.",
		SummaryTH: "เหลือเวลาอีกเพียงยี่สิบนาทีก่อนเครื่องออก พลอยต้องตามหาบัตรขึ้นเครื่องที่หายไปทั่วอาคารผู้โดยสาร",
		Level:     "B1",
		Category:  "travel",
		ReadingTimeMinutes: 3,
		Content: `The announcement echoed across Terminal 2: "Final call for Flight TG640 to Tokyo at Gate C5." Ploy froze in the middle of the hallway. She reached into her jacket pocket for her boarding pass, but her fingers touched only an empty receipt.

Panic began to rise. She set her carry-on bag on a bench and checked every zipper. Passport? Here. Wallet? Here. Boarding pass? Nowhere to be found. With less than twenty minutes until departure, she retraced her steps back toward the duty-free shop.

Just as she arrived at the counter, a polite staff member held up a crisp white slip of paper. "Excuse me, miss! Did you drop this when you paid for your snacks?" Ploy sighed with huge relief and thanked her twice.

She jogged all the way to Gate C5 and reached the queue just in time. As she finally settled into her window seat and fastened her seatbelt, she smiled and promised herself one thing: next time, she would definitely use a mobile boarding pass.`,
		ContentTH: `เสียงประกาศดังก้องไปทั่วอาคารผู้โดยสาร 2: "เรียกขึ้นเครื่องครั้งสุดท้ายสำหรับเที่ยวบิน TG640 ไปโตเกียว ที่ประตู C5" พลอยยืนนิ่งอยู่กลางทางเดิน เธอล้วงมือลงไปในกระเป๋าเสื้อแจ็คเก็ตเพื่อหยิบบัตรขึ้นเครื่อง แต่นิ้วกลับสัมผัสได้เพียงใบเสร็จเปล่าๆ

ความตื่นตระหนกเริ่มก่อตัวขึ้น เธอวางกระเป๋าถือขึ้นเครื่องลงบนม้านั่งแล้วตรวจดูทุกช่องซิป พาสปอร์ต? อยู่ กระเป๋าสตางค์? อยู่ บัตรขึ้นเครื่อง? หาไม่เจอ เหลือเวลาไม่ถึงยี่สิบนาทีก่อนเครื่องออก เธอจึงเดินย้อนกลับไปทางร้านค้าปลอดภาษี

ทันทีที่เธอไปถึงเคาน์เตอร์ พนักงานท่าทางสุภาพคนหนึ่งก็ชูกระดาษสีขาวเรียบขึ้นมา "ขอโทษนะครับคุณผู้หญิง ทำใบนี้ตกไว้ตอนจ่ายค่าขนมหรือเปล่าครับ?" พลอยถอนหายใจอย่างโล่งอกสุดๆ และกล่าวขอบคุณถึงสองครั้ง

เธอวิ่งเหยาะๆ ไปจนถึงประตู C5 และเข้าแถวได้ทันเวลาพอดี เมื่อเธอนั่งลงบนที่นั่งริมหน้าต่างและคาดเข็มขัดนิรภัยเรียบร้อยแล้ว เธอก็ยิ้มและสัญญากับตัวเองไว้หนึ่งอย่างว่า คราวหน้าเธอจะใช้บัตรขึ้นเครื่องบนมือถือแน่นอน`,
		VocabHighlights: []VocabHighlight{
			{Word: "boarding pass", Type: "noun", Meaning: "บัตรขึ้นเครื่องบิน", Example: "Please keep your boarding pass ready at the gate."},
			{Word: "carry-on", Type: "noun", Meaning: "กระเป๋าถือขึ้นเครื่อง", Example: "She checked every zipper of her carry-on bag."},
			{Word: "departure", Type: "noun", Meaning: "การออกเดินทาง, เวลาเครื่องออก", Example: "There were only twenty minutes left until departure."},
			{Word: "retrace", Type: "verb", Meaning: "เดินย้อนกลับไปตามทางเดิม", Example: "She retraced her steps back to the duty-free shop."},
			{Word: "relief", Type: "noun", Meaning: "ความโล่งอก, ความสบายใจ", Example: "Ploy sighed with huge relief when she found it."},
			{Word: "fasten", Type: "verb", Meaning: "คาด, รัด (เข็มขัด)", Example: "Please fasten your seatbelt before takeoff."},
		},
	},
}

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	log.Println("Running schema migration for table 'stories' (no RLS)...")
	if err := db.Exec(createStoriesTableSQL).Error; err != nil {
		log.Fatalf("Failed to run stories table migration: %v", err)
	}
	log.Println("Table 'stories' is ready.")

	upsertSQL := `
		INSERT INTO stories (
			slug, title, title_th, summary, summary_th,
			content, content_th, level, category,
			reading_time_minutes, vocab_highlights, is_published
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, true)
		ON CONFLICT (slug) DO UPDATE SET
			title = EXCLUDED.title,
			title_th = EXCLUDED.title_th,
			summary = EXCLUDED.summary,
			summary_th = EXCLUDED.summary_th,
			content = EXCLUDED.content,
			content_th = EXCLUDED.content_th,
			level = EXCLUDED.level,
			category = EXCLUDED.category,
			reading_time_minutes = EXCLUDED.reading_time_minutes,
			vocab_highlights = EXCLUDED.vocab_highlights,
			updated_at = NOW()
	`

	for _, s := range initialStories {
		vocabJSON, err := json.Marshal(s.VocabHighlights)
		if err != nil {
			log.Fatalf("Failed to marshal vocab_highlights for %s: %v", s.Slug, err)
		}

		if err := db.Exec(
			upsertSQL,
			s.Slug,
			s.Title,
			s.TitleTH,
			s.Summary,
			s.SummaryTH,
			s.Content,
			s.ContentTH,
			s.Level,
			s.Category,
			s.ReadingTimeMinutes,
			string(vocabJSON),
		).Error; err != nil {
			log.Fatalf("Failed to seed story %q: %v", s.Slug, err)
		}
		fmt.Printf("  ✓ Seeded story: %s (%s)\n", s.Title, s.Slug)
	}

	var count int64
	if err := db.Raw("SELECT COUNT(*) FROM stories").Scan(&count).Error; err != nil {
		log.Fatalf("Failed to count stories: %v", err)
	}
	log.Printf("Done! Total stories in database: %d", count)
}

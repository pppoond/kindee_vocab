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
	{
		Slug:               "sunday-morning-at-the-street-market",
		Title:              "Sunday Morning at the Street Market",
		TitleTH:            "เช้าวันอาทิตย์ที่ตลาดนัดริมทาง",
		Summary:            "Namo visits a lively local market on Sunday morning to buy fresh mango, grilled pork, and iced tea.",
		SummaryTH:          "นะโมเดินเที่ยวตลาดเช้าแถวบ้านในวันอาทิตย์ ซื้อข้าวเหนียวมะม่วง หมูปิ้ง และชาเย็นกินอย่างมีความสุข",
		Level:              "A1",
		Category:           "food",
		ReadingTimeMinutes: 2,
		Content: `Every Sunday morning, Namo walks to the local street market near his apartment. The air smells delicious because vendors are already cooking hot breakfast on every corner.

First, he stops at a small stall that sells grilled pork skewers and warm sticky rice. The friendly seller smiles and packs his food into a paper bag. Namo pays fifty baht and says thank you.

Next, he walks past baskets of bright yellow mangoes, sweet pineapples, and green limes. He buys two ripe mangoes for his mother and orders a tall cup of Thai iced tea with less sugar.

Carrying his bags home under the soft morning sun, Namo feels happy and full of energy. For him, a simple meal from the street market is the best way to start the weekend.`,
		ContentTH: `ทุกเช้าวันอาทิตย์ นะโมจะเดินไปตลาดนัดแถวบ้านใกล้คอนโดของเขา อากาศหอมฟุ้งชวนหิวเพราะพ่อค้าแม่ค้ากำลังทำอาหารเช้าร้อนๆ อยู่แทบทุกมุมถนน

อย่างแรก เขาแวะที่แผงเล็กๆ ที่ขายหมูปิ้งเสียบไม้กับข้าวเหนียวอุ่นๆ แม่ค้าใจดียิ้มให้แล้วจัดอาหารใส่ถุงกระดาษ นะโมจ่ายเงินห้าสิบบาทพร้อมกล่าวขอบคุณ

ถัดมา เขาเดินผ่านตะกร้ามะม่วงสีเหลืองสด สับปะรดหวานฉ่ำ และมะนาวสีเขียว เขาซื้อมะม่วงสุกสองลูกไปฝากแม่ แล้วสั่งชาเย็นแก้วใหญ่แบบหวานน้อย

ระหว่างถือถุงอาหารเดินกลับบ้านใต้แสงแดดอ่อนๆ ยามเช้า นะโมรู้สึกมีความสุขและเต็มไปด้วยพลัง สำหรับเขา มื้ออาหารเรียบง่ายจากตลาดนัดคือวิธีเริ่มต้นวันหยุดที่ดีที่สุด`,
		VocabHighlights: []VocabHighlight{
			{Word: "vendor", Type: "noun", Meaning: "พ่อค้าแม่ค้า, ผู้ขายของริมทาง", Example: "Friendly street vendors open their stalls early in the morning."},
			{Word: "stall", Type: "noun", Meaning: "แผงลอย, ร้านแผงขายของ", Example: "We stopped at a small food stall near the entrance."},
			{Word: "grilled", Type: "adjective", Meaning: "ย่าง, ปิ้ง", Example: "Grilled pork with sticky rice is a popular breakfast in Thailand."},
			{Word: "ripe", Type: "adjective", Meaning: "สุก (ผลไม้)", Example: "These yellow mangoes are sweet and perfectly ripe."},
			{Word: "delicious", Type: "adjective", Meaning: "อร่อย", Example: "The fresh soup smells delicious."},
			{Word: "energy", Type: "noun", Meaning: "พลังงาน, เรี่ยวแรง", Example: "A good breakfast gives you energy for the whole day."},
		},
	},
	{
		Slug:               "the-stray-cat-outside-the-bakery",
		Title:              "The Stray Cat Outside the Bakery",
		TitleTH:            "เจ้าแมวจรหน้าเบเกอรี่",
		Summary:            "A shy orange cat starts waiting outside Fah's small bakery every evening until an unexpected friendship begins.",
		SummaryTH:          "เจ้าแมวส้มขี้อายตัวหนึ่งมานั่งรอหน้าร้านเบเกอรี่เล็กๆ ของฟ้าทุกเย็น จนกลายเป็นมิตรภาพสุดอบอุ่นที่คาดไม่ถึง",
		Level:              "A2",
		Category:           "daily-life",
		ReadingTimeMinutes: 3,
		Content: `Every evening at six, just as Fah took the last tray of butter croissants out of the oven, a small orange cat appeared outside her bakery window. The cat never meowed loudly. It simply sat on the doormat and watched the warm light inside.

At first, the cat ran away whenever Fah opened the door. Still, she felt sorry for the little creature and placed a small bowl of fresh water and a few pieces of plain tuna beside the flower pot.

After two weeks of patience, the orange cat finally stayed when Fah stepped outside. It sniffed her hand carefully and gently rubbed its head against her ankle. Fah laughed softly and decided to name him Croissant.

Now, Croissant has a soft cushion right next to the counter. Customers love greeting him when they buy bread, and Fah's tiny bakery feels warmer than ever before.`,
		ContentTH: `ทุกเย็นเวลาหกโมงตรง ทันทีที่ฟ้ายกถาดครัวซองต์เนยสดถาดสุดท้ายออกจากเตาอบ เจ้าแมวสีส้มตัวเล็กก็จะมาปรากฏตัวนอกหน้าต่างร้านเบเกอรี่ของเธอ มันไม่เคยร้องเหมียวเสียงดัง เพียงแค่นั่งนิ่งๆ บนพรมเช็ดเท้าแล้วมองแสงไฟอุ่นๆ ข้างในร้าน

ตอนแรกเจ้าแมวจะวิ่งหนีทุกครั้งที่ฟ้าเปิดประตู ถึงอย่างนั้นเธอก็สงสารเจ้าตัวน้อยและวางชามน้ำสะอาดกับเนื้อทูน่าจืดไม่กี่ชิ้นไว้ข้างกระถางต้นไม้

หลังจากอดทนรออยู่สองสัปดาห์ เจ้าแมวส้มก็ยอมนั่งอยู่กับที่ตอนฟ้าเดินออกมา มันดมมือเธออย่างระมัดระวังแล้วเอาหัวมาถูข้อเท้าเธอเบาๆ ฟ้าหัวเราะเบาๆ และตัดสินใจตั้งชื่อมันว่า "ครัวซองต์"

ตอนนี้เจ้าครัวซองต์มีเบาะนุ่มๆ อยู่ข้างเคาน์เตอร์เรียบร้อย ลูกค้าต่างชอบทักทายมันเวลาแวะซื้อขนมปัง และร้านเบเกอรี่เล็กๆ ของฟ้าก็อบอุ่นกว่าที่เคยเป็นมา`,
		VocabHighlights: []VocabHighlight{
			{Word: "stray", Type: "adjective", Meaning: "จรจัด, หลงทาง (สัตว์)", Example: "She adopted a friendly stray cat from her neighborhood."},
			{Word: "bakery", Type: "noun", Meaning: "ร้านเบเกอรี่, ร้านขนมปัง", Example: "The bakery smells like fresh bread every morning."},
			{Word: "creature", Type: "noun", Meaning: "สิ่งมีชีวิต, เจ้าตัวน้อย", Example: "She felt sorry for the shy little creature in the rain."},
			{Word: "patience", Type: "noun", Meaning: "ความอดทน", Example: "Winning the cat's trust required kindness and patience."},
			{Word: "gently", Type: "adverb", Meaning: "อย่างอ่อนโยน, เบาๆ", Example: "The cat gently rubbed its head against her hand."},
			{Word: "cushion", Type: "noun", Meaning: "เบาะรองนั่ง, หมอนอิง", Example: "The cat sleeps on a soft cushion beside the window."},
		},
	},
	{
		Slug:               "the-first-big-presentation",
		Title:              "The First Big Presentation",
		TitleTH:            "การนำเสนองานครั้งสำคัญครั้งแรก",
		Summary:            "Ton has to pitch a new product proposal to an international client when his manager suddenly loses her voice.",
		SummaryTH:          "ต้นต้องขึ้นนำเสนอแผนโปรเจกต์ให้ลูกค้าต่างชาติแทนหัวหน้าที่เสียงหายกะทันหัน ท่ามกลางความตื่นเต้นสุดขีด",
		Level:              "B1",
		Category:           "business",
		ReadingTimeMinutes: 3,
		Content: `Ten minutes before the quarterly client meeting, Ton's manager whispered in panic. She had caught a bad cold overnight and could barely speak above a whisper. She looked at Ton and asked if he could deliver the presentation instead.

Ton's heart raced. Although he had helped design the slides and analyze the budget, he had never led a meeting with international executives before. Taking a deep breath, he reviewed his key notes and walked into the conference room.

During the first two minutes, his hands trembled slightly while holding the clicker. However, once he started explaining how the new mobile feature could reduce customer wait times by forty percent, his confidence grew steadily.

When he finished, the client's director smiled and praised the clear data and practical timeline. That afternoon, Ton learned that real growth rarely waits until you feel completely ready.`,
		ContentTH: `สิบนาทีก่อนการประชุมลูกค้าประจำไตรมาส หัวหน้าของต้นกระซิบด้วยความตื่นตระหนก เธอเป็นหวัดหนักข้ามคืนจนแทบไม่มีเสียงพูด เธอมองมาที่ต้นแล้วถามว่าเขาพอจะขึ้นนำเสนองานแทนได้ไหม

หัวใจของต้นเต้นรัว แม้ว่าเขาจะช่วยทำสไลด์และวิเคราะห์งบประมาณมาด้วยกัน แต่เขาไม่เคยนำการประชุมกับผู้บริหารต่างชาติมาก่อนเลย เขาสูดหายใจเข้าลึกๆ ทบทวนประเด็นสำคัญในโน้ต แล้วเดินเข้าห้องประชุมไป

ช่วงสองนาทีแรก มือของเขาสั่นเล็กน้อยตอนถือรีโมตเลื่อนสไลด์ แต่พอเริ่มอธิบายว่าฟีเจอร์มือถือใหม่จะช่วยลดเวลารอของลูกค้าได้ถึงสี่สิบเปอร์เซ็นต์ ความมั่นใจของเขาก็ค่อยๆ เพิ่มขึ้นอย่างต่อเนื่อง

เมื่อพูดจบ ผู้อำนวยการฝั่งลูกค้ายิ้มและกล่าวชื่นชมข้อมูลที่ชัดเจนกับแผนเวลาที่ทำได้จริง บ่ายวันนั้นต้นได้เรียนรู้ว่าการเติบโตที่แท้จริงมักไม่เคยรอจนกว่าเราจะรู้สึกพร้อมเต็มร้อย`,
		VocabHighlights: []VocabHighlight{
			{Word: "quarterly", Type: "adjective", Meaning: "ประจำไตรมาส (ทุก 3 เดือน)", Example: "Our team prepares a quarterly report for every client."},
			{Word: "executive", Type: "noun", Meaning: "ผู้บริหารระดับสูง", Example: "Several senior executives attended the morning briefing."},
			{Word: "tremble", Type: "verb", Meaning: "สั่น (ด้วยความตื่นเต้นหรือกลัว)", Example: "His hands trembled slightly before he started speaking."},
			{Word: "confidence", Type: "noun", Meaning: "ความมั่นใจ", Example: "Practicing out loud helps build your confidence."},
			{Word: "praise", Type: "verb", Meaning: "ชื่นชม, ยกย่อง", Example: "The director praised the team for their clear research."},
			{Word: "practical", Type: "adjective", Meaning: "ใช้งานได้จริง, ทำได้จริงในทางปฏิบัติ", Example: "We need a practical solution that fits our budget."},
		},
	},
	{
		Slug:               "lost-on-the-night-train-to-zurich",
		Title:              "Lost on the Night Train to Zurich",
		TitleTH:            "หลงทางบนรถไฟกลางคืนไปซูริก",
		Summary:            "After boarding the wrong carriage in Milan, Beam relies on a kind conductor and a fellow traveler to reach Zurich.",
		SummaryTH:          "หลังจากขึ้นตู้รถไฟผิดขบวนที่มิลาน บีมต้องอาศัยความช่วยเหลือจากนายตรวจใจดีและเพื่อนร่วมทางเพื่อไปให้ถึงซูริก",
		Level:              "B2",
		Category:           "travel",
		ReadingTimeMinutes: 4,
		Content: `Exhausted from a full day of sightseeing in Milan, Beam rushed onto the sleeper train just seconds before the doors hissed shut. He collapsed into an empty seat, relieved that he had made the final connection to Zurich.

Half an hour later, a ticket conductor inspected his reservation and frowned gently. The train was scheduled to split at the border town of Chiasso, and Beam was sitting in the rear carriage bound for Venice instead of Switzerland.

Rather than letting him panic, the conductor explained that Beam could transfer to the front section during the brief stop at the next station. An elderly Swiss passenger sitting across the aisle overheard the conversation and offered to guide him through the crowded platform.

By sunrise, the train was gliding past snow-covered peaks and mirror-like alpine lakes. Sipping hot chocolate in the dining car, Beam realized that even a stressful detour can turn into a remarkable story when strangers show kindness.`,
		ContentTH: `ด้วยความเหนื่อยล้าจากการเที่ยวชมเมืองมิลานมาทั้งวัน บีมรีบวิ่งขึ้นรถไฟนอนเพียงไม่กี่วินาทีก่อนที่ประตูจะปิดลง เขาทิ้งตัวลงบนเบาะว่างด้วยความโล่งใจที่ทันรถไฟเที่ยวสุดท้ายไปซูริก

ครึ่งชั่วโมงต่อมา พนักงานตรวจตั๋วตรวจดูใบจองของเขาแล้วขมวดคิ้วเบาๆ รถไฟขบวนนี้มีกำหนดแยกตู้ที่เมืองชายแดนเคียสโซ และบีมกำลังนั่งอยู่ในตู้ท้ายขบวนที่มุ่งหน้าไปเวนิสแทนที่จะเป็นสวิตเซอร์แลนด์

แทนที่จะปล่อยให้เขาตื่นตระหนก พนักงานตรวจตั๋วอธิบายว่าบีมสามารถย้ายไปตู้ด้านหน้าได้ระหว่างที่รถจอดสั้นๆ ที่สถานีถัดไป ผู้โดยสารชาวสวิสสูงวัยที่นั่งฝั่งตรงข้ามทางเดินได้ยินบทสนทนาเข้าพอดี จึงอาสาช่วยนำทางเขาฝ่าชานชาลาที่พลุกพล่าน

เมื่อพระอาทิตย์ขึ้น รถไฟกำลังแล่นผ่านยอดเขาที่ปกคลุมด้วยหิมะและทะเลสาบเทือกเขาแอลป์ที่ใสราวกระจก ระหว่างจิบช็อกโกแลตร้อนในตู้เสบียง บีมตระหนักว่าแม้แต่การออกนอกเส้นทางที่น่าเครียดก็กลายเป็นเรื่องราวสุดประทับใจได้เมื่อคนแปลกหน้าหยิบยื่นน้ำใจให้กัน`,
		VocabHighlights: []VocabHighlight{
			{Word: "exhausted", Type: "adjective", Meaning: "เหนื่อยล้าหมดแรง", Example: "After walking ten kilometers, we were completely exhausted."},
			{Word: "carriage", Type: "noun", Meaning: "ตู้โดยสารรถไฟ", Example: "Make sure you board the correct carriage before departure."},
			{Word: "conductor", Type: "noun", Meaning: "พนักงานตรวจตั๋วบนรถไฟ/รถบัส", Example: "The train conductor checked every passenger's ticket."},
			{Word: "transfer", Type: "verb", Meaning: "เปลี่ยนขบวน, ต่อรถ", Example: "Passengers for Zurich must transfer at the next platform."},
			{Word: "detour", Type: "noun", Meaning: "การอ้อมเส้นทาง, การออกนอกเส้นทาง", Example: "Our unexpected detour led us to a beautiful lakeside town."},
			{Word: "remarkable", Type: "adjective", Meaning: "น่าทึ่ง, โดดเด่นเป็นพิเศษ", Example: "Meeting such generous strangers was a remarkable experience."},
		},
	},
	{
		Slug:               "a-letter-from-ten-years-ago",
		Title:              "A Letter from Ten Years Ago",
		TitleTH:            "จดหมายจากสิบปีก่อน",
		Summary:            "While packing to move into a new apartment, Korn finds a sealed envelope written by his eighteen-year-old self.",
		SummaryTH:          "ระหว่างเก็บของย้ายเข้าอพาร์ตเมนต์ใหม่ กรพบซองจดหมายปิดผนึกที่ตัวเขาเองในวัยสิบแปดปีเคยเขียนถึงอนาคต",
		Level:              "B2",
		Category:           "daily-life",
		ReadingTimeMinutes: 4,
		Content: `While sorting through dusty cardboard boxes before moving to a new apartment, Korn found a yellowed envelope tucked inside his old high school yearbook. Across the front, his own messy handwriting read: "Do not open until you are twenty-eight."

Sitting cross-legged on the wooden floor, Korn carefully tore open the seal. Inside was a single page filled with the bold dreams of his eighteen-year-old self: learning to speak English fluently, traveling abroad alone, and working on something meaningful.

Korn smiled as he read each line. Not everything had gone according to his teenage plan. He had failed a few exams, changed careers twice, and endured seasons of self-doubt. Yet, without even noticing, he had quietly achieved almost every dream on that faded list.

Before taping the last box shut, he grabbed a fresh sheet of paper and began writing a new letter—not to demand perfection from his future self, but to remind him to stay grateful and curious.`,
		ContentTH: `ระหว่างคัดแยกกล่องกระดาษที่เต็มไปด้วยฝุ่นก่อนย้ายไปอพาร์ตเมนต์ใหม่ กรพบซองจดหมายสีเหลืองซีดสอดอยู่ในหนังสือรุ่นสมัยมัธยมปลาย หน้าซองมีลายมือยุ่งๆ ของตัวเขาเองเขียนไว้ว่า "ห้ามเปิดจนกว่าจะอายุยี่สิบแปด"

กรนั่งขัดสมาธิลงบนพื้นไม้แล้วค่อยๆ ฉีกผนึกซองออก ด้านในมีกระดาษเพียงแผ่นเดียวที่เต็มไปด้วยความฝันอันยิ่งใหญ่ของตัวเขาในวัยสิบแปดปี ทั้งการพูดภาษาอังกฤษให้คล่อง การออกเดินทางไปต่างประเทศคนเดียว และการทำงานที่มีความหมาย

กรยิ้มออกมาขณะอ่านทีละบรรทัด ไม่ใช่ทุกอย่างที่เป็นไปตามแผนวัยรุ่นของเขา เขาเคยสอบตกมาหลายครั้ง เปลี่ยนสายงานถึงสองรอบ และผ่านช่วงเวลาที่สงสัยในตัวเองมาไม่น้อย แต่โดยไม่ทันรู้ตัว เขากลับทำเกือบทุกความฝันในลิสต์สีซีดใบนั้นสำเร็จไปอย่างเงียบๆ แล้ว

ก่อนจะปิดเทปกาวกล่องสุดท้าย เขาหยิบกระดาษแผ่นใหม่ขึ้นมาแล้วเริ่มเขียนจดหมายฉบับต่อไป—ไม่ใช่เพื่อเรียกร้องความสมบูรณ์แบบจากตัวเองในอนาคต แต่เพื่อเตือนให้เขายังคงรู้สึกขอบคุณและไม่หยุดอยากรู้อยากเห็น`,
		VocabHighlights: []VocabHighlight{
			{Word: "envelope", Type: "noun", Meaning: "ซองจดหมาย", Example: "She placed the handwritten note inside a small white envelope."},
			{Word: "fluently", Type: "adverb", Meaning: "อย่างคล่องแคล่ว (ภาษา)", Example: "Practicing every day helped him speak English fluently."},
			{Word: "meaningful", Type: "adjective", Meaning: "มีความหมาย, มีคุณค่า", Example: "She wanted to spend her time on meaningful work."},
			{Word: "endure", Type: "verb", Meaning: "อดทนผ่านพ้น (ช่วงเวลายากลำบาก)", Example: "They had to endure months of hard work before seeing results."},
			{Word: "faded", Type: "adjective", Meaning: "สีซีดจาง, เลือนรางตามกาลเวลา", Example: "He found a faded photograph inside the old book."},
			{Word: "grateful", Type: "adjective", Meaning: "รู้สึกขอบคุณ, ซาบซึ้งใจ", Example: "I am deeply grateful for everyone who supported me."},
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

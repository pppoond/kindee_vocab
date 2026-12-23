package main

import (
	"fmt"
	"log"
	"strings"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/database"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

type publicTagRow struct {
	Name string `gorm:"column:name;primaryKey"`
}

func (publicTagRow) TableName() string {
	return "public_tags"
}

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
	Example   string
	CEFRLevel string
}

const targetCategory = "travel"

var travelWords = []seedWord{
	// Airport & Flights
	{"boarding pass", "noun", "บัตรขึ้นเครื่องบิน", "Please have your passport and boarding pass ready at the gate.", "A2"},
	{"baggage", "noun", "สัมภาระ, กระเป๋าเดินทาง", "Passengers are allowed one piece of checked baggage up to 20 kg.", "A2"},
	{"baggage claim", "noun", "จุดรับกระเป๋าเดินทาง", "After passing immigration, follow the signs to the baggage claim area.", "B1"},
	{"carry-on", "noun", "กระเป๋าถือขึ้นเครื่อง", "My carry-on bag fits easily in the overhead compartment.", "B1"},
	{"check-in", "noun", "การเช็กอิน, การลงทะเบียนเข้าพักหรือขึ้นเครื่อง", "Online check-in opens 24 hours before your scheduled flight.", "A2"},
	{"check-out", "noun", "การเช็กเอาต์, การคืนห้องพัก", "Hotel check-out is at 11:00 a.m., but you can store your luggage with us.", "A2"},
	{"customs", "noun", "ศุลกากร, ด่านตรวจสินค้า", "You must declare any expensive items when going through customs.", "B1"},
	{"departure", "noun", "การออกเดินทาง, เที่ยวบินขาออก", "The departure gate was changed to B14 ten minutes ago.", "B1"},
	{"arrival", "noun", "การมาถึง, เที่ยวบินขาเข้า", "Our driver will wait for you at the arrival hall holding a sign.", "B1"},
	{"delay", "noun", "ความล่าช้า, การดีเลย์", "Heavy rain caused a two-hour delay for all flights to Tokyo.", "A2"},
	{"layover", "noun", "การแวะพักเปลี่ยนเครื่อง", "We have a three-hour layover in Singapore before flying to London.", "B2"},
	{"passport", "noun", "หนังสือเดินทาง, พาสปอร์ต", "Make sure your passport is valid for at least six months before traveling.", "A1"},
	{"visa", "noun", "วีซ่า, ใบอนุญาตเข้าเมือง", "Thai citizens do not need a tourist visa for short trips to Japan.", "A2"},
	{"immigration", "noun", "ด่านตรวจคนเข้าเมือง (ตม.)", "The queue at immigration moved faster than we expected.", "B1"},
	{"terminal", "noun", "อาคารผู้โดยสาร", "International flights depart from Terminal 2.", "B1"},
	{"gate", "noun", "ประตูทางออกขึ้นเครื่อง", "Boarding will begin at Gate C5 in fifteen minutes.", "A2"},
	{"aisle seat", "noun", "ที่นั่งติดทางเดิน", "I prefer an aisle seat on long flights so I can stretch my legs.", "B1"},
	{"window seat", "noun", "ที่นั่งริมหน้าต่าง", "She booked a window seat to enjoy the view of the clouds.", "A2"},
	{"turbulence", "noun", "สภาพอากาศแปรปรวน (เครื่องบินตกหลุมอากาศ)", "Please fasten your seatbelt as we are experiencing slight turbulence.", "B2"},
	{"jet lag", "noun", "อาการอ่อนเพลียจากการเดินทางข้ามเขตเวลา", "Drinking plenty of water helps reduce jet lag after a long flight.", "B2"},
	{"duty-free", "adjective", "ปลอดภาษี", "He bought some chocolates and perfume at the duty-free shop.", "B1"},
	{"itinerary", "noun", "กำหนดการเดินทาง, แผนการท่องเที่ยว", "Our travel agent emailed us the complete itinerary for our five-day trip.", "B2"},
	{"round-trip", "adjective", "ไป-กลับ", "A round-trip ticket is usually cheaper than booking two separate flights.", "B1"},
	{"one-way", "adjective", "เที่ยวเดียว", "She bought a one-way ticket to Chiang Mai because she was not sure when to return.", "A2"},
	{"direct flight", "noun", "เที่ยวบินตรง (ไม่แวะพัก)", "We chose a direct flight to save time and avoid changing planes.", "B1"},
	{"connecting flight", "noun", "เที่ยวบินต่อเครื่อง", "We had to run across the airport to catch our connecting flight.", "B1"},
	{"luggage", "noun", "กระเป๋าเดินทาง, สัมภาระ", "Could you help me carry my luggage up to the room?", "A2"},
	{"suitcase", "noun", "กระเป๋าเดินทางแบบแข็ง/มีล้อลาก", "I packed three shirts and a jacket in my suitcase.", "A1"},
	{"security check", "noun", "จุดตรวจความปลอดภัย (สนามบิน)", "Please remove your laptop and liquids before the security check.", "A2"},
	{"overweight", "adjective", "น้ำหนักเกินกำหนด", "If your bag is overweight, you will have to pay an extra fee.", "B1"},

	// Hotel & Accommodation
	{"accommodation", "noun", "ที่พักอาศัย, โรงแรมที่พัก", "The tour package includes flights, meals, and hotel accommodation.", "B1"},
	{"reservation", "noun", "การจอง (โรงแรม/ร้านอาหาร/ตั๋ว)", "I have a reservation under the name Somchai for two nights.", "A2"},
	{"reception", "noun", "แผนกต้อนรับ", "Please leave your room key at the reception when you go out.", "A2"},
	{"front desk", "noun", "เคาน์เตอร์ต้อนรับส่วนหน้า", "Dial zero to contact the front desk at any time.", "A2"},
	{"concierge", "noun", "พนักงานอำนวยความสะดวกของโรงแรม (ช่วยจองทัวร์/รถ/ร้านอาหาร)", "The hotel concierge recommended a wonderful local seafood restaurant.", "C1"},
	{"housekeeping", "noun", "แผนกแม่บ้านทำความสะอาดห้องพัก", "Could you send housekeeping to bring fresh towels to Room 405?", "B1"},
	{"room service", "noun", "บริการสั่งอาหารมาส่งที่ห้องพัก", "We were too tired to go out, so we ordered dinner from room service.", "A2"},
	{"amenity", "noun", "สิ่งอำนวยความสะดวก (ในโรงแรม/ที่พัก)", "Each room comes with basic amenities such as shampoo, slippers, and a hairdryer.", "B2"},
	{"complimentary", "adjective", "ฟรี, อภินันทนาการจากทางโรงแรม", "Guests receive complimentary breakfast and high-speed Wi-Fi.", "B2"},
	{"suite", "noun", "ห้องสวีท, ห้องพักขนาดใหญ่พิเศษ", "They upgraded us to an ocean-view suite for our anniversary.", "B1"},
	{"single room", "noun", "ห้องพักเดี่ยว (สำหรับ 1 ท่าน)", "I would like to book a single room for three nights.", "A1"},
	{"double room", "noun", "ห้องพักเตียงใหญ่ (1 เตียงสำหรับ 2 ท่าน)", "We reserved a double room with a king-size bed.", "A2"},
	{"twin room", "noun", "ห้องพักเตียงคู่ (2 เตียงเดี่ยว)", "Since we are traveling as friends, we asked for a twin room.", "A2"},
	{"vacancy", "noun", "ห้องว่าง", "Do you have any vacancies for tonight?", "B2"},
	{"fully booked", "adjective", "เต็มแล้ว, ถูกจองเต็มหมดแล้ว", "All hotels near the beach are fully booked during the long weekend.", "B1"},
	{"deposit", "noun", "เงินมัดจำ", "The hotel requires a 1,000-baht deposit upon check-in.", "B1"},
	{"key card", "noun", "คีย์การ์ดเข้าห้องพัก", "Tap your key card on the sensor to unlock the door.", "A2"},
	{"lobby", "noun", "ล็อบบี้, ห้องโถงต้อนรับ", "Let's meet in the hotel lobby at 8:00 a.m. tomorrow.", "A2"},
	{"lounge", "noun", "ห้องรับรอง, เลานจ์", "Business class passengers can relax in the airport lounge before boarding.", "B1"},
	{"balcony", "noun", "ระเบียงห้อง", "Our room has a private balcony overlooking the mountains.", "A2"},
	{"laundry service", "noun", "บริการซักรีดของโรงแรม", "The hotel offers same-day laundry service if you submit your clothes before 9 a.m.", "B1"},
	{"wake-up call", "noun", "บริการโทรปลุกของโรงแรม", "I requested a 5:30 a.m. wake-up call so I wouldn't miss my flight.", "B1"},
	{"cancellation", "noun", "การยกเลิกการจอง", "This booking includes free cancellation up to 48 hours before arrival.", "B1"},
	{"refund", "noun", "การคืนเงิน", "We received a full refund after the tour was canceled due to bad weather.", "B1"},
	{"upgrade", "verb", "อัปเกรด (ห้องพัก/ที่นั่งให้ระดับสูงขึ้น)", "The airline offered to upgrade my seat for a small fee.", "B1"},
	{"hospitality", "noun", "การต้อนรับขับสู้, อุตสาหกรรมการบริการและโรงแรม", "Thailand is world-famous for its warm hospitality.", "B2"},
	{"hostel", "noun", "โฮสเทล, ที่พักราคาประหยัดแบบห้องรวม", "Staying at a hostel is a great way to meet other budget travelers.", "A2"},
	{"resort", "noun", "รีสอร์ต, ที่พักตากอากาศ", "We spent four relaxing days at a beachfront resort in Phuket.", "A2"},
	{"homestay", "noun", "โฮมสเตย์, การพักกับครอบครัวท้องถิ่น", "Staying at a homestay gave us a chance to experience local culture.", "B1"},
	{"all-inclusive", "adjective", "รวมทุกอย่างแล้ว (ที่พัก อาหาร เครื่องดื่ม กิจกรรม)", "They booked an all-inclusive resort so they didn't have to worry about extra costs.", "B2"},
	{"bellboy", "noun", "พนักงานยกกระเป๋าของโรงแรม", "The bellboy kindly carried our heavy bags to the elevator.", "B1"},
	{"elevator", "noun", "ลิฟต์", "Take the elevator to the fifth floor and turn left.", "A2"},

	// Transportation & Directions
	{"shuttle", "noun", "รถรับ-ส่ง (เช่น รถรับส่งสนามบินหรือโรงแรม)", "The hotel provides a free shuttle bus to the airport every hour.", "B1"},
	{"subway", "noun", "รถไฟใต้ดิน", "Taking the subway is the fastest way to avoid traffic jams.", "A2"},
	{"fare", "noun", "ค่าโดยสาร", "How much is the taxi fare from the airport to downtown?", "B1"},
	{"platform", "noun", "ชานชาลารถไฟ", "The express train to Osaka leaves from Platform 4.", "A2"},
	{"route", "noun", "เส้นทาง", "We took the scenic route along the coast instead of the highway.", "B1"},
	{"destination", "noun", "จุดหมายปลายทาง", "Kyoto is one of the most popular travel destinations in Asia.", "B1"},
	{"transfer", "noun", "การเปลี่ยนสายรถ/เปลี่ยนเครื่อง, บริการรถรับส่ง", "Airport transfer can be arranged directly through the hotel.", "B1"},
	{"car rental", "noun", "การเช่ารถ", "We picked up our car rental right outside the airport terminal.", "A2"},
	{"navigation", "noun", "การนำทาง", "Offline maps are very helpful for navigation when you have no mobile signal.", "B2"},
	{"intersection", "noun", "ทางแยก, สี่แยก", "Turn right at the next intersection and the hotel is on your left.", "B1"},
	{"pedestrian", "noun", "คนเดินเท้า", "This street is a pedestrian zone, so no cars are allowed.", "B2"},
	{"crosswalk", "noun", "ทางม้าลาย", "Always wait for the green signal before crossing at the crosswalk.", "B1"},
	{"timetable", "noun", "ตารางเวลาเดินรถ/รถไฟ", "Let's check the ferry timetable so we don't miss the last boat.", "A2"},
	{"ferry", "noun", "เรือข้ามฟาก, เรือเฟอร์รี", "The ferry to Koh Samui takes about 90 minutes.", "A2"},
	{"cruise", "noun", "การล่องเรือสำราญ", "They went on a dinner cruise along the Chao Phraya River.", "B1"},

	// Sightseeing, Money & Safety
	{"sightseeing", "noun", "การเที่ยวชมสถานที่สำคัญ", "We spent the whole afternoon sightseeing in the old town.", "A2"},
	{"landmark", "noun", "สถานที่สำคัญที่เป็นสัญลักษณ์ของเมือง", "Wat Arun is a famous landmark in Bangkok.", "B1"},
	{"attraction", "noun", "สถานที่ท่องเที่ยวที่น่าสนใจ", "The night market is the main tourist attraction in this city.", "B1"},
	{"souvenir", "noun", "ของฝาก, ของที่ระลึก", "I bought some handmade keychains as souvenirs for my friends.", "A2"},
	{"excursion", "noun", "ทริปท่องเที่ยวระยะสั้นแบบไปเช้าเย็นกลับ", "Our hotel organized a half-day excursion to the nearby waterfall.", "B2"},
	{"guided tour", "noun", "ทัวร์พร้อมไกด์นำเที่ยว", "We joined a guided tour to learn more about the history of the palace.", "B1"},
	{"tour guide", "noun", "ไกด์นำเที่ยว, มัคคุเทศก์", "Our tour guide spoke both English and Thai fluently.", "A2"},
	{"brochure", "noun", "แผ่นพับแนะนำข้อมูลท่องเที่ยว", "You can pick up a free city map and brochure at the information desk.", "B1"},
	{"admission", "noun", "ค่าเข้าชมสถานที่", "Museum admission is free for children under twelve.", "B2"},
	{"currency exchange", "noun", "การแลกเปลี่ยนเงินตราต่างประเทศ", "You usually get a better rate at a currency exchange booth in the city.", "B1"},
	{"exchange rate", "noun", "อัตราแลกเปลี่ยนเงินตรา", "I checked the exchange rate before converting Thai baht to Japanese yen.", "B1"},
	{"travel insurance", "noun", "ประกันการเดินทาง", "Always buy travel insurance in case of medical emergencies or lost baggage.", "B1"},
	{"embassy", "noun", "สถานทูต", "If you lose your passport abroad, contact your embassy immediately.", "B2"},
	{"scenery", "noun", "ทิวทัศน์, วิวธรรมชาติ", "The mountain scenery along the train ride was breathtaking.", "B1"},
	{"panoramic", "adjective", "แบบพาโนรามา, มุมกว้างรอบทิศ", "The rooftop bar offers a panoramic view of the entire city.", "C1"},
	{"heritage", "noun", "มรดกทางวัฒนธรรม/ประวัติศาสตร์", "Ayutthaya is recognized as a UNESCO World Heritage site.", "B2"},
	{"monument", "noun", "อนุสาวรีย์, โบราณสถาน", "Tourists gathered around the historic monument to take photos.", "B1"},
	{"museum", "noun", "พิพิธภัณฑ์", "We visited the national museum to see ancient art and artifacts.", "A1"},
	{"theme park", "noun", "สวนสนุก", "The kids were so excited to spend the day at the theme park.", "A2"},
	{"backpacker", "noun", "นักท่องเที่ยวแบบแบ็กแพ็กเกอร์ (สะพายเป้เที่ยวประหยัด)", "This neighborhood is full of cafes and hostels popular with backpackers.", "B1"},
	{"peak season", "noun", "ฤดูกาลท่องเที่ยว (ช่วงไฮซีซัน)", "Flight prices tend to double during peak season in December.", "B2"},
	{"off-season", "noun", "นอกฤดูกาลท่องเที่ยว (ช่วงโลว์ซีซัน)", "Traveling in the off-season means fewer crowds and cheaper hotel rates.", "B2"},
	{"local cuisine", "noun", "อาหารท้องถิ่น", "Trying the local cuisine is my favorite part of visiting a new country.", "B2"},
	{"receipt", "noun", "ใบเสร็จรับเงิน", "Could I have a receipt for my hotel stay, please?", "A2"},
	{"tip", "noun", "เงินทิป, ค่าตอบแทนพิเศษให้พนักงานบริการ", "In the United States, it is customary to leave a 15–20% tip at restaurants.", "A2"},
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

	// 1. Ensure 'travel' tag exists in public_tags (GORM ORM OnConflict DoNothing)
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&publicTagRow{Name: targetCategory}).Error; err != nil {
		log.Fatalf("Failed to upsert public_tags '%s': %v", targetCategory, err)
	}
	log.Printf("Ensured public_tags '%s' exists", targetCategory)

	// 2. Load existing words in 'travel' category via Raw SQL
	type existingRow struct {
		ID   uuid.UUID `gorm:"column:id"`
		Word string    `gorm:"column:word"`
	}
	var existing []existingRow
	if err := db.Raw(
		`SELECT id, word FROM public_word_bank WHERE category = ?`,
		targetCategory,
	).Scan(&existing).Error; err != nil {
		log.Fatalf("Failed to fetch existing words: %v", err)
	}

	existingByWord := make(map[string]uuid.UUID, len(existing))
	for _, r := range existing {
		existingByWord[strings.ToLower(strings.TrimSpace(r.Word))] = r.ID
	}

	inserted := 0
	updated := 0

	// 3. Upsert each word via GORM ORM (Create or Updates)
	for _, w := range travelWords {
		key := strings.ToLower(strings.TrimSpace(w.Word))
		if id, ok := existingByWord[key]; ok {
			if err := db.Model(&publicWordRow{}).Where("id = ?", id).Updates(map[string]interface{}{
				"word":       w.Word,
				"type":       strPtr(w.Type),
				"meaning":    w.Meaning,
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

	fmt.Printf("Done! category=%q inserted=%d updated=%d total_seed=%d\n",
		targetCategory, inserted, updated, len(travelWords))
}

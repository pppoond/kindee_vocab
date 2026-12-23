import type { Metadata } from "next"

export const metadata: Metadata = {
  title: "Fill in the Blank — เกมเติมคำศัพท์ในประโยคภาษาอังกฤษ (CEFR A1–C1)",
  description:
    "ฝึกเลือกคำศัพท์ภาษาอังกฤษเติมลงในช่องว่างของประโยคจริง เลือกระดับความยาก A1–C1 จากคลัง Oxford 3000 หรือคลังศัพท์ส่วนตัว พร้อมเสียงอ่านและคำใบ้ภาษาไทย เล่นฟรี!",
  keywords: [
    "เติมคำในประโยคภาษาอังกฤษ",
    "Fill in the Blank",
    "แบบฝึกหัดเติมคำศัพท์",
    "TOEIC Part 5",
    "Oxford 3000",
    "Kindee Vocab",
  ],
  alternates: {
    canonical: "/games/fill-blank",
  },
}

export default function FillBlankLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return children
}

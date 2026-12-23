import type { Metadata } from "next"

export const metadata: Metadata = {
  title: "Listening Challenge — เกมฝึกฟังคำศัพท์ภาษาอังกฤษฟรี",
  description:
    "ฝึกทักษะการฟังภาษาอังกฤษ! ฟังเสียงคำศัพท์แล้วเลือกความหมายหรือเขียนตามคำบอก (Dictation) จากคลัง Oxford 3000 และคลังศัพท์ของคุณเอง เล่นฟรีบน Kindee Vocab",
  keywords: [
    "ฝึกฟังภาษาอังกฤษ",
    "Listening Challenge",
    "เขียนตามคำบอกภาษาอังกฤษ",
    "ฝึกฟังคำศัพท์",
    "Kindee Vocab",
  ],
  alternates: {
    canonical: "/games/listening",
  },
}

export default function ListeningLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return children
}

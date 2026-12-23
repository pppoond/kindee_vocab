import type { Metadata } from "next"

export const metadata: Metadata = {
  title: "Weekly Leaderboard — อันดับนักผจญภัยคำศัพท์ประจำสัปดาห์",
  description:
    "ดูอันดับผู้เล่นที่สะสมคำตอบถูก, XP และ Daily Streak สูงสุดประจำสัปดาห์บน Kindee Vocab แข่งขันท่องคำศัพท์ภาษาอังกฤษแบบสนุกๆ",
  alternates: {
    canonical: "/leaderboard",
  },
}

export default function LeaderboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return children
}

import { Metadata } from "next"
import { serverApi } from "@/lib/api/server"
import { NavigationMenu } from "@/components/navigation-menu"
import { StoriesListClient } from "./StoriesListClient"
import { BookOpen } from "lucide-react"

const baseUrl = process.env.NEXT_PUBLIC_APP_URL || "https://kindee-vocab.vercel.app"

export const metadata: Metadata = {
  title: "เรื่องสั้นภาษาอังกฤษ-ไทย ฝึกอ่านพร้อมไฮไลต์คำศัพท์ | Kindee Vocab",
  description:
    "ฝึกอ่านภาษาอังกฤษจากเรื่องสั้นสองภาษา (English-Thai Interactive Stories) แบ่งระดับ CEFR A1-C1 พร้อมคำแปลทีละย่อหน้า เสียงอ่านออกเสียง และกดเก็บคำศัพท์เข้าคลังส่วนตัวได้ทันที",
  keywords: [
    "เรื่องสั้นภาษาอังกฤษ",
    "ฝึกอ่านภาษาอังกฤษ",
    "นิทานภาษาอังกฤษแปลไทย",
    "บทความภาษาอังกฤษแปลไทย",
    "เรียนภาษาอังกฤษจากการอ่าน",
    "Kindee Vocab",
  ],
  alternates: {
    canonical: `${baseUrl}/stories`,
  },
  openGraph: {
    title: "เรื่องสั้นภาษาอังกฤษ-ไทย ฝึกอ่านพร้อมไฮไลต์คำศัพท์ | Kindee Vocab",
    description:
      "ฝึกอ่านภาษาอังกฤษจากเรื่องสั้นสองภาษา พร้อมคำแปลทีละย่อหน้า เสียงอ่าน และเก็บคำศัพท์เข้าคลังส่วนตัวได้ทันที",
    url: `${baseUrl}/stories`,
    type: "website",
    locale: "th_TH",
    siteName: "Kindee Vocab",
  },
}

export default async function StoriesPage() {
  const res = await serverApi.getPublishedStories()
  const stories = res.success && res.data ? res.data : []

  return (
    <div className="min-h-screen bg-zinc-50/60 dark:bg-zinc-950 text-zinc-900 dark:text-zinc-100">
      <header className="sticky top-0 z-30 border-b border-zinc-200/70 dark:border-zinc-800/70 bg-white/85 dark:bg-zinc-950/85 backdrop-blur-xl">
        <div className="mx-auto max-w-6xl px-4 sm:px-6 h-16 flex items-center justify-between gap-4">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-xl bg-amber-500/10 border border-amber-500/20 text-amber-600 dark:text-amber-400">
              <BookOpen className="h-5 w-5" />
            </div>
            <div>
              <h1 className="text-base sm:text-lg font-bold tracking-tight leading-tight">
                Interactive Stories
              </h1>
              <p className="text-xs text-muted-foreground hidden sm:block">
                ฝึกอ่านเรื่องสั้นอังกฤษ-ไทย พร้อมเก็บคำศัพท์
              </p>
            </div>
          </div>
          <NavigationMenu />
        </div>
      </header>

      <main className="mx-auto max-w-6xl px-4 sm:px-6 py-8 sm:py-10">
        <StoriesListClient initialStories={stories} />
      </main>
    </div>
  )
}

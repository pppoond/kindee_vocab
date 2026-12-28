"use client"

import { useMemo, useState } from "react"
import Link from "next/link"
import type { StoryItem } from "@/lib/api/client"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardFooter, CardHeader } from "@/components/ui/card"
import {
  BookOpen,
  Clock,
  Search,
  Sparkles,
  ArrowRight,
  Bookmark,
} from "lucide-react"

const CATEGORY_LABELS: Record<string, string> = {
  "daily-life": "ชีวิตประจำวัน",
  travel: "ท่องเที่ยว",
  work: "การทำงาน",
  culture: "วัฒนธรรม",
  mystery: "ลึกลับ",
  food: "อาหาร",
  technology: "เทคโนโลยี",
}

const LEVEL_STYLES: Record<string, string> = {
  A1: "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30",
  A2: "bg-teal-500/15 text-teal-700 dark:text-teal-300 border-teal-500/30",
  B1: "bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-500/30",
  B2: "bg-orange-500/15 text-orange-700 dark:text-orange-300 border-orange-500/30",
  C1: "bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-500/30",
  C2: "bg-purple-500/15 text-purple-700 dark:text-purple-300 border-purple-500/30",
}

const LEVELS = ["all", "A1", "A2", "B1", "B2", "C1"]

export function getCategoryLabel(category: string): string {
  return CATEGORY_LABELS[category.toLowerCase()] || category
}

export function getLevelStyle(level: string): string {
  return (
    LEVEL_STYLES[level.toUpperCase()] ||
    "bg-zinc-500/15 text-zinc-700 dark:text-zinc-300 border-zinc-500/30"
  )
}

export function StoriesListClient({
  initialStories,
}: {
  initialStories: StoryItem[]
}) {
  const [search, setSearch] = useState("")
  const [selectedLevel, setSelectedLevel] = useState("all")
  const [selectedCategory, setSelectedCategory] = useState("all")

  const categories = useMemo(() => {
    const set = new Set<string>()
    initialStories.forEach((s) => {
      if (s.category) set.add(s.category.toLowerCase())
    })
    return ["all", ...Array.from(set)]
  }, [initialStories])

  const filteredStories = useMemo(() => {
    const q = search.trim().toLowerCase()
    return initialStories.filter((story) => {
      if (
        selectedLevel !== "all" &&
        story.level.toUpperCase() !== selectedLevel
      ) {
        return false
      }
      if (
        selectedCategory !== "all" &&
        story.category.toLowerCase() !== selectedCategory
      ) {
        return false
      }
      if (!q) return true

      const inText =
        story.title.toLowerCase().includes(q) ||
        story.title_th.toLowerCase().includes(q) ||
        story.summary.toLowerCase().includes(q) ||
        story.summary_th.toLowerCase().includes(q)

      const inVocab = (story.vocab_highlights || []).some(
        (v) =>
          v.word.toLowerCase().includes(q) ||
          v.meaning.toLowerCase().includes(q)
      )

      return inText || inVocab
    })
  }, [initialStories, search, selectedLevel, selectedCategory])

  return (
    <div className="space-y-8">
      {/* Hero Banner */}
      <section className="relative overflow-hidden rounded-3xl border border-amber-500/20 bg-gradient-to-br from-amber-500/10 via-orange-500/5 to-transparent p-6 sm:p-8">
        <div className="max-w-2xl space-y-3">
          <Badge
            variant="outline"
            className="bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-500/30 gap-1.5 px-3 py-1"
          >
            <Sparkles className="h-3.5 w-3.5" />
            English-Thai Interactive Reading
          </Badge>
          <h2 className="text-2xl sm:text-3xl font-extrabold tracking-tight">
            ฝึกอ่านเรื่องสั้นภาษาอังกฤษ พร้อมคำแปลและคลังศัพท์ในตัว
          </h2>
          <p className="text-sm sm:text-base text-muted-foreground leading-relaxed">
            เลือกอ่านเรื่องสั้นตามระดับ CEFR เปิด-ปิดคำแปลภาษาไทยทีละย่อหน้า
            กดฟังเสียงอ่าน และแตะคำศัพท์ไฮไลต์เพื่อเก็บเข้าคลังศัพท์ส่วนตัวได้ทันที
          </p>
        </div>
      </section>

      {/* Search & Filters */}
      <section className="space-y-4">
        <div className="relative max-w-md">
          <Search className="absolute left-3.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="ค้นหาชื่อเรื่อง หรือคำศัพท์ในเรื่อง..."
            className="pl-10 rounded-full bg-white dark:bg-zinc-900"
          />
        </div>

        <div className="flex flex-wrap items-center gap-4">
          {/* Level Filter */}
          <div className="flex flex-wrap items-center gap-1.5">
            <span className="text-xs font-semibold text-muted-foreground mr-1">
              ระดับ:
            </span>
            {LEVELS.map((lvl) => (
              <button
                key={lvl}
                onClick={() => setSelectedLevel(lvl)}
                className={`px-3 py-1 rounded-full text-xs font-semibold transition-all border ${
                  selectedLevel === lvl
                    ? "bg-amber-500 text-white border-amber-500 shadow-sm"
                    : "bg-white dark:bg-zinc-900 text-zinc-600 dark:text-zinc-300 border-zinc-200 dark:border-zinc-800 hover:border-amber-500/50"
                }`}
              >
                {lvl === "all" ? "ทุกระดับ" : lvl}
              </button>
            ))}
          </div>

          {/* Category Filter */}
          {categories.length > 2 && (
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-xs font-semibold text-muted-foreground mr-1">
                หมวดหมู่:
              </span>
              {categories.map((cat) => (
                <button
                  key={cat}
                  onClick={() => setSelectedCategory(cat)}
                  className={`px-3 py-1 rounded-full text-xs font-semibold transition-all border ${
                    selectedCategory === cat
                      ? "bg-zinc-900 text-white dark:bg-zinc-100 dark:text-zinc-900 border-transparent shadow-sm"
                      : "bg-white dark:bg-zinc-900 text-zinc-600 dark:text-zinc-300 border-zinc-200 dark:border-zinc-800 hover:border-zinc-400"
                  }`}
                >
                  {cat === "all" ? "ทั้งหมด" : getCategoryLabel(cat)}
                </button>
              ))}
            </div>
          )}
        </div>
      </section>

      {/* Stories Grid */}
      {filteredStories.length === 0 ? (
        <div className="rounded-2xl border border-dashed border-zinc-300 dark:border-zinc-800 p-12 text-center space-y-2">
          <BookOpen className="h-10 w-10 mx-auto text-muted-foreground/60" />
          <p className="font-semibold text-zinc-700 dark:text-zinc-300">
            ไม่พบเรื่องสั้นที่ตรงกับเงื่อนไข
          </p>
          <p className="text-sm text-muted-foreground">
            ลองเปลี่ยนคำค้นหาหรือเลือกหมวดหมู่อื่นดูนะครับ
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {filteredStories.map((story) => {
            const highlights = Array.isArray(story.vocab_highlights)
              ? story.vocab_highlights
              : []

            return (
              <Link
                key={story.id}
                href={`/stories/${encodeURIComponent(story.slug)}`}
                className="group block h-full"
              >
                <Card className="h-full flex flex-col justify-between bg-white dark:bg-zinc-900/90 border-zinc-200/80 dark:border-zinc-800 hover:border-amber-500/60 hover:shadow-lg hover:shadow-amber-500/5 transition-all duration-200 rounded-2xl overflow-hidden">
                  <CardHeader className="space-y-3 pb-3">
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-1.5 flex-wrap">
                        <Badge
                          variant="outline"
                          className={`font-bold ${getLevelStyle(story.level)}`}
                        >
                          {story.level}
                        </Badge>
                        <Badge
                          variant="secondary"
                          className="text-xs font-medium"
                        >
                          {getCategoryLabel(story.category)}
                        </Badge>
                      </div>
                      <span className="inline-flex items-center gap-1 text-xs text-muted-foreground shrink-0">
                        <Clock className="h-3.5 w-3.5" />
                        {story.reading_time_minutes} นาที
                      </span>
                    </div>

                    <div>
                      <h3 className="text-lg font-bold tracking-tight group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors line-clamp-2">
                        {story.title}
                      </h3>
                      <p className="text-sm font-medium text-amber-600/90 dark:text-amber-400/90 mt-0.5 line-clamp-1">
                        {story.title_th}
                      </p>
                    </div>
                  </CardHeader>

                  <CardContent className="space-y-4 flex-1">
                    <div className="space-y-1.5">
                      <p className="text-sm text-zinc-700 dark:text-zinc-300 line-clamp-3 leading-relaxed">
                        {story.summary_th}
                      </p>
                      <p className="text-xs text-muted-foreground line-clamp-2">
                        {story.summary}
                      </p>
                    </div>

                    {highlights.length > 0 && (
                      <div className="flex flex-wrap gap-1.5 pt-1">
                        {highlights.slice(0, 4).map((v) => (
                          <span
                            key={v.word}
                            className="inline-flex items-center px-2 py-0.5 rounded-md text-xs font-medium bg-amber-500/10 text-amber-800 dark:text-amber-300 border border-amber-500/20"
                          >
                            {v.word}
                          </span>
                        ))}
                        {highlights.length > 4 && (
                          <span className="inline-flex items-center px-2 py-0.5 rounded-md text-xs text-muted-foreground bg-zinc-100 dark:bg-zinc-800">
                            +{highlights.length - 4} คำ
                          </span>
                        )}
                      </div>
                    )}
                  </CardContent>

                  <CardFooter className="pt-3 border-t border-zinc-100 dark:border-zinc-800/80 flex items-center justify-between text-xs">
                    <span className="inline-flex items-center gap-1.5 text-muted-foreground font-medium">
                      <Bookmark className="h-3.5 w-3.5 text-amber-500" />
                      {highlights.length} คำศัพท์เด่น
                    </span>
                    <span className="inline-flex items-center gap-1 font-semibold text-amber-600 dark:text-amber-400 group-hover:translate-x-0.5 transition-transform">
                      เริ่มอ่าน
                      <ArrowRight className="h-3.5 w-3.5" />
                    </span>
                  </CardFooter>
                </Card>
              </Link>
            )
          })}
        </div>
      )}
    </div>
  )
}

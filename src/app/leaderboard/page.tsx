"use client"

import { useEffect, useState } from "react"
import Link from "next/link"
import { apiClient, LeaderboardEntry } from "@/lib/api/client"
import { getAvatarImage } from "@/components/player-profile-card"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { ThemeToggle } from "@/components/theme-toggle"
import { Loading } from "@/components/ui/loading"
import { ArrowLeft, Trophy, Flame, Crown, Sparkles, Gamepad2 } from "lucide-react"

export default function LeaderboardPage() {
  const [entries, setEntries] = useState<LeaderboardEntry[]>([])
  const [currentUserId, setCurrentUserId] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    async function load() {
      const [lbRes, meRes] = await Promise.all([
        apiClient.getLeaderboard(20),
        apiClient.getMe(),
      ])
      if (lbRes.success && lbRes.data) {
        setEntries(lbRes.data)
      }
      if (meRes.success && meRes.data) {
        setCurrentUserId(meRes.data.id)
      }
      setLoading(false)
    }
    load()
  }, [])

  const top3 = entries.slice(0, 3)

  return (
    <div className="min-h-screen bg-zinc-50 dark:bg-black text-foreground pb-20">
      <header className="sticky top-0 z-10 border-b bg-white/80 backdrop-blur-md dark:bg-black/80">
        <div className="mx-auto flex max-w-4xl items-center justify-between p-4">
          <Button variant="pill-secondary" size="pill-sm" asChild>
            <Link href={currentUserId ? "/dashboard" : "/"}>
              <ArrowLeft className="mr-2 h-4 w-4" />
              {currentUserId ? "Dashboard" : "หน้าแรก"}
            </Link>
          </Button>
          <div className="flex items-center gap-2">
            <Button variant="pill-outline" size="pill-sm" className="gap-1.5" asChild>
              <Link href="/games">
                <Gamepad2 className="h-4 w-4" /> เล่นเกมเก็บแต้ม
              </Link>
            </Button>
            <ThemeToggle />
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-4xl px-4 pt-10">
        <div className="text-center mb-10 space-y-2">
          <div className="inline-flex items-center gap-2 rounded-full bg-amber-500/15 px-4 py-1.5 text-xs font-bold text-amber-600 dark:text-amber-400 border border-amber-500/30">
            <Trophy className="h-4 w-4" /> WEEKLY RANKING (7 วันล่าสุด)
          </div>
          <h1 className="text-3xl sm:text-5xl font-black tracking-tight bg-gradient-to-r from-amber-400 via-orange-500 to-rose-500 bg-clip-text text-transparent">
            Hall of Vocab Heroes
          </h1>
          <p className="text-muted-foreground">จัดอันดับผู้พิชิตคำศัพท์ที่ตอบถูกมากที่สุดประจำสัปดาห์</p>
        </div>

        {loading ? (
          <div className="py-20 flex justify-center">
            <Loading text="กำลังโหลดอันดับ..." />
          </div>
        ) : entries.length === 0 ? (
          <Card className="border-dashed p-12 text-center">
            <p className="text-muted-foreground mb-4">ยังไม่มีผู้เล่นในสัปดาห์นี้ เป็นคนแรกที่ขึ้นอันดับ 1 เลย!</p>
            <Button variant="pill-chart-4" asChild>
              <Link href="/games">เริ่มเล่นเกมเลย</Link>
            </Button>
          </Card>
        ) : (
          <div className="space-y-8">
            {/* Top 3 Podium */}
            {top3.length > 0 && (
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 items-end">
                {top3.map((item) => {
                  const medal =
                    item.rank === 1
                      ? "border-amber-400/60 bg-gradient-to-b from-amber-500/15 to-transparent"
                      : item.rank === 2
                      ? "border-zinc-400/50 bg-gradient-to-b from-zinc-400/15 to-transparent"
                      : "border-orange-700/50 bg-gradient-to-b from-orange-700/15 to-transparent"
                  const isMe = currentUserId === item.user_id

                  return (
                    <Card
                      key={item.user_id}
                      className={`relative overflow-hidden rounded-3xl border-2 ${medal} ${
                        isMe ? "ring-2 ring-amber-500" : ""
                      } ${item.rank === 1 ? "sm:order-2 sm:-translate-y-3" : item.rank === 2 ? "sm:order-1" : "sm:order-3"}`}
                    >
                      <CardContent className="p-6 flex flex-col items-center text-center gap-3">
                        <div className="flex items-center gap-1 font-black text-lg">
                          {item.rank === 1 && <Crown className="h-5 w-5 text-amber-500 fill-amber-400" />}
                          <span>#{item.rank}</span>
                        </div>
                        <img
                          src={getAvatarImage(item.avatar_id)}
                          alt={item.display_name}
                          className="h-20 w-20 object-contain pixelated drop-shadow-md"
                        />
                        <div>
                          <p className="font-black text-base line-clamp-1">
                            {item.display_name} {isMe && <span className="text-amber-500">(คุณ)</span>}
                          </p>
                          <div className="flex items-center justify-center gap-1.5 mt-1">
                            <Badge variant="outline" className="text-[11px]">
                              Lv.{item.level}
                            </Badge>
                            {item.current_streak > 0 && (
                              <Badge variant="outline" className="text-[11px] gap-0.5 text-orange-500 border-orange-500/30">
                                <Flame className="h-3 w-3 fill-orange-500" />
                                {item.current_streak}
                              </Badge>
                            )}
                          </div>
                        </div>
                        <div className="pt-2 border-t border-border/50 w-full">
                          <p className="text-2xl font-black text-amber-500">{item.weekly_correct.toLocaleString()}</p>
                          <p className="text-xs text-muted-foreground">คำที่ตอบถูก ({item.weekly_games} เกม)</p>
                        </div>
                      </CardContent>
                    </Card>
                  )
                })}
              </div>
            )}

            {/* Full List */}
            <div className="space-y-2">
              {entries.map((item) => {
                const isMe = currentUserId === item.user_id
                return (
                  <div
                    key={item.user_id}
                    className={`flex items-center justify-between gap-4 rounded-2xl border p-3.5 sm:px-5 transition-all ${
                      isMe
                        ? "border-amber-500 bg-amber-500/10"
                        : "border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-950"
                    }`}
                  >
                    <div className="flex items-center gap-3 sm:gap-4 min-w-0">
                      <span className="w-7 text-center font-black text-lg text-muted-foreground">
                        {item.rank}
                      </span>
                      <img
                        src={getAvatarImage(item.avatar_id)}
                        alt={item.display_name}
                        className="h-11 w-11 object-contain pixelated shrink-0 rounded-xl bg-zinc-100 dark:bg-zinc-900 p-1"
                      />
                      <div className="min-w-0">
                        <p className="font-bold truncate">
                          {item.display_name} {isMe && <Badge className="ml-1 bg-amber-500 text-white text-[10px]">คุณ</Badge>}
                        </p>
                        <div className="flex items-center gap-2 text-xs text-muted-foreground">
                          <span className="flex items-center gap-0.5">
                            <Sparkles className="h-3 w-3 text-amber-500" /> Lv.{item.level} ({item.xp.toLocaleString()} XP)
                          </span>
                          {item.current_streak > 0 && (
                            <span className="flex items-center gap-0.5 text-orange-500 font-medium">
                              <Flame className="h-3 w-3 fill-orange-500" /> {item.current_streak}d
                            </span>
                          )}
                        </div>
                      </div>
                    </div>

                    <div className="text-right shrink-0">
                      <p className="text-lg font-black text-amber-500">{item.weekly_correct.toLocaleString()}</p>
                      <p className="text-[11px] text-muted-foreground">ตอบถูก</p>
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        )}
      </main>
    </div>
  )
}

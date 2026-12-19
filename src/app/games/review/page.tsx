"use client"

import { useEffect, useState, useCallback } from "react"
import Link from "next/link"
import { apiClient } from "@/lib/api/client"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { ThemeToggle } from "@/components/theme-toggle"
import { Loading } from "@/components/ui/loading"
import {
  ArrowLeft,
  Brain,
  Volume2,
  CheckCircle2,
  XCircle,
  Eye,
  RotateCcw,
  Sparkles,
  AlertTriangle,
} from "lucide-react"

type WeakWord = {
  id: string
  word: string
  type?: string
  meaning: string
  v2?: string
  v3?: string
  example?: string
  wrong_count: number
  correct_streak: number
}

export default function WeakWordsReviewPage() {
  const [queue, setQueue] = useState<WeakWord[]>([])
  const [initialTotal, setInitialTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [revealed, setRevealed] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [masteredCount, setMasteredCount] = useState(0)
  const [missedCount, setMissedCount] = useState(0)

  const loadWeakWords = useCallback(async () => {
    setLoading(true)
    const res = await apiClient.getWeakVocabularies(30)
    if (res.success && res.data) {
      setQueue(res.data)
      setInitialTotal(res.data.length)
      setMasteredCount(0)
      setMissedCount(0)
      setRevealed(false)
    }
    setLoading(false)
  }, [])

  useEffect(() => {
    loadWeakWords()
  }, [loadWeakWords])

  const speak = (text: string) => {
    if (typeof window !== "undefined" && "speechSynthesis" in window) {
      window.speechSynthesis.cancel()
      const u = new SpeechSynthesisUtterance(text)
      u.lang = "en-US"
      u.rate = 0.9
      window.speechSynthesis.speak(u)
    }
  }

  const current = queue[0] || null

  const handleAnswer = async (correct: boolean) => {
    if (!current || submitting) return
    setSubmitting(true)
    await apiClient.reviewVocabulary(current.id, correct)
    setSubmitting(false)
    setRevealed(false)

    if (correct) {
      setMasteredCount((c) => c + 1)
      setQueue((prev) => prev.slice(1))
    } else {
      setMissedCount((c) => c + 1)
      // Re-queue missed card to the back so user practices it again
      setQueue((prev) => [...prev.slice(1), { ...current, wrong_count: current.wrong_count + 1, correct_streak: 0 }])
    }
  }

  const completed = !loading && initialTotal > 0 && queue.length === 0

  return (
    <div className="min-h-screen bg-zinc-50 dark:bg-black text-foreground pb-20">
      <header className="sticky top-0 z-10 border-b bg-white/80 backdrop-blur-md dark:bg-black/80">
        <div className="mx-auto flex max-w-3xl items-center justify-between p-4">
          <Button variant="pill-secondary" size="pill-sm" asChild>
            <Link href="/games">
              <ArrowLeft className="mr-2 h-4 w-4" /> Games
            </Link>
          </Button>
          <div className="flex items-center gap-2 font-bold text-sm">
            <Brain className="h-4 w-4 text-rose-500" />
            <span>SRS Weak Words Review</span>
          </div>
          <ThemeToggle />
        </div>
      </header>

      <main className="mx-auto max-w-2xl px-4 pt-10">
        {loading ? (
          <div className="py-24 flex justify-center">
            <Loading text="กำลังจัดคิวคำศัพท์ที่ต้องทบทวน..." />
          </div>
        ) : initialTotal === 0 ? (
          <Card className="rounded-3xl p-10 text-center space-y-4">
            <div className="mx-auto w-fit p-4 rounded-2xl bg-emerald-500/10 text-emerald-500">
              <CheckCircle2 className="h-12 w-12" />
            </div>
            <h2 className="text-2xl font-black">สุดยอด! ไม่มีคำที่ค้างทบทวนตอนนี้</h2>
            <p className="text-muted-foreground">
              คุณทบทวนคำศัพท์ครบหมดแล้ว ลองเพิ่มคำศัพท์ใหม่หรือไปเล่นโหมดอื่นเพื่อเก็บ XP ต่อได้เลย
            </p>
            <div className="flex justify-center gap-3 pt-2">
              <Button variant="pill-outline" asChild>
                <Link href="/dashboard">ไปหน้า Dashboard</Link>
              </Button>
              <Button variant="pill-chart-4" asChild>
                <Link href="/games">เลือกเกมอื่น</Link>
              </Button>
            </div>
          </Card>
        ) : completed ? (
          <Card className="rounded-3xl p-10 text-center space-y-5 border-emerald-500/30 bg-gradient-to-b from-emerald-500/10 to-transparent">
            <div className="mx-auto w-fit p-4 rounded-2xl bg-emerald-500/20 text-emerald-500">
              <Sparkles className="h-12 w-12" />
            </div>
            <h2 className="text-3xl font-black">ทบทวนครบทุกคำแล้ว!</h2>
            <p className="text-muted-foreground">
              จำได้ <strong className="text-emerald-500">{masteredCount}</strong> คำ • ทบทวนซ้ำ{" "}
              <strong className="text-amber-500">{missedCount}</strong> ครั้ง • ระบบจัดรอบทบทวนถัดไป (SRS) ให้แล้ว!
            </p>
            <div className="flex justify-center gap-3 pt-2">
              <Button variant="pill-outline" onClick={loadWeakWords} className="gap-2">
                <RotateCcw className="h-4 w-4" /> ทบทวนรอบใหม่
              </Button>
              <Button variant="pill-chart-4" asChild>
                <Link href="/dashboard">กลับหน้า Dashboard</Link>
              </Button>
            </div>
          </Card>
        ) : current ? (
          <div className="space-y-6">
            {/* Progress */}
            <div className="flex items-center justify-between text-xs font-semibold text-muted-foreground">
              <span>เหลืออีก {queue.length} คำในคิว</span>
              <span className="text-emerald-500">ผ่านแล้ว {masteredCount} / {initialTotal}</span>
            </div>
            <div className="h-2 w-full rounded-full bg-zinc-200 dark:bg-zinc-800 overflow-hidden">
              <div
                className="h-full bg-gradient-to-r from-rose-500 to-amber-500 transition-all duration-500"
                style={{ width: `${Math.min(100, Math.round((masteredCount / initialTotal) * 100))}%` }}
              />
            </div>

            {/* Flashcard */}
            <Card className="rounded-3xl border-2 border-zinc-200 dark:border-zinc-800 shadow-lg overflow-hidden">
              <CardContent className="p-8 sm:p-10 text-center space-y-6">
                <div className="flex items-center justify-center gap-2 flex-wrap">
                  {current.type && <Badge variant="outline">{current.type}</Badge>}
                  {current.wrong_count > 0 && (
                    <Badge className="bg-rose-500/15 text-rose-500 border-rose-500/30 gap-1">
                      <AlertTriangle className="h-3 w-3" /> เคยผิด {current.wrong_count} ครั้ง
                    </Badge>
                  )}
                  <Badge variant="secondary">Streak: {current.correct_streak}</Badge>
                </div>

                <div className="space-y-3">
                  <h1 className="text-4xl sm:text-5xl font-black tracking-tight text-primary">
                    {current.word}
                  </h1>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    onClick={() => speak(current.word)}
                    className="rounded-full gap-1.5 text-muted-foreground hover:text-primary"
                  >
                    <Volume2 className="h-4 w-4" /> ฟังเสียงอ่าน
                  </Button>
                </div>

                {revealed ? (
                  <div className="pt-6 border-t border-border space-y-4 animate-in fade-in duration-300">
                    <p className="text-2xl font-bold text-amber-500">{current.meaning}</p>
                    {(current.v2 || current.v3) && (
                      <p className="text-sm font-mono text-muted-foreground">
                        V2: <span className="text-foreground font-semibold">{current.v2 || "-"}</span> • V3:{" "}
                        <span className="text-foreground font-semibold">{current.v3 || "-"}</span>
                      </p>
                    )}
                    {current.example && (
                      <p className="text-sm italic text-muted-foreground">&ldquo;{current.example}&rdquo;</p>
                    )}

                    <div className="grid grid-cols-2 gap-3 pt-4">
                      <Button
                        size="lg"
                        variant="outline"
                        disabled={submitting}
                        onClick={() => handleAnswer(false)}
                        className="rounded-2xl border-rose-500/40 text-rose-500 hover:bg-rose-500/10 gap-2 font-bold"
                      >
                        <XCircle className="h-5 w-5" /> ยังจำไม่ได้
                      </Button>
                      <Button
                        size="lg"
                        disabled={submitting}
                        onClick={() => handleAnswer(true)}
                        className="rounded-2xl bg-emerald-500 hover:bg-emerald-600 text-white gap-2 font-bold"
                      >
                        <CheckCircle2 className="h-5 w-5" /> จำได้แล้ว (+8 XP)
                      </Button>
                    </div>
                  </div>
                ) : (
                  <div className="pt-4">
                    <Button
                      size="lg"
                      variant="pill-chart-4"
                      onClick={() => setRevealed(true)}
                      className="px-10 gap-2 font-bold"
                    >
                      <Eye className="h-5 w-5" /> ดูคำแปล
                    </Button>
                  </div>
                )}
              </CardContent>
            </Card>
          </div>
        ) : null}
      </main>
    </div>
  )
}

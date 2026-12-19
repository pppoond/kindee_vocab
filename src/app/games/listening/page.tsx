"use client"

import { useEffect, useState, useCallback, useRef } from "react"
import Link from "next/link"
import { apiClient } from "@/lib/api/client"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { ThemeToggle } from "@/components/theme-toggle"
import { Loading } from "@/components/ui/loading"
import {
  ArrowLeft,
  Headphones,
  Volume2,
  Snail,
  CheckCircle2,
  XCircle,
  Trophy,
  RotateCcw,
} from "lucide-react"

type VocabWord = {
  id: string
  word: string
  meaning: string
  type?: string
}

type QuizType = "choice" | "dictation"

const ROUND_SIZE = 10

export default function ListeningModePage() {
  const [pool, setPool] = useState<VocabWord[]>([])
  const [questions, setQuestions] = useState<VocabWord[]>([])
  const [index, setIndex] = useState(0)
  const [options, setOptions] = useState<string[]>([])
  const [quizType, setQuizType] = useState<QuizType>("choice")
  const [phase, setPhase] = useState<"setup" | "playing" | "finished">("setup")
  const [loading, setLoading] = useState(true)
  const [typedAnswer, setTypedAnswer] = useState("")
  const [feedback, setFeedback] = useState<{ correct: boolean; message: string } | null>(null)
  const [correctCount, setCorrectCount] = useState(0)
  const [wrongCount, setWrongCount] = useState(0)
  const [wrongWords, setWrongWords] = useState<string[]>([])

  const isAuthenticatedRef = useRef(false)
  const isSavedRef = useRef(false)

  useEffect(() => {
    async function load() {
      const meRes = await apiClient.getMe()
      const loggedIn = Boolean(meRes.success && meRes.data)
      isAuthenticatedRef.current = loggedIn

      if (loggedIn) {
        const res = await apiClient.getAllVocabularies()
        if (res.success && res.data && res.data.length >= 4) {
          setPool(res.data)
          setLoading(false)
          return
        }
      }

      // Fallback to Oxford 3000 public words (for guests or users with <4 words)
      const pubRes = await apiClient.getPublicWords({ category: "oxford3000", limit: 300 })
      if (pubRes.success && pubRes.data) {
        setPool(pubRes.data)
      }
      setLoading(false)
    }
    load()
  }, [])

  const speak = useCallback((text: string, rate = 0.95) => {
    if (typeof window !== "undefined" && "speechSynthesis" in window) {
      window.speechSynthesis.cancel()
      const u = new SpeechSynthesisUtterance(text)
      u.lang = "en-US"
      u.rate = rate
      window.speechSynthesis.speak(u)
    }
  }, [])

  const buildOptions = useCallback((target: VocabWord, all: VocabWord[]) => {
    const distractors = Array.from(
      new Set(
        all
          .filter((w) => w.id !== target.id && w.meaning !== target.meaning)
          .map((w) => w.meaning)
      )
    )
      .sort(() => Math.random() - 0.5)
      .slice(0, 3)

    return [...distractors, target.meaning].sort(() => Math.random() - 0.5)
  }, [])

  const startRound = (type: QuizType) => {
    if (pool.length < 4) return
    const picked = [...pool].sort(() => Math.random() - 0.5).slice(0, Math.min(ROUND_SIZE, pool.length))
    setQuizType(type)
    setQuestions(picked)
    setIndex(0)
    setCorrectCount(0)
    setWrongCount(0)
    setWrongWords([])
    setTypedAnswer("")
    setFeedback(null)
    isSavedRef.current = false
    setOptions(buildOptions(picked[0], pool))
    setPhase("playing")
    setTimeout(() => speak(picked[0].word, 0.95), 250)
  }

  const finishRound = useCallback(
    async (finalCorrect: number, finalWrong: number, finalWrongWords: string[]) => {
      setPhase("finished")
      if (!isAuthenticatedRef.current || isSavedRef.current) return
      isSavedRef.current = true
      await apiClient.createGameSession({
        mode: "listening",
        level: 1,
        result: finalCorrect >= Math.ceil(ROUND_SIZE * 0.7) ? "won" : "finished",
        correct_count: finalCorrect,
        wrong_count: finalWrong,
        wrong_words: Array.from(new Set(finalWrongWords)),
      })
    },
    []
  )

  const advance = (nextCorrect: number, nextWrong: number, nextWrongWords: string[]) => {
    setTimeout(() => {
      const nextIdx = index + 1
      if (nextIdx >= questions.length) {
        finishRound(nextCorrect, nextWrong, nextWrongWords)
        return
      }
      setIndex(nextIdx)
      setTypedAnswer("")
      setFeedback(null)
      setOptions(buildOptions(questions[nextIdx], pool))
      speak(questions[nextIdx].word, 0.95)
    }, 950)
  }

  const current = questions[index]

  const handleChoice = (selectedMeaning: string) => {
    if (!current || feedback) return
    const isCorrect = selectedMeaning === current.meaning
    const nextCorrect = isCorrect ? correctCount + 1 : correctCount
    const nextWrong = isCorrect ? wrongCount : wrongCount + 1
    const nextWrongWords = isCorrect ? wrongWords : [...wrongWords, current.word]

    setCorrectCount(nextCorrect)
    setWrongCount(nextWrong)
    setWrongWords(nextWrongWords)
    setFeedback({
      correct: isCorrect,
      message: isCorrect ? `ถูกต้อง! ${current.word}` : `คำที่ถูกคือ "${current.word}" (${current.meaning})`,
    })
    advance(nextCorrect, nextWrong, nextWrongWords)
  }

  const handleDictationSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!current || feedback || !typedAnswer.trim()) return
    const isCorrect = typedAnswer.trim().toLowerCase() === current.word.trim().toLowerCase()
    const nextCorrect = isCorrect ? correctCount + 1 : correctCount
    const nextWrong = isCorrect ? wrongCount : wrongCount + 1
    const nextWrongWords = isCorrect ? wrongWords : [...wrongWords, current.word]

    setCorrectCount(nextCorrect)
    setWrongCount(nextWrong)
    setWrongWords(nextWrongWords)
    setFeedback({
      correct: isCorrect,
      message: isCorrect ? `เป๊ะมาก! ${current.word} (${current.meaning})` : `เฉลย: "${current.word}" (${current.meaning})`,
    })
    advance(nextCorrect, nextWrong, nextWrongWords)
  }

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
            <Headphones className="h-4 w-4 text-sky-500" />
            <span>Listening Challenge</span>
          </div>
          <ThemeToggle />
        </div>
      </header>

      <main className="mx-auto max-w-2xl px-4 pt-10">
        {loading ? (
          <div className="py-24 flex justify-center">
            <Loading text="กำลังเตรียมคำศัพท์สำหรับโหมดฟัง..." />
          </div>
        ) : phase === "setup" ? (
          <Card className="rounded-3xl p-8 sm:p-10 text-center space-y-6">
            <div className="mx-auto w-fit p-4 rounded-2xl bg-sky-500/15 text-sky-500">
              <Headphones className="h-12 w-12" />
            </div>
            <div className="space-y-2">
              <h1 className="text-3xl font-black">Listening Challenge</h1>
              <p className="text-muted-foreground">
                ฟังเสียงคำศัพท์ภาษาอังกฤษแล้วตอบให้ถูกต้อง ({ROUND_SIZE} ข้อต่อรอบ)
              </p>
            </div>
            <div className="grid sm:grid-cols-2 gap-4 pt-2">
              <Button
                size="lg"
                variant="outline"
                onClick={() => startRound("choice")}
                className="h-auto py-5 rounded-2xl flex flex-col gap-1 border-sky-500/40 hover:bg-sky-500/10"
              >
                <span className="text-base font-black text-sky-500">โหมดเลือกคำแปล</span>
                <span className="text-xs text-muted-foreground font-normal">ฟังเสียงแล้วเลือกความหมายจาก 4 ตัวเลือก</span>
              </Button>
              <Button
                size="lg"
                variant="outline"
                onClick={() => startRound("dictation")}
                className="h-auto py-5 rounded-2xl flex flex-col gap-1 border-violet-500/40 hover:bg-violet-500/10"
              >
                <span className="text-base font-black text-violet-500">โหมดเขียนตามคำบอก</span>
                <span className="text-xs text-muted-foreground font-normal">ฟังเสียงแล้วพิมพ์สะกดคำภาษาอังกฤษ</span>
              </Button>
            </div>
          </Card>
        ) : phase === "finished" ? (
          <Card className="rounded-3xl p-10 text-center space-y-5 border-sky-500/30 bg-gradient-to-b from-sky-500/10 to-transparent">
            <div className="mx-auto w-fit p-4 rounded-2xl bg-amber-500/15 text-amber-500">
              <Trophy className="h-12 w-12" />
            </div>
            <h2 className="text-3xl font-black">จบเกม Listening!</h2>
            <p className="text-lg">
              ถูก <strong className="text-emerald-500">{correctCount}</strong> / {questions.length} ข้อ
            </p>
            {wrongWords.length > 0 && (
              <div className="pt-2">
                <p className="text-xs text-muted-foreground mb-2">คำที่ตอบผิดในรอบนี้:</p>
                <div className="flex flex-wrap justify-center gap-1.5">
                  {Array.from(new Set(wrongWords)).map((w) => (
                    <Badge key={w} variant="outline" className="border-rose-500/40 text-rose-500">
                      {w}
                    </Badge>
                  ))}
                </div>
              </div>
            )}
            <div className="flex justify-center gap-3 pt-4">
              <Button variant="pill-outline" onClick={() => setPhase("setup")} className="gap-2">
                <RotateCcw className="h-4 w-4" /> เล่นอีกรอบ
              </Button>
              <Button variant="pill-chart-4" asChild>
                <Link href="/games">กลับหน้า Games</Link>
              </Button>
            </div>
          </Card>
        ) : current ? (
          <div className="space-y-6">
            <div className="flex items-center justify-between text-xs font-semibold text-muted-foreground">
              <span>ข้อที่ {index + 1} / {questions.length}</span>
              <span className="text-emerald-500">ถูก {correctCount} • ผิด {wrongCount}</span>
            </div>

            <Card className="rounded-3xl border-2 border-zinc-200 dark:border-zinc-800 shadow-lg">
              <CardContent className="p-8 text-center space-y-6">
                <div className="flex items-center justify-center gap-3">
                  <Button
                    type="button"
                    size="lg"
                    onClick={() => speak(current.word, 0.95)}
                    className="h-20 w-20 rounded-full bg-sky-500 hover:bg-sky-600 text-white shadow-lg shadow-sky-500/30"
                    title="ฟังเสียงปกติ"
                  >
                    <Volume2 className="h-9 w-9" />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    onClick={() => speak(current.word, 0.6)}
                    className="h-12 w-12 rounded-full"
                    title="ฟังเสียงช้า (0.6x)"
                  >
                    <Snail className="h-5 w-5 text-amber-500" />
                  </Button>
                </div>
                <p className="text-xs text-muted-foreground">กดปุ่มลำโพงเพื่อฟังซ้ำ หรือกดหอยทากเพื่อฟังช้าลง</p>

                {quizType === "choice" ? (
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2">
                    {options.map((opt) => (
                      <Button
                        key={opt}
                        type="button"
                        variant="outline"
                        disabled={Boolean(feedback)}
                        onClick={() => handleChoice(opt)}
                        className={`h-auto min-h-14 py-3 px-4 rounded-2xl text-sm font-semibold whitespace-normal ${
                          feedback && opt === current.meaning
                            ? "border-emerald-500 bg-emerald-500/15 text-emerald-600 dark:text-emerald-400"
                            : ""
                        }`}
                      >
                        {opt}
                      </Button>
                    ))}
                  </div>
                ) : (
                  <form onSubmit={handleDictationSubmit} className="space-y-3 max-w-sm mx-auto pt-2">
                    <Input
                      autoFocus
                      placeholder="พิมพ์คำศัพท์ภาษาอังกฤษที่ได้ยิน..."
                      value={typedAnswer}
                      onChange={(e) => setTypedAnswer(e.target.value)}
                      disabled={Boolean(feedback)}
                      className="h-12 text-center text-lg rounded-2xl"
                    />
                    <Button
                      type="submit"
                      disabled={Boolean(feedback) || !typedAnswer.trim()}
                      className="w-full h-11 rounded-2xl bg-sky-500 hover:bg-sky-600 text-white font-bold"
                    >
                      ส่งคำตอบ
                    </Button>
                  </form>
                )}

                {feedback && (
                  <div
                    className={`flex items-center justify-center gap-2 text-sm font-bold pt-2 ${
                      feedback.correct ? "text-emerald-500" : "text-rose-500"
                    }`}
                  >
                    {feedback.correct ? <CheckCircle2 className="h-5 w-5" /> : <XCircle className="h-5 w-5" />}
                    <span>{feedback.message}</span>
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

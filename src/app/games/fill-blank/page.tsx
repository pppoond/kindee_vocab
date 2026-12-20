"use client"

import { useEffect, useState, useCallback, useRef, useMemo } from "react"
import Link from "next/link"
import { apiClient } from "@/lib/api/client"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import { ThemeToggle } from "@/components/theme-toggle"
import { Loading } from "@/components/ui/loading"
import {
  ArrowLeft,
  ArrowRight,
  CheckCircle2,
  XCircle,
  Trophy,
  RotateCcw,
  Lightbulb,
  Volume2,
  Sparkles,
  BookOpen,
  FileText,
} from "lucide-react"

type VocabItem = {
  id: string
  word: string
  meaning: string
  type?: string | null
  example?: string | null
  cefr_level?: string | null
}

type QuestionItem = {
  vocab: VocabItem
  before: string
  matchedWord: string
  after: string
  fullSentence: string
  choices: VocabItem[]
}

type WordSource = "public" | "mine"

const ROUND_SIZE = 10
const CEFR_LEVELS = ["ALL", "A1", "A2", "B1", "B2", "C1"] as const

const CEFR_BADGE_STYLES: Record<string, string> = {
  A1: "border-emerald-500/40 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400",
  A2: "border-teal-500/40 bg-teal-500/10 text-teal-600 dark:text-teal-400",
  B1: "border-sky-500/40 bg-sky-500/10 text-sky-600 dark:text-sky-400",
  B2: "border-violet-500/40 bg-violet-500/10 text-violet-600 dark:text-violet-400",
  C1: "border-rose-500/40 bg-rose-500/10 text-rose-600 dark:text-rose-400",
}

function cleanSentence(raw: string): string {
  return raw
    .replace(/â€™/g, "'")
    .replace(/â€˜/g, "'")
    .replace(/â€œ/g, '"')
    .replace(/â€/g, '"')
    .replace(/â€”/g, "—")
    .replace(/â€“/g, "–")
    .trim()
}

function escapeRegExp(str: string): string {
  return str.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
}

function extractBlankMatch(item: VocabItem): {
  before: string
  matchedWord: string
  after: string
  fullSentence: string
} | null {
  if (!item.example || !item.word) return null
  const word = item.word.trim()
  if (word.length < 2) return null

  const sentence = cleanSentence(item.example)
  if (sentence.length < 15) return null

  // Require exact whole-word match so all 4 choices stay grammatically fair
  const regex = new RegExp(`\\b(${escapeRegExp(word)})\\b`, "i")
  const match = regex.exec(sentence)
  if (!match || match.index === undefined) return null

  const start = match.index
  const matchedWord = match[1]
  const end = start + matchedWord.length

  return {
    before: sentence.slice(0, start),
    matchedWord,
    after: sentence.slice(end),
    fullSentence: sentence,
  }
}

function buildChoices(target: VocabItem, pool: VocabItem[]): VocabItem[] {
  const targetWordLower = target.word.trim().toLowerCase()
  const targetType = (target.type || "").trim().toLowerCase()

  const candidates = pool.filter(
    (w) => w.id !== target.id && w.word.trim().toLowerCase() !== targetWordLower
  )

  // Prefer distractors with the same part of speech (e.g., all nouns or all verbs)
  const samePos = targetType
    ? candidates.filter((w) => (w.type || "").trim().toLowerCase() === targetType)
    : []

  const seen = new Set<string>([targetWordLower])
  const distractors: VocabItem[] = []

  const addFrom = (list: VocabItem[]) => {
    const shuffled = [...list].sort(() => Math.random() - 0.5)
    for (const item of shuffled) {
      if (distractors.length >= 3) break
      const key = item.word.trim().toLowerCase()
      if (seen.has(key)) continue
      seen.add(key)
      distractors.push(item)
    }
  }

  addFrom(samePos)
  if (distractors.length < 3) addFrom(candidates)

  return [...distractors, target].sort(() => Math.random() - 0.5)
}

export default function FillBlankGamePage() {
  const [myPool, setMyPool] = useState<VocabItem[]>([])
  const [publicPool, setPublicPool] = useState<VocabItem[]>([])
  const [isLoggedIn, setIsLoggedIn] = useState(false)
  const [source, setSource] = useState<WordSource>("public")
  const [cefrFilter, setCefrFilter] = useState<(typeof CEFR_LEVELS)[number]>("ALL")
  const [loading, setLoading] = useState(true)

  const [phase, setPhase] = useState<"setup" | "playing" | "finished">("setup")
  const [questions, setQuestions] = useState<QuestionItem[]>([])
  const [index, setIndex] = useState(0)
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [showHint, setShowHint] = useState(false)
  const [correctCount, setCorrectCount] = useState(0)
  const [wrongCount, setWrongCount] = useState(0)
  const [missedItems, setMissedItems] = useState<QuestionItem[]>([])

  const isAuthenticatedRef = useRef(false)
  const isSavedRef = useRef(false)

  useEffect(() => {
    async function load() {
      const [meRes, pubRes] = await Promise.all([
        apiClient.getMe(),
        apiClient.getPublicWords({ category: "oxford3000", limit: 4000 }),
      ])

      const loggedIn = Boolean(meRes.success && meRes.data)
      setIsLoggedIn(loggedIn)
      isAuthenticatedRef.current = loggedIn

      if (pubRes.success && pubRes.data) {
        const playablePub = (pubRes.data as VocabItem[]).filter(
          (w) => extractBlankMatch(w) !== null
        )
        setPublicPool(playablePub)
      }

      if (loggedIn) {
        const myRes = await apiClient.getAllVocabularies()
        if (myRes.success && myRes.data) {
          const playableMine = (myRes.data as VocabItem[]).filter(
            (w) => extractBlankMatch(w) !== null
          )
          setMyPool(playableMine)
          if (playableMine.length >= 4) {
            setSource("mine")
          }
        }
      }

      setLoading(false)
    }
    load()
  }, [])

  const activePool = useMemo(() => {
    const base = source === "mine" ? myPool : publicPool
    if (cefrFilter === "ALL") return base
    return base.filter((w) => (w.cefr_level || "").toUpperCase() === cefrFilter)
  }, [source, myPool, publicPool, cefrFilter])

  const speak = useCallback((text: string) => {
    if (typeof window !== "undefined" && "speechSynthesis" in window) {
      window.speechSynthesis.cancel()
      const u = new SpeechSynthesisUtterance(text)
      u.lang = "en-US"
      u.rate = 0.95
      window.speechSynthesis.speak(u)
    }
  }, [])

  const startRound = () => {
    if (activePool.length < 4) return
    const distractorSource = source === "mine" && myPool.length >= 4 ? myPool : publicPool

    const picked = [...activePool]
      .sort(() => Math.random() - 0.5)
      .slice(0, Math.min(ROUND_SIZE, activePool.length))

    const built: QuestionItem[] = []
    for (const vocab of picked) {
      const match = extractBlankMatch(vocab)
      if (!match) continue
      built.push({
        vocab,
        before: match.before,
        matchedWord: match.matchedWord,
        after: match.after,
        fullSentence: match.fullSentence,
        choices: buildChoices(vocab, distractorSource),
      })
    }

    if (built.length === 0) return

    setQuestions(built)
    setIndex(0)
    setSelectedId(null)
    setShowHint(false)
    setCorrectCount(0)
    setWrongCount(0)
    setMissedItems([])
    isSavedRef.current = false
    setPhase("playing")
  }

  const finishRound = useCallback(
    async (finalCorrect: number, finalWrong: number, finalMissed: QuestionItem[]) => {
      setPhase("finished")
      if (!isAuthenticatedRef.current || isSavedRef.current) return
      isSavedRef.current = true

      const result = finalCorrect >= Math.ceil((finalCorrect + finalWrong) * 0.6) ? "won" : "lost"
      await apiClient.createGameSession({
        mode: "fill_blank",
        level: 1,
        result,
        correct_count: finalCorrect,
        wrong_count: finalWrong,
        wrong_words: finalMissed.map((m) => m.vocab.word),
      })
    },
    []
  )

  const currentQuestion = questions[index]

  const handleSelectChoice = useCallback(
    (choice: VocabItem) => {
      if (!currentQuestion || selectedId !== null) return
      setSelectedId(choice.id)

      const isCorrect = choice.id === currentQuestion.vocab.id
      if (isCorrect) {
        setCorrectCount((c) => c + 1)
      } else {
        setWrongCount((w) => w + 1)
        setMissedItems((prev) => [...prev, currentQuestion])
      }

      // Update SRS progress when playing from personal vocabulary
      if (source === "mine" && isAuthenticatedRef.current) {
        apiClient.reviewVocabulary(currentQuestion.vocab.id, isCorrect).catch(() => {})
      }

      speak(currentQuestion.fullSentence)
    },
    [currentQuestion, selectedId, source, speak]
  )

  const handleNext = useCallback(() => {
    if (!currentQuestion || selectedId === null) return
    if (index + 1 >= questions.length) {
      finishRound(correctCount, wrongCount, missedItems)
      return
    }
    setIndex((i) => i + 1)
    setSelectedId(null)
    setShowHint(false)
  }, [currentQuestion, selectedId, index, questions.length, finishRound, correctCount, wrongCount, missedItems])

  // Keyboard shortcuts (1-4 to pick choice, Enter to go next)
  useEffect(() => {
    if (phase !== "playing" || !currentQuestion) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (selectedId === null) {
        const num = Number(e.key)
        if (num >= 1 && num <= currentQuestion.choices.length) {
          handleSelectChoice(currentQuestion.choices[num - 1])
        }
      } else if (e.key === "Enter" || e.key === " ") {
        e.preventDefault()
        handleNext()
      }
    }
    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [phase, currentQuestion, selectedId, handleSelectChoice, handleNext])

  if (loading) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <Loading text="กำลังเตรียมประโยคตัวอย่าง..." />
      </div>
    )
  }

  const accuracy =
    correctCount + wrongCount > 0
      ? Math.round((correctCount / (correctCount + wrongCount)) * 100)
      : 0

  const earnedXP =
    correctCount * 10 +
    (correctCount >= Math.ceil(questions.length * 0.6) ? 30 : correctCount > 0 ? 10 : 0)

  return (
    <div className="min-h-screen bg-background text-foreground pb-16">
      {/* Top Bar */}
      <div className="p-4 flex items-center justify-between max-w-3xl mx-auto">
        <Button variant="pill-secondary" size="pill-sm" asChild>
          <Link href="/games">
            <ArrowLeft className="mr-2 h-4 w-4" />
            <span>Back to Games</span>
          </Link>
        </Button>
        <ThemeToggle />
      </div>

      <div className="max-w-2xl mx-auto px-4 pt-2">
        {/* SETUP PHASE */}
        {phase === "setup" && (
          <Card className="rounded-3xl border-amber-500/30 bg-card/80 backdrop-blur-xl shadow-lg">
            <CardContent className="p-6 sm:p-8 space-y-6">
              <div className="text-center space-y-2">
                <div className="inline-flex h-14 w-14 items-center justify-center rounded-2xl bg-amber-500/15 border border-amber-500/30 text-amber-500 mb-1">
                  <FileText className="h-7 w-7" />
                </div>
                <h1 className="text-2xl sm:text-3xl font-black tracking-tight">
                  Fill in the Blank
                </h1>
                <p className="text-sm text-muted-foreground max-w-md mx-auto">
                  เลือกคำศัพท์ที่เหมาะสมที่สุดไปเติมในช่องว่างของประโยคภาษาอังกฤษ ฝึกเข้าใจบริบทจริงแบบข้อสอบ TOEIC / IELTS!
                </p>
              </div>

              {/* Word Source Picker */}
              <div className="space-y-2">
                <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
                  แหล่งคำศัพท์
                </p>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <button
                    type="button"
                    onClick={() => {
                      setSource("public")
                      setCefrFilter("ALL")
                    }}
                    className={`rounded-2xl border p-4 text-left transition-all ${
                      source === "public"
                        ? "border-amber-500 bg-amber-500/10 ring-2 ring-amber-500/25"
                        : "border-border hover:border-amber-500/40"
                    }`}
                  >
                    <div className="flex items-center justify-between mb-1">
                      <span className="font-bold flex items-center gap-1.5">
                        <BookOpen className="h-4 w-4 text-amber-500" />
                        Oxford 3000
                      </span>
                      <Badge variant="outline" className="text-[10px]">
                        {publicPool.length.toLocaleString()} ประโยค
                      </Badge>
                    </div>
                    <p className="text-xs text-muted-foreground">
                      คลังประโยคตัวอย่างมาตรฐาน เลือกระดับ CEFR ได้ (เล่นฟรีทุกคน)
                    </p>
                  </button>

                  <button
                    type="button"
                    disabled={!isLoggedIn || myPool.length < 4}
                    onClick={() => {
                      setSource("mine")
                      setCefrFilter("ALL")
                    }}
                    className={`rounded-2xl border p-4 text-left transition-all ${
                      source === "mine"
                        ? "border-amber-500 bg-amber-500/10 ring-2 ring-amber-500/25"
                        : !isLoggedIn || myPool.length < 4
                        ? "border-border/50 opacity-50 cursor-not-allowed"
                        : "border-border hover:border-amber-500/40"
                    }`}
                  >
                    <div className="flex items-center justify-between mb-1">
                      <span className="font-bold flex items-center gap-1.5">
                        <Sparkles className="h-4 w-4 text-violet-500" />
                        คลังศัพท์ของฉัน
                      </span>
                      <Badge variant="outline" className="text-[10px]">
                        {myPool.length} ประโยค
                      </Badge>
                    </div>
                    <p className="text-xs text-muted-foreground">
                      {!isLoggedIn
                        ? "เข้าสู่ระบบเพื่อเล่นด้วยคำศัพท์ของคุณเอง"
                        : myPool.length < 4
                        ? "ต้องมีคำศัพท์ที่มีประโยคตัวอย่างอย่างน้อย 4 คำ"
                        : "ฝึกจากคำศัพท์ที่คุณบันทึกไว้ พร้อมอัปเดต SRS"}
                    </p>
                  </button>
                </div>
              </div>

              {/* CEFR Level Filter */}
              <div className="space-y-2">
                <div className="flex items-center justify-between">
                  <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
                    ระดับความยาก (CEFR)
                  </p>
                  <span className="text-xs text-muted-foreground">
                    พร้อมเล่น {activePool.length.toLocaleString()} ข้อ
                  </span>
                </div>
                <div className="flex flex-wrap gap-2">
                  {CEFR_LEVELS.map((lvl) => (
                    <button
                      key={lvl}
                      type="button"
                      onClick={() => setCefrFilter(lvl)}
                      className={`px-3.5 py-1.5 rounded-full text-xs font-bold border transition-all ${
                        cefrFilter === lvl
                          ? "bg-amber-500 text-white border-amber-500 shadow-sm"
                          : "border-border bg-muted/40 hover:border-amber-500/40"
                      }`}
                    >
                      {lvl === "ALL" ? "ทุกระดับ" : lvl}
                    </button>
                  ))}
                </div>
              </div>

              <Button
                type="button"
                size="lg"
                disabled={activePool.length < 4}
                onClick={startRound}
                className="w-full rounded-full bg-amber-500 hover:bg-amber-600 text-white font-black text-base h-12 shadow-md"
              >
                เริ่มเติมคำในประโยค ({Math.min(ROUND_SIZE, activePool.length)} ข้อ)
              </Button>
            </CardContent>
          </Card>
        )}

        {/* PLAYING PHASE */}
        {phase === "playing" && currentQuestion && (
          <div className="space-y-5">
            {/* Progress & Score Header */}
            <div className="space-y-2">
              <div className="flex items-center justify-between text-xs font-bold text-muted-foreground">
                <span>
                  ข้อที่ {index + 1} / {questions.length}
                </span>
                <div className="flex items-center gap-3">
                  <span className="text-emerald-500">✓ {correctCount}</span>
                  <span className="text-rose-500">✕ {wrongCount}</span>
                </div>
              </div>
              <div className="h-2 w-full rounded-full bg-muted overflow-hidden">
                <div
                  className="h-full bg-gradient-to-r from-amber-400 to-orange-500 transition-all duration-300"
                  style={{ width: `${((index + (selectedId ? 1 : 0)) / questions.length) * 100}%` }}
                />
              </div>
            </div>

            {/* Sentence Card */}
            <Card className="rounded-3xl border-amber-500/25 bg-card/90 shadow-lg">
              <CardContent className="p-6 sm:p-8 space-y-5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    {currentQuestion.vocab.type && (
                      <Badge variant="secondary" className="text-xs font-semibold">
                        {currentQuestion.vocab.type}
                      </Badge>
                    )}
                    {currentQuestion.vocab.cefr_level && (
                      <Badge
                        variant="outline"
                        className={`text-xs font-bold ${
                          CEFR_BADGE_STYLES[currentQuestion.vocab.cefr_level.toUpperCase()] || ""
                        }`}
                      >
                        {currentQuestion.vocab.cefr_level.toUpperCase()}
                      </Badge>
                    )}
                  </div>

                  <div className="flex items-center gap-2">
                    {selectedId === null && !showHint && (
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => setShowHint(true)}
                        className="rounded-full text-xs text-amber-600 dark:text-amber-400 gap-1"
                      >
                        <Lightbulb className="h-3.5 w-3.5" />
                        ใบ้คำแปล
                      </Button>
                    )}
                    {selectedId !== null && (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => speak(currentQuestion.fullSentence)}
                        className="rounded-full text-xs gap-1.5"
                      >
                        <Volume2 className="h-3.5 w-3.5" />
                        ฟังประโยค
                      </Button>
                    )}
                  </div>
                </div>

                {/* Sentence with inline blank */}
                <p className="text-xl sm:text-2xl font-semibold leading-relaxed tracking-normal">
                  {currentQuestion.before}
                  <span
                    className={`inline-block mx-1 px-3 py-0.5 rounded-xl font-black border-b-2 transition-all ${
                      selectedId === null
                        ? "bg-amber-500/15 border-amber-500 text-amber-600 dark:text-amber-400 min-w-[96px] text-center"
                        : selectedId === currentQuestion.vocab.id
                        ? "bg-emerald-500/20 border-emerald-500 text-emerald-600 dark:text-emerald-400"
                        : "bg-rose-500/20 border-rose-500 text-rose-600 dark:text-rose-400"
                    }`}
                  >
                    {selectedId === null ? "________" : currentQuestion.matchedWord}
                  </span>
                  {currentQuestion.after}
                </p>

                {/* Hint Box */}
                {showHint && selectedId === null && (
                  <div className="rounded-2xl border border-amber-500/30 bg-amber-500/10 px-4 py-2.5 text-sm text-amber-800 dark:text-amber-200 flex items-center gap-2">
                    <Lightbulb className="h-4 w-4 shrink-0 text-amber-500" />
                    <span>
                      คำใบ้ความหมาย: <strong>{currentQuestion.vocab.meaning}</strong>
                    </span>
                  </div>
                )}

                {/* Answer Reveal Feedback */}
                {selectedId !== null && (
                  <div
                    className={`rounded-2xl border p-4 space-y-1 ${
                      selectedId === currentQuestion.vocab.id
                        ? "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300"
                        : "border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300"
                    }`}
                  >
                    <div className="flex items-center gap-2 font-bold text-sm">
                      {selectedId === currentQuestion.vocab.id ? (
                        <>
                          <CheckCircle2 className="h-4 w-4 shrink-0" />
                          <span>ถูกต้อง!</span>
                        </>
                      ) : (
                        <>
                          <XCircle className="h-4 w-4 shrink-0" />
                          <span>
                            คำตอบที่ถูกคือ &ldquo;{currentQuestion.vocab.word}&rdquo;
                          </span>
                        </>
                      )}
                    </div>
                    <p className="text-sm opacity-90">
                      <strong>{currentQuestion.vocab.word}</strong> — {currentQuestion.vocab.meaning}
                    </p>
                  </div>
                )}
              </CardContent>
            </Card>

            {/* 4 Choice Buttons */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              {currentQuestion.choices.map((choice, i) => {
                const isAnswered = selectedId !== null
                const isSelected = selectedId === choice.id
                const isCorrectChoice = choice.id === currentQuestion.vocab.id

                let styleClass =
                  "border-border bg-card hover:border-amber-500/60 hover:bg-amber-500/5"
                if (isAnswered) {
                  if (isCorrectChoice) {
                    styleClass =
                      "border-emerald-500 bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 ring-2 ring-emerald-500/30"
                  } else if (isSelected) {
                    styleClass =
                      "border-rose-500 bg-rose-500/15 text-rose-700 dark:text-rose-300"
                  } else {
                    styleClass = "border-border/50 opacity-50"
                  }
                }

                return (
                  <button
                    key={choice.id}
                    type="button"
                    disabled={isAnswered}
                    onClick={() => handleSelectChoice(choice)}
                    className={`group flex items-center justify-between gap-3 rounded-2xl border p-4 text-left transition-all ${styleClass}`}
                  >
                    <div className="flex items-center gap-3 min-w-0">
                      <span className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full border text-xs font-bold opacity-70">
                        {i + 1}
                      </span>
                      <div className="min-w-0">
                        <p className="font-bold text-base truncate">{choice.word}</p>
                        {isAnswered && (
                          <p className="text-xs text-muted-foreground truncate">
                            {choice.meaning}
                          </p>
                        )}
                      </div>
                    </div>
                    {isAnswered && isCorrectChoice && (
                      <CheckCircle2 className="h-5 w-5 shrink-0 text-emerald-500" />
                    )}
                    {isAnswered && isSelected && !isCorrectChoice && (
                      <XCircle className="h-5 w-5 shrink-0 text-rose-500" />
                    )}
                  </button>
                )
              })}
            </div>

            {/* Next Button */}
            {selectedId !== null && (
              <Button
                type="button"
                size="lg"
                onClick={handleNext}
                className="w-full rounded-full bg-amber-500 hover:bg-amber-600 text-white font-black h-12 gap-2"
              >
                <span>{index + 1 >= questions.length ? "ดูสรุปผลคะแนน" : "ข้อถัดไป"}</span>
                <ArrowRight className="h-4 w-4" />
              </Button>
            )}
          </div>
        )}

        {/* FINISHED PHASE */}
        {phase === "finished" && (
          <Card className="rounded-3xl border-amber-500/30 bg-card/90 shadow-lg">
            <CardContent className="p-6 sm:p-8 space-y-6">
              <div className="text-center space-y-2">
                <div className="inline-flex h-16 w-16 items-center justify-center rounded-full bg-amber-500/15 text-amber-500 mx-auto">
                  <Trophy className="h-8 w-8" />
                </div>
                <h2 className="text-2xl sm:text-3xl font-black">จบรอบแล้ว!</h2>
                <p className="text-sm text-muted-foreground">
                  คุณเติมคำศัพท์ในประโยคได้ถูกต้อง {correctCount} จาก {questions.length} ข้อ
                </p>
              </div>

              <div className="grid grid-cols-3 gap-3 text-center">
                <div className="rounded-2xl border bg-muted/30 p-3">
                  <p className="text-xs text-muted-foreground">ถูกต้อง</p>
                  <p className="text-2xl font-black text-emerald-500">{correctCount}</p>
                </div>
                <div className="rounded-2xl border bg-muted/30 p-3">
                  <p className="text-xs text-muted-foreground">ความแม่นยำ</p>
                  <p className="text-2xl font-black text-amber-500">{accuracy}%</p>
                </div>
                <div className="rounded-2xl border bg-muted/30 p-3">
                  <p className="text-xs text-muted-foreground">ได้รับ XP</p>
                  <p className="text-2xl font-black text-violet-500">
                    {isLoggedIn ? `+${earnedXP}` : "—"}
                  </p>
                </div>
              </div>

              {missedItems.length > 0 && (
                <div className="space-y-2.5">
                  <p className="text-xs font-bold uppercase tracking-wider text-muted-foreground">
                    คำที่ควรทบทวน ({missedItems.length} คำ)
                  </p>
                  <div className="space-y-2 max-h-64 overflow-y-auto pr-1">
                    {missedItems.map((m, idx) => (
                      <div
                        key={`${m.vocab.id}-${idx}`}
                        className="rounded-2xl border border-rose-500/20 bg-rose-500/5 p-3.5 space-y-1"
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="font-bold text-sm">
                            {m.vocab.word}{" "}
                            <span className="font-normal text-muted-foreground">
                              — {m.vocab.meaning}
                            </span>
                          </span>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon"
                            className="h-7 w-7 shrink-0"
                            onClick={() => speak(m.fullSentence)}
                          >
                            <Volume2 className="h-3.5 w-3.5" />
                          </Button>
                        </div>
                        <p className="text-xs text-muted-foreground leading-relaxed">
                          {m.before}
                          <strong className="text-foreground underline decoration-amber-500">
                            {m.matchedWord}
                          </strong>
                          {m.after}
                        </p>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              <div className="flex flex-col sm:flex-row gap-3">
                <Button
                  type="button"
                  size="lg"
                  onClick={startRound}
                  className="flex-1 rounded-full bg-amber-500 hover:bg-amber-600 text-white font-bold gap-2"
                >
                  <RotateCcw className="h-4 w-4" />
                  เล่นอีกรอบ
                </Button>
                <Button
                  type="button"
                  size="lg"
                  variant="outline"
                  onClick={() => setPhase("setup")}
                  className="flex-1 rounded-full font-bold"
                >
                  เปลี่ยนระดับ / คลังศัพท์
                </Button>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}

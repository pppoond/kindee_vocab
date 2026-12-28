"use client"

import { useEffect, useMemo, useRef, useState, Fragment } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import {
  apiClient,
  type StoryItem,
  type StoryVocabHighlight,
  type WordLookupResult,
} from "@/lib/api/client"
import { NavigationMenu } from "@/components/navigation-menu"
import { useAlert } from "@/components/alert-provider"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent } from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  ArrowLeft,
  ArrowRight,
  Bookmark,
  BookOpen,
  Check,
  Clock,
  Eye,
  EyeOff,
  Highlighter,
  Languages,
  Loader2,
  PackagePlus,
  Plus,
  Square,
  Volume2,
} from "lucide-react"
import { getCategoryLabel, getLevelStyle } from "../StoriesListClient"

function escapeRegExp(str: string) {
  return str.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")
}

function splitParagraphs(text: string): string[] {
  return text
    .split(/\n\s*\n/)
    .map((p) => p.trim())
    .filter(Boolean)
}

export function StoryReaderClient({
  story,
  relatedStories,
}: {
  story: StoryItem
  relatedStories: StoryItem[]
}) {
  const router = useRouter()
  const { showAlert } = useAlert()

  const [showAllThai, setShowAllThai] = useState(true)
  const [revealedParagraphs, setRevealedParagraphs] = useState<
    Record<number, boolean>
  >({})
  const [showHighlights, setShowHighlights] = useState(true)

  // TTS state
  const [isSpeakingAll, setIsSpeakingAll] = useState(false)
  const [speakingParagraphIdx, setSpeakingParagraphIdx] = useState<
    number | null
  >(null)
  const [speechRate, setSpeechRate] = useState<number>(0.9)

  // Vocab modal & saved state
  const [selectedVocab, setSelectedVocab] = useState<
    (StoryVocabHighlight & { cefr_level?: string; queried?: string; source?: string }) | null
  >(null)
  const [lookingUpWord, setLookingUpWord] = useState<string | null>(null)
  const lookupCacheRef = useRef<Record<string, WordLookupResult>>({})
  const [isLoggedIn, setIsLoggedIn] = useState<boolean | null>(null)
  const [addedWords, setAddedWords] = useState<Record<string, boolean>>({})
  const [addingWord, setAddingWord] = useState<string | null>(null)
  const [addingAll, setAddingAll] = useState(false)

  const highlights = useMemo<StoryVocabHighlight[]>(
    () => (Array.isArray(story.vocab_highlights) ? story.vocab_highlights : []),
    [story.vocab_highlights]
  )

  const enParagraphs = useMemo(
    () => splitParagraphs(story.content),
    [story.content]
  )
  const thParagraphs = useMemo(
    () => splitParagraphs(story.content_th),
    [story.content_th]
  )

  useEffect(() => {
    apiClient.getMe().then((res) => {
      setIsLoggedIn(Boolean(res.success && res.data))
    })
    return () => {
      if (typeof window !== "undefined" && "speechSynthesis" in window) {
        window.speechSynthesis.cancel()
      }
    }
  }, [])

  // Build regex matching any highlighted word (and simple suffixes s/es/ed/ing)
  const highlightMatcher = useMemo(() => {
    if (!highlights.length) return null
    const sorted = [...highlights].sort((a, b) => b.word.length - a.word.length)
    const pattern = sorted
      .map((h) => {
        const escaped = escapeRegExp(h.word.trim())
        // Allow simple inflections for single words
        if (!h.word.includes(" ")) {
          return `\\b${escaped}(?:s|es|ed|d|ing)?\\b`
        }
        return `\\b${escaped}\\b`
      })
      .join("|")
    return new RegExp(`(${pattern})`, "gi")
  }, [highlights])

  const findHighlightForToken = (token: string): StoryVocabHighlight | null => {
    const lower = token.toLowerCase()
    for (const h of highlights) {
      const target = h.word.trim().toLowerCase()
      if (
        lower === target ||
        lower === `${target}s` ||
        lower === `${target}es` ||
        lower === `${target}ed` ||
        lower === `${target}d` ||
        lower === `${target}ing`
      ) {
        return h
      }
    }
    return null
  }

  const speakText = (
    text: string,
    options?: { isAll?: boolean; paragraphIdx?: number }
  ) => {
    if (typeof window === "undefined" || !("speechSynthesis" in window)) {
      showAlert("เบราว์เซอร์นี้ไม่รองรับการอ่านออกเสียง", {
        type: "info",
        title: "ไม่รองรับเสียงอ่าน",
      })
      return
    }

    window.speechSynthesis.cancel()
    const utterance = new SpeechSynthesisUtterance(text)
    utterance.lang = "en-US"
    utterance.rate = speechRate

    utterance.onend = () => {
      setIsSpeakingAll(false)
      setSpeakingParagraphIdx(null)
    }
    utterance.onerror = () => {
      setIsSpeakingAll(false)
      setSpeakingParagraphIdx(null)
    }

    if (options?.isAll) {
      setIsSpeakingAll(true)
      setSpeakingParagraphIdx(null)
    } else if (typeof options?.paragraphIdx === "number") {
      setIsSpeakingAll(false)
      setSpeakingParagraphIdx(options.paragraphIdx)
    } else {
      setIsSpeakingAll(false)
      setSpeakingParagraphIdx(null)
    }

    window.speechSynthesis.speak(utterance)
  }

  const stopSpeaking = () => {
    if (typeof window !== "undefined" && "speechSynthesis" in window) {
      window.speechSynthesis.cancel()
    }
    setIsSpeakingAll(false)
    setSpeakingParagraphIdx(null)
  }

  const handleTogglePlayAll = () => {
    if (isSpeakingAll) {
      stopSpeaking()
    } else {
      speakText(enParagraphs.join(". "), { isAll: true })
    }
  }

  const handleAddSingleVocab = async (vocab: StoryVocabHighlight) => {
    if (isLoggedIn === false) {
      showAlert("กรุณาเข้าสู่ระบบก่อนเพื่อบันทึกคำศัพท์เข้าคลังส่วนตัว", {
        type: "info",
        title: "ต้องเข้าสู่ระบบ",
      })
      router.push("/login")
      return
    }

    setAddingWord(vocab.word)
    try {
      const res = await apiClient.createVocabulary({
        word: vocab.word,
        type: vocab.type || "noun",
        meaning: vocab.meaning,
        example: vocab.example || "",
        cefr_level: story.level,
      })

      if (!res.success) {
        if (res.error?.toLowerCase().includes("duplicate") || res.error?.toLowerCase().includes("already")) {
          setAddedWords((prev) => ({ ...prev, [vocab.word.toLowerCase()]: true }))
          showAlert(`คำว่า "${vocab.word}" มีอยู่ในคลังศัพท์ของคุณแล้ว`, {
            type: "info",
            title: "มีคำศัพท์นี้อยู่แล้ว",
          })
          return
        }
        throw new Error(res.error || "ไม่สามารถเพิ่มคำศัพท์ได้")
      }

      setAddedWords((prev) => ({ ...prev, [vocab.word.toLowerCase()]: true }))
    } catch (err: any) {
      showAlert(err?.message || "เกิดข้อผิดพลาดในการเพิ่มคำศัพท์", {
        type: "error",
        title: "เพิ่มคำศัพท์ไม่สำเร็จ",
      })
    } finally {
      setAddingWord(null)
    }
  }

  const handleAddAllVocab = async () => {
    if (highlights.length === 0) return
    if (isLoggedIn === false) {
      showAlert("กรุณาเข้าสู่ระบบก่อนเพื่อบันทึกคำศัพท์เข้าคลังส่วนตัว", {
        type: "info",
        title: "ต้องเข้าสู่ระบบ",
      })
      router.push("/login")
      return
    }

    setAddingAll(true)
    try {
      const res = await apiClient.bulkCreateVocabularies(
        highlights.map((v) => ({
          word: v.word,
          type: v.type || "noun",
          meaning: v.meaning,
          example: v.example || "",
          cefr_level: story.level,
        }))
      )

      if (!res.success || !res.data) {
        throw new Error(res.error || "ไม่สามารถเพิ่มคำศัพท์ได้")
      }

      const nextAdded: Record<string, boolean> = {}
      highlights.forEach((v) => {
        nextAdded[v.word.toLowerCase()] = true
      })
      setAddedWords((prev) => ({ ...prev, ...nextAdded }))

      showAlert(
        `เพิ่มคำศัพท์ใหม่ ${res.data.added} คำ${
          res.data.skipped > 0 ? ` (ข้ามคำที่มีอยู่แล้ว ${res.data.skipped} คำ)` : ""
        }`,
        { type: "success", title: "บันทึกเข้าคลังศัพท์แล้ว" }
      )
    } catch (err: any) {
      showAlert(err?.message || "เกิดข้อผิดพลาดในการเพิ่มคำศัพท์", {
        type: "error",
        title: "เพิ่มคำศัพท์ไม่สำเร็จ",
      })
    } finally {
      setAddingAll(false)
    }
  }

  const handleLookupAnyWord = async (rawWord: string, paragraphContext: string) => {
    const cleaned = rawWord.replace(/^[^A-Za-z]+|[^A-Za-z]+$/g, "")
    if (cleaned.length < 2) return

    // If it matches a story highlight, open immediately
    const hl = findHighlightForToken(cleaned)
    if (hl) {
      setLookingUpWord(null)
      setSelectedVocab(hl)
      return
    }

    const cacheKey = cleaned.toLowerCase()
    const cached = lookupCacheRef.current[cacheKey]
    if (cached) {
      setLookingUpWord(null)
      setSelectedVocab({
        word: cached.word || cleaned,
        type: cached.type || "",
        meaning: cached.meaning || "ไม่พบคำแปลในคลัง (กดฟังเสียงได้)",
        example: cached.example || paragraphContext,
        cefr_level: cached.cefr_level,
        queried: cached.queried,
        source: cached.source,
      })
      return
    }

    setLookingUpWord(cleaned)
    setSelectedVocab({
      word: cleaned,
      type: "",
      meaning: "",
      example: "",
    })

    try {
      const res = await apiClient.lookupWord(cleaned)
      if (res.success && res.data) {
        lookupCacheRef.current[cacheKey] = res.data
        setSelectedVocab({
          word: res.data.word || cleaned,
          type: res.data.type || "",
          meaning: res.data.meaning || "ไม่พบคำแปลในคลัง (กดฟังเสียงได้)",
          example: res.data.example || paragraphContext,
          cefr_level: res.data.cefr_level,
          queried: res.data.queried,
          source: res.data.source,
        })
      } else {
        setSelectedVocab({
          word: cleaned,
          type: "",
          meaning: "ไม่สามารถค้นหาคำแปลได้ในขณะนี้",
          example: paragraphContext,
          source: "not_found",
        })
      }
    } finally {
      setLookingUpWord(null)
    }
  }

  const renderClickablePlainText = (text: string, paragraphContext: string, keyPrefix: string) => {
    const wordTokens = text.split(/([A-Za-z]+(?:['’-][A-Za-z]+)*)/g)
    return wordTokens.map((tok, i) => {
      if (!tok) return null
      if (/^[A-Za-z]+(?:['’-][A-Za-z]+)*$/.test(tok) && tok.length >= 2) {
        const isAdded = Boolean(addedWords[tok.toLowerCase()])
        return (
          <span
            key={`${keyPrefix}-w-${i}`}
            role="button"
            tabIndex={0}
            onClick={() => handleLookupAnyWord(tok, paragraphContext)}
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === " ") {
                e.preventDefault()
                handleLookupAnyWord(tok, paragraphContext)
              }
            }}
            className={`cursor-pointer rounded px-0.5 transition-colors hover:bg-amber-500/15 hover:text-amber-700 dark:hover:text-amber-300 ${
              isAdded ? "underline decoration-emerald-500/60 decoration-dotted underline-offset-4" : ""
            }`}
          >
            {tok}
          </span>
        )
      }
      return <Fragment key={`${keyPrefix}-t-${i}`}>{tok}</Fragment>
    })
  }

  const renderHighlightedParagraph = (paragraph: string) => {
    if (!showHighlights || !highlightMatcher) {
      return renderClickablePlainText(paragraph, paragraph, "plain")
    }

    const parts = paragraph.split(highlightMatcher)
    return parts.map((part, idx) => {
      if (!part) return null
      const match = findHighlightForToken(part)
      if (!match) {
        return (
          <Fragment key={idx}>
            {renderClickablePlainText(part, paragraph, `p-${idx}`)}
          </Fragment>
        )
      }
      const isAdded = Boolean(addedWords[match.word.toLowerCase()])
      return (
        <button
          key={idx}
          type="button"
          onClick={() => {
            setLookingUpWord(null)
            setSelectedVocab(match)
          }}
          title={`${match.word}: ${match.meaning}`}
          className={`inline font-semibold px-1.5 py-0.5 mx-0.5 rounded-md border transition-colors cursor-pointer ${
            isAdded
              ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30 hover:bg-emerald-500/25"
              : "bg-amber-500/15 text-amber-800 dark:text-amber-300 border-amber-500/30 hover:bg-amber-500/25"
          }`}
        >
          {part}
        </button>
      )
    })
  }

  return (
    <div className="min-h-screen bg-zinc-50/60 dark:bg-zinc-950 text-zinc-900 dark:text-zinc-100">
      {/* Top Navbar */}
      <header className="sticky top-0 z-30 border-b border-zinc-200/70 dark:border-zinc-800/70 bg-white/85 dark:bg-zinc-950/85 backdrop-blur-xl">
        <div className="mx-auto max-w-4xl px-4 sm:px-6 h-16 flex items-center justify-between gap-3">
          <Button
            variant="ghost"
            size="sm"
            className="gap-1.5 text-muted-foreground hover:text-foreground -ml-2"
            asChild
          >
            <Link href="/stories">
              <ArrowLeft className="h-4 w-4" />
              เรื่องสั้นทั้งหมด
            </Link>
          </Button>
          <NavigationMenu />
        </div>
      </header>

      <main className="mx-auto max-w-4xl px-4 sm:px-6 py-8 sm:py-10 space-y-8">
        {/* Story Header */}
        <section className="space-y-4">
          <div className="flex flex-wrap items-center gap-2">
            <Badge
              variant="outline"
              className={`font-bold ${getLevelStyle(story.level)}`}
            >
              CEFR {story.level}
            </Badge>
            <Badge variant="secondary">{getCategoryLabel(story.category)}</Badge>
            <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
              <Clock className="h-3.5 w-3.5" />
              อ่านประมาณ {story.reading_time_minutes} นาที
            </span>
            <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
              <Bookmark className="h-3.5 w-3.5 text-amber-500" />
              {highlights.length} คำศัพท์เด่น
            </span>
          </div>

          <div className="space-y-1.5">
            <h1 className="text-2xl sm:text-4xl font-extrabold tracking-tight leading-tight">
              {story.title}
            </h1>
            <p className="text-lg sm:text-xl font-semibold text-amber-600 dark:text-amber-400">
              {story.title_th}
            </p>
          </div>

          <p className="text-sm sm:text-base text-muted-foreground leading-relaxed">
            {story.summary_th}
          </p>
        </section>

        {/* Interactive Controls Toolbar */}
        <section className="sticky top-[68px] z-20 flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-zinc-200/80 dark:border-zinc-800 bg-white/95 dark:bg-zinc-900/95 backdrop-blur-md p-3 shadow-sm">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              size="sm"
              variant={showAllThai ? "default" : "outline"}
              onClick={() => {
                setShowAllThai((prev) => !prev)
                setRevealedParagraphs({})
              }}
              className={`gap-1.5 rounded-full ${
                showAllThai
                  ? "bg-amber-500 hover:bg-amber-600 text-white"
                  : ""
              }`}
            >
              {showAllThai ? (
                <Eye className="h-3.5 w-3.5" />
              ) : (
                <EyeOff className="h-3.5 w-3.5" />
              )}
              {showAllThai ? "แสดงคำแปลไทย" : "ซ่อนคำแปลไทย"}
            </Button>

            <Button
              type="button"
              size="sm"
              variant={showHighlights ? "secondary" : "outline"}
              onClick={() => setShowHighlights((prev) => !prev)}
              className="gap-1.5 rounded-full"
            >
              <Highlighter className="h-3.5 w-3.5 text-amber-500" />
              ไฮไลต์คำศัพท์
            </Button>
          </div>

          <div className="flex items-center gap-2">
            <div className="flex items-center rounded-full border border-zinc-200 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-950 p-0.5 text-xs">
              {[0.75, 0.9, 1.05].map((rate) => (
                <button
                  key={rate}
                  type="button"
                  onClick={() => setSpeechRate(rate)}
                  className={`px-2 py-1 rounded-full font-medium transition-colors ${
                    speechRate === rate
                      ? "bg-amber-500 text-white"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {rate === 0.75 ? "ช้า" : rate === 0.9 ? "ปกติ" : "เร็ว"}
                </button>
              ))}
            </div>

            <Button
              type="button"
              size="sm"
              variant={isSpeakingAll ? "destructive" : "outline"}
              onClick={handleTogglePlayAll}
              className="gap-1.5 rounded-full"
            >
              {isSpeakingAll ? (
                <>
                  <Square className="h-3.5 w-3.5 fill-current" />
                  หยุดฟัง
                </>
              ) : (
                <>
                  <Volume2 className="h-3.5 w-3.5 text-amber-500" />
                  ฟังทั้งเรื่อง
                </>
              )}
            </Button>
          </div>
        </section>

        {/* Bilingual Story Body */}
        <article className="space-y-5">
          {enParagraphs.map((enPara, idx) => {
            const thPara = thParagraphs[idx]
            const isThaiVisible = showAllThai || Boolean(revealedParagraphs[idx])
            const isSpeakingThis = speakingParagraphIdx === idx

            return (
              <Card
                key={idx}
                className="rounded-2xl border-zinc-200/80 dark:border-zinc-800 bg-white dark:bg-zinc-900/80 shadow-xs"
              >
                <CardContent className="p-5 sm:p-6 space-y-4">
                  <div className="flex items-start justify-between gap-3">
                    <p className="text-base sm:text-lg leading-8 text-zinc-900 dark:text-zinc-100 font-normal flex-1">
                      {renderHighlightedParagraph(enPara)}
                    </p>
                    <div className="flex flex-col gap-1.5 shrink-0 pt-1">
                      <Button
                        type="button"
                        size="icon"
                        variant={isSpeakingThis ? "default" : "ghost"}
                        onClick={() =>
                          isSpeakingThis
                            ? stopSpeaking()
                            : speakText(enPara, { paragraphIdx: idx })
                        }
                        title="ฟังเสียงย่อหน้านี้"
                        className={`h-8 w-8 rounded-full ${
                          isSpeakingThis
                            ? "bg-amber-500 hover:bg-amber-600 text-white"
                            : "text-muted-foreground hover:text-amber-600"
                        }`}
                      >
                        {isSpeakingThis ? (
                          <Square className="h-3.5 w-3.5 fill-current" />
                        ) : (
                          <Volume2 className="h-4 w-4" />
                        )}
                      </Button>

                      {thPara && !showAllThai && (
                        <Button
                          type="button"
                          size="icon"
                          variant={isThaiVisible ? "secondary" : "ghost"}
                          onClick={() =>
                            setRevealedParagraphs((prev) => ({
                              ...prev,
                              [idx]: !prev[idx],
                            }))
                          }
                          title="เปิด/ปิดคำแปลย่อหน้านี้"
                          className="h-8 w-8 rounded-full text-muted-foreground hover:text-amber-600"
                        >
                          <Languages className="h-4 w-4" />
                        </Button>
                      )}
                    </div>
                  </div>

                  {thPara && isThaiVisible && (
                    <div className="pt-3 border-t border-zinc-100 dark:border-zinc-800/80">
                      <p className="text-sm sm:text-base leading-7 text-zinc-600 dark:text-zinc-400">
                        {thPara}
                      </p>
                    </div>
                  )}
                </CardContent>
              </Card>
            )
          })}
        </article>

        {/* Key Vocabulary Section */}
        {highlights.length > 0 && (
          <section className="space-y-4 pt-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h2 className="text-xl font-bold flex items-center gap-2">
                  <Bookmark className="h-5 w-5 text-amber-500" />
                  คำศัพท์เด่นในเรื่องนี้ ({highlights.length} คำ)
                </h2>
                <p className="text-sm text-muted-foreground">
                  แตะฟังเสียงอ่าน หรือบันทึกเข้าคลังศัพท์ส่วนตัวเพื่อนำไปเล่นเกมทบทวน
                </p>
              </div>

              <Button
                type="button"
                onClick={handleAddAllVocab}
                disabled={addingAll}
                className="gap-2 rounded-full bg-amber-500 hover:bg-amber-600 text-white"
              >
                {addingAll ? (
                  <Loader2 className="h-4 w-4 animate-spin" />
                ) : (
                  <PackagePlus className="h-4 w-4" />
                )}
                เพิ่มทั้งหมดเข้าคลังศัพท์
              </Button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              {highlights.map((vocab) => {
                const isAdded = Boolean(addedWords[vocab.word.toLowerCase()])
                const isAdding = addingWord === vocab.word

                return (
                  <Card
                    key={vocab.word}
                    className="rounded-2xl border-zinc-200/80 dark:border-zinc-800 bg-white dark:bg-zinc-900/90"
                  >
                    <CardContent className="p-4 sm:p-5 space-y-2.5">
                      <div className="flex items-start justify-between gap-2">
                        <div className="flex items-center gap-2 flex-wrap">
                          <span className="text-lg font-bold text-zinc-900 dark:text-zinc-100">
                            {vocab.word}
                          </span>
                          {vocab.type && (
                            <Badge
                              variant="secondary"
                              className="text-[11px] font-medium"
                            >
                              {vocab.type}
                            </Badge>
                          )}
                        </div>

                        <div className="flex items-center gap-1 shrink-0">
                          <Button
                            type="button"
                            size="icon"
                            variant="ghost"
                            onClick={() => speakText(vocab.word)}
                            className="h-8 w-8 rounded-full text-muted-foreground hover:text-amber-600"
                            title="ฟังเสียงอ่าน"
                          >
                            <Volume2 className="h-4 w-4" />
                          </Button>
                          <Button
                            type="button"
                            size="sm"
                            variant={isAdded ? "secondary" : "outline"}
                            disabled={isAdded || isAdding}
                            onClick={() => handleAddSingleVocab(vocab)}
                            className={`h-8 rounded-full gap-1 text-xs ${
                              isAdded
                                ? "text-emerald-600 dark:text-emerald-400"
                                : "hover:border-amber-500 hover:text-amber-600"
                            }`}
                          >
                            {isAdding ? (
                              <Loader2 className="h-3.5 w-3.5 animate-spin" />
                            ) : isAdded ? (
                              <>
                                <Check className="h-3.5 w-3.5" />
                                เพิ่มแล้ว
                              </>
                            ) : (
                              <>
                                <Plus className="h-3.5 w-3.5" />
                                เพิ่มเข้าคลัง
                              </>
                            )}
                          </Button>
                        </div>
                      </div>

                      <p className="text-sm font-medium text-amber-700 dark:text-amber-400">
                        {vocab.meaning}
                      </p>

                      {vocab.example && (
                        <p className="text-xs text-muted-foreground italic leading-relaxed">
                          &ldquo;{vocab.example}&rdquo;
                        </p>
                      )}
                    </CardContent>
                  </Card>
                )
              })}
            </div>
          </section>
        )}

        {/* Related Stories */}
        {relatedStories.length > 0 && (
          <section className="space-y-4 pt-6 border-t border-zinc-200/80 dark:border-zinc-800">
            <div className="flex items-center justify-between">
              <h2 className="text-lg font-bold flex items-center gap-2">
                <BookOpen className="h-5 w-5 text-amber-500" />
                เรื่องสั้นอื่นที่น่าสนใจ
              </h2>
              <Link
                href="/stories"
                className="text-sm font-semibold text-amber-600 dark:text-amber-400 hover:underline inline-flex items-center gap-1"
              >
                ดูทั้งหมด
                <ArrowRight className="h-3.5 w-3.5" />
              </Link>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              {relatedStories.map((item) => (
                <Link
                  key={item.id}
                  href={`/stories/${encodeURIComponent(item.slug)}`}
                  className="group block"
                >
                  <Card className="h-full rounded-2xl border-zinc-200/80 dark:border-zinc-800 bg-white dark:bg-zinc-900/80 hover:border-amber-500/60 transition-colors">
                    <CardContent className="p-4 space-y-2">
                      <div className="flex items-center gap-1.5">
                        <Badge
                          variant="outline"
                          className={`text-[11px] font-bold ${getLevelStyle(item.level)}`}
                        >
                          {item.level}
                        </Badge>
                        <span className="text-xs text-muted-foreground">
                          {item.reading_time_minutes} นาที
                        </span>
                      </div>
                      <h3 className="font-bold text-sm group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors line-clamp-2">
                        {item.title}
                      </h3>
                      <p className="text-xs text-muted-foreground line-clamp-2">
                        {item.title_th}
                      </p>
                    </CardContent>
                  </Card>
                </Link>
              ))}
            </div>
          </section>
        )}
      </main>

      {/* Interactive Vocab Popover Dialog */}
      <Dialog
        open={Boolean(selectedVocab)}
        onOpenChange={(open) => {
          if (!open) {
            setSelectedVocab(null)
            setLookingUpWord(null)
          }
        }}
      >
        <DialogContent className="sm:max-w-md rounded-2xl">
          {selectedVocab && (
            <>
              <DialogHeader>
                <div className="flex flex-wrap items-center gap-2">
                  <DialogTitle className="text-2xl font-extrabold">
                    {selectedVocab.word}
                  </DialogTitle>
                  {selectedVocab.type && (
                    <Badge variant="secondary">{selectedVocab.type}</Badge>
                  )}
                  {selectedVocab.cefr_level && (
                    <Badge variant="outline" className="text-xs font-bold">
                      {selectedVocab.cefr_level}
                    </Badge>
                  )}
                </div>
                {selectedVocab.queried &&
                  selectedVocab.queried.toLowerCase() !== selectedVocab.word.toLowerCase() && (
                    <p className="text-xs text-muted-foreground">
                      รูปคำที่แตะ: &ldquo;{selectedVocab.queried}&rdquo;
                    </p>
                  )}
                <DialogDescription className="text-base font-semibold text-amber-600 dark:text-amber-400 pt-1">
                  {lookingUpWord ? (
                    <span className="inline-flex items-center gap-2 text-muted-foreground font-normal">
                      <Loader2 className="h-4 w-4 animate-spin text-amber-500" />
                      กำลังค้นหาคำแปล...
                    </span>
                  ) : (
                    selectedVocab.meaning
                  )}
                </DialogDescription>
              </DialogHeader>

              {!lookingUpWord && selectedVocab.example && (
                <div className="rounded-xl bg-zinc-50 dark:bg-zinc-900 border border-zinc-200/80 dark:border-zinc-800 p-3.5 text-sm text-zinc-700 dark:text-zinc-300 italic">
                  &ldquo;{selectedVocab.example}&rdquo;
                </div>
              )}

              <div className="flex items-center justify-end gap-2 pt-2">
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => speakText(selectedVocab.word)}
                  className="gap-1.5 rounded-full"
                >
                  <Volume2 className="h-4 w-4 text-amber-500" />
                  ฟังเสียงอ่าน
                </Button>

                {addedWords[selectedVocab.word.toLowerCase()] ? (
                  <Button
                    type="button"
                    variant="secondary"
                    disabled
                    className="gap-1.5 rounded-full text-emerald-600 dark:text-emerald-400"
                  >
                    <Check className="h-4 w-4" />
                    เพิ่มเข้าคลังแล้ว
                  </Button>
                ) : (
                  <Button
                    type="button"
                    disabled={
                      Boolean(lookingUpWord) ||
                      addingWord === selectedVocab.word ||
                      selectedVocab.source === "not_found"
                    }
                    onClick={() => handleAddSingleVocab(selectedVocab)}
                    className="gap-1.5 rounded-full bg-amber-500 hover:bg-amber-600 text-white"
                  >
                    {addingWord === selectedVocab.word ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <Plus className="h-4 w-4" />
                    )}
                    เพิ่มเข้าคลังศัพท์
                  </Button>
                )}
              </div>
            </>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}

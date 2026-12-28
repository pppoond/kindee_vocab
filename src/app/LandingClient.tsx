"use client"

import { useEffect, useState } from "react"
import Link from "next/link"
import { apiClient, type StoryItem } from "@/lib/api/client"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { ThemeToggle } from "@/components/theme-toggle"
import {
  Gamepad2,
  Heart,
  ChevronRight,
  Sparkles,
  Brain,
  Trophy,
  LayoutDashboard,
  Menu,
  X,
  Flame,
  Headphones,
  BookOpen,
  Swords,
  Volume2,
  CheckCircle2,
  PackagePlus,
  Smartphone,
  Clock,
} from "lucide-react"

const MINI_DEMO_QUESTIONS = [
  {
    word: "Accomplish",
    type: "verb",
    correct: "บรรลุผลสำเร็จ",
    options: ["บรรลุผลสำเร็จ", "ยกเลิกสัญญา", "เลื่อนกำหนดการ", "ขาดทุนสะสม"],
  },
  {
    word: "Lucrative",
    type: "adjective",
    correct: "มีกำไรงาม",
    options: ["ล้มละลาย", "มีกำไรงาม", "ไม่แน่นอน", "ล่าช้า"],
  },
  {
    word: "Streamline",
    type: "verb",
    correct: "ปรับปรุงให้คล่องตัว",
    options: ["หยุดชะงัก", "เพิ่มขั้นตอน", "ปรับปรุงให้คล่องตัว", "ลดคุณภาพ"],
  },
]

const CATEGORIES = [
  { slug: "oxford3000", label: "Oxford 3000", desc: "3,800+ ศัพท์พื้นฐานยอดฮิต", color: "border-amber-500/30 hover:border-amber-500 bg-amber-500/5" },
  { slug: "toeic", label: "TOEIC", desc: "380+ ศัพท์ออกสอบบ่อย", color: "border-blue-500/30 hover:border-blue-500 bg-blue-500/5" },
  { slug: "business", label: "Business", desc: "150+ ศัพท์ทำงาน & ธุรกิจ", color: "border-violet-500/30 hover:border-violet-500 bg-violet-500/5" },
  { slug: "irregular-verbs", label: "กริยา 3 ช่อง", desc: "460+ V1 / V2 / V3 ครบชุด", color: "border-emerald-500/30 hover:border-emerald-500 bg-emerald-500/5" },
  { slug: "travel", label: "Travel & Hotel", desc: "100+ ศัพท์ท่องเที่ยว & โรงแรม", color: "border-sky-500/30 hover:border-sky-500 bg-sky-500/5" },
  { slug: "food", label: "Food & Dining", desc: "99 ศัพท์อาหาร & สั่งเมนู", color: "border-rose-500/30 hover:border-rose-500 bg-rose-500/5" },
]

export function LandingClient() {
  const [user, setUser] = useState<any>(null)
  const [stories, setStories] = useState<StoryItem[]>([])
  const [isMenuOpen, setIsMenuOpen] = useState(false)

  // Interactive mini-battle demo state
  const [demoIdx, setDemoIdx] = useState(0)
  const [bossHp, setBossHp] = useState(100)
  const [demoFeedback, setDemoFeedback] = useState<"hit" | "miss" | null>(null)
  const [xpEarned, setXpEarned] = useState(0)

  useEffect(() => {
    apiClient.getMe().then((res) => {
      if (res.success && res.data) setUser(res.data)
    })
    apiClient.getPublishedStories().then((res) => {
      if (res.success && res.data) setStories(res.data.slice(0, 3))
    })
  }, [])

  const speakDemo = (word: string) => {
    if (typeof window !== "undefined" && "speechSynthesis" in window) {
      window.speechSynthesis.cancel()
      const u = new SpeechSynthesisUtterance(word)
      u.lang = "en-US"
      u.rate = 0.9
      window.speechSynthesis.speak(u)
    }
  }

  const currentDemo = MINI_DEMO_QUESTIONS[demoIdx]

  const handleDemoAnswer = (opt: string) => {
    if (demoFeedback) return
    if (opt === currentDemo.correct) {
      setDemoFeedback("hit")
      setXpEarned((x) => x + 10)
      setBossHp((hp) => (hp - 35 <= 0 ? 100 : hp - 35))
    } else {
      setDemoFeedback("miss")
    }
    setTimeout(() => {
      setDemoFeedback(null)
      setDemoIdx((i) => (i + 1) % MINI_DEMO_QUESTIONS.length)
    }, 850)
  }

  return (
    <div className="min-h-screen bg-white dark:bg-zinc-950 text-zinc-900 dark:text-zinc-100 overflow-x-hidden">
      {/* Navbar */}
      <nav className="fixed top-0 w-full z-50 border-b border-zinc-200/60 dark:border-zinc-800/60 bg-white/80 dark:bg-zinc-950/80 backdrop-blur-xl">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-4">
          <Link href="/" className="flex items-center gap-2.5 shrink-0">
            <div className="bg-amber-500/10 p-1.5 rounded-xl border border-amber-500/25">
              <img src="/assets/logos/logo.png" alt="Kindee Vocab" className="h-8 w-8 object-contain pixelated" />
            </div>
            <span className="text-xl font-black tracking-tight bg-gradient-to-r from-amber-500 to-orange-500 bg-clip-text text-transparent">
              Kindee Vocab
            </span>
          </Link>

          <div className="hidden lg:flex items-center gap-7 text-sm font-semibold text-zinc-600 dark:text-zinc-300">
            <Link href="#features" className="hover:text-amber-500 transition-colors">ฟีเจอร์</Link>
            <Link href="/learn/oxford3000" className="hover:text-amber-500 transition-colors">คลังศัพท์</Link>
            <Link href="/stories" className="hover:text-amber-500 transition-colors flex items-center gap-1">
              <BookOpen className="h-3.5 w-3.5 text-amber-500" /> เรื่องสั้น
            </Link>
            <Link href="/games" className="hover:text-amber-500 transition-colors">มินิเกม</Link>
            <Link href="/leaderboard" className="hover:text-amber-500 transition-colors flex items-center gap-1">
              <Trophy className="h-3.5 w-3.5 text-amber-500" /> Leaderboard
            </Link>
            <Link href="/donate" className="hover:text-rose-500 transition-colors flex items-center gap-1">
              <Heart className="h-3.5 w-3.5 fill-rose-500 text-rose-500" /> สนับสนุน
            </Link>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <ThemeToggle />
            <div className="hidden lg:flex items-center gap-2">
              {user ? (
                <Button variant="pill-chart-4" size="pill-sm" className="font-bold gap-1.5" asChild>
                  <Link href="/dashboard">
                    <LayoutDashboard className="h-4 w-4" /> Dashboard
                  </Link>
                </Button>
              ) : (
                <>
                  <Button variant="pill-outline" size="pill-sm" asChild>
                    <Link href="/login">เข้าสู่ระบบ</Link>
                  </Button>
                  <Button variant="pill-chart-4" size="pill-sm" className="font-bold" asChild>
                    <Link href="/register">เริ่มฟรี</Link>
                  </Button>
                </>
              )}
            </div>

            <Button
              variant="ghost"
              size="icon"
              className="lg:hidden rounded-xl"
              onClick={() => setIsMenuOpen(!isMenuOpen)}
              aria-label="Toggle Menu"
            >
              {isMenuOpen ? <X className="h-6 w-6" /> : <Menu className="h-6 w-6" />}
            </Button>
          </div>
        </div>

        {/* Mobile Menu */}
        {isMenuOpen && (
          <div className="lg:hidden border-b border-zinc-200 dark:border-zinc-800 bg-white dark:bg-zinc-950 px-6 py-5 space-y-3 animate-in slide-in-from-top duration-200">
            {[
              { href: "#features", label: "ฟีเจอร์ทั้งหมด" },
              { href: "/learn/oxford3000", label: "คลังศัพท์ 4,900+ คำ" },
              { href: "/stories", label: "เรื่องสั้นฝึกอ่าน (Stories)" },
              { href: "/games", label: "มินิเกมทั้งหมด" },
              { href: "/leaderboard", label: "Weekly Leaderboard" },
              { href: "/learn/irregular-verbs", label: "กริยา 3 ช่อง" },
              { href: "/donate", label: "สนับสนุนโปรเจกต์" },
            ].map((item) => (
              <Link
                key={item.href}
                href={item.href}
                onClick={() => setIsMenuOpen(false)}
                className="block py-2 text-base font-semibold border-b border-zinc-100 dark:border-zinc-900 hover:text-amber-500"
              >
                {item.label}
              </Link>
            ))}
            <div className="pt-3 flex flex-col gap-2">
              {user ? (
                <Button variant="pill-chart-4" className="w-full font-bold" asChild>
                  <Link href="/dashboard" onClick={() => setIsMenuOpen(false)}>
                    ไปที่ Dashboard
                  </Link>
                </Button>
              ) : (
                <div className="grid grid-cols-2 gap-2">
                  <Button variant="outline" className="rounded-full" asChild>
                    <Link href="/login" onClick={() => setIsMenuOpen(false)}>เข้าสู่ระบบ</Link>
                  </Button>
                  <Button variant="pill-chart-4" className="font-bold" asChild>
                    <Link href="/register" onClick={() => setIsMenuOpen(false)}>สมัครฟรี</Link>
                  </Button>
                </div>
              )}
            </div>
          </div>
        )}
      </nav>

      {/* Hero Section */}
      <section className="relative pt-28 pb-16 lg:pt-36 lg:pb-24">
        <div className="pointer-events-none absolute top-16 left-1/2 -translate-x-1/2 w-[680px] h-[340px] bg-gradient-to-r from-amber-500/20 via-orange-500/15 to-violet-500/20 blur-[120px] -z-10 rounded-full" />

        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="grid lg:grid-cols-12 gap-12 items-center">
            {/* Left Copy */}
            <div className="lg:col-span-6 text-center lg:text-left space-y-6">
              <div className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-amber-500/10 border border-amber-500/25 text-amber-600 dark:text-amber-400 text-xs sm:text-sm font-bold">
                <Sparkles className="h-4 w-4 shrink-0" />
                <span>Pixel RPG • SRS ทบทวนคำผิด • Listening Mode</span>
              </div>

              <h1 className="text-4xl sm:text-5xl lg:text-6xl font-black tracking-tight leading-[1.12]">
                ท่องศัพท์อังกฤษ <br />
                <span className="bg-gradient-to-r from-amber-400 via-orange-500 to-rose-500 bg-clip-text text-transparent">
                  แบบเกม RPG ที่สนุกจนหยุดไม่ได้
                </span>
              </h1>

              <p className="text-base sm:text-lg text-zinc-600 dark:text-zinc-400 leading-relaxed max-w-xl mx-auto lg:mx-0">
                เปลี่ยนการท่องศัพท์น่าเบื่อให้เป็นการผจญภัย เก็บ XP อัปเลเวล สะสม Daily Streak ปลดล็อกตัวละคร Pixel Art และทบทวนคำที่ชอบผิดด้วยระบบ SRS อัจฉริยะ
              </p>

              <div className="flex flex-wrap items-center justify-center lg:justify-start gap-3 pt-2">
                <Button
                  variant="pill-chart-4"
                  size="pill-lg"
                  className="px-7 h-13 text-base font-bold gap-2 shadow-lg shadow-amber-500/25 hover:scale-[1.03] transition-transform"
                  asChild
                >
                  <Link href={user ? "/dashboard" : "/games"}>
                    <Gamepad2 className="h-5 w-5" />
                    {user ? "ไปหน้า Dashboard" : "เริ่มเล่นฟรีเลย"}
                  </Link>
                </Button>
                <Button variant="pill-outline" size="pill-lg" className="px-6 h-13 text-base font-semibold gap-1.5" asChild>
                  <Link href="/stories">
                    <BookOpen className="h-4 w-4 text-emerald-500" /> อ่านเรื่องสั้น 2 ภาษา
                  </Link>
                </Button>
                <Button variant="pill-outline" size="pill-lg" className="px-6 h-13 text-base font-semibold gap-1.5" asChild>
                  <Link href="/learn/oxford3000">
                    คลังศัพท์ 5,000+ คำ
                  </Link>
                </Button>
              </div>

              {/* Compact Trust Stats */}
              <div className="grid grid-cols-3 gap-4 pt-4 max-w-md mx-auto lg:mx-0 border-t border-zinc-200/70 dark:border-zinc-800/70">
                <div>
                  <p className="text-2xl font-black text-amber-500">4,900+</p>
                  <p className="text-xs text-muted-foreground">คำศัพท์คัดสรร</p>
                </div>
                <div>
                  <p className="text-2xl font-black text-violet-500">9 โหมด</p>
                  <p className="text-xs text-muted-foreground">มินิเกม & SRS</p>
                </div>
                <div>
                  <p className="text-2xl font-black text-emerald-500">ฟรี 100%</p>
                  <p className="text-xs text-muted-foreground">เล่นได้ทุกอุปกรณ์</p>
                </div>
              </div>
            </div>

            {/* Right: Interactive Pixel RPG Battle Demo */}
            <div className="lg:col-span-6">
              <div className="relative rounded-3xl border-2 border-zinc-200 dark:border-zinc-800 bg-zinc-900 overflow-hidden shadow-2xl">
                {/* Pixel Forest Stage */}
                <div className="relative h-64 sm:h-72 overflow-hidden">
                  <img
                    src="/assets/backgrounds/forest.png"
                    alt="Pixel Forest Battle Arena"
                    className="absolute inset-0 w-full h-full object-cover pixelated opacity-80"
                  />
                  <div className="absolute inset-0 bg-gradient-to-t from-zinc-950 via-zinc-950/30 to-black/40" />

                  {/* Top HUD */}
                  <div className="relative z-10 p-4 flex items-center justify-between gap-3">
                    <Badge className="bg-black/60 text-amber-400 border border-amber-500/40 backdrop-blur-md gap-1 font-bold">
                      <Sparkles className="h-3.5 w-3.5" /> ลองเล่นตรงนี้เลย! (+{xpEarned} XP)
                    </Badge>
                    <div className="w-36 bg-black/60 rounded-xl p-2 border border-rose-500/30 backdrop-blur-md">
                      <div className="flex justify-between text-[10px] font-bold text-rose-300 mb-1">
                        <span>DEMON LORD</span>
                        <span>{bossHp}%</span>
                      </div>
                      <div className="h-2 rounded-full bg-zinc-800 overflow-hidden">
                        <div
                          className="h-full bg-gradient-to-r from-rose-500 to-orange-500 transition-all duration-300"
                          style={{ width: `${bossHp}%` }}
                        />
                      </div>
                    </div>
                  </div>

                  {/* Pixel Characters Facing Off */}
                  <div className="relative z-10 flex items-end justify-between px-6 sm:px-10 pt-2">
                    <img
                      src="/assets/pages/home/hero_red.png"
                      alt="Kindee Hero"
                      className={`h-32 sm:h-40 w-auto object-contain pixelated drop-shadow-[0_12px_24px_rgba(245,158,11,0.45)] transition-transform duration-300 ${
                        demoFeedback === "hit" ? "translate-x-5 scale-110" : "animate-float-slow"
                      }`}
                    />
                    <div className="mb-12 text-center">
                      {demoFeedback === "hit" ? (
                        <span className="inline-block rounded-full bg-emerald-500 px-3 py-1 text-xs font-black text-white shadow-lg animate-bounce">
                          CRITICAL HIT! +10 XP
                        </span>
                      ) : demoFeedback === "miss" ? (
                        <span className="inline-block rounded-full bg-rose-500 px-3 py-1 text-xs font-black text-white shadow-lg">
                          MISS! ลองใหม่
                        </span>
                      ) : (
                        <span className="inline-block rounded-full bg-amber-500/90 px-3 py-1 text-xs font-black text-white shadow">
                          VS
                        </span>
                      )}
                    </div>
                    <img
                      src="/assets/pages/home/demon_load_black.png"
                      alt="Demon Lord"
                      className={`h-32 sm:h-40 w-auto object-contain pixelated scale-x-[-1] drop-shadow-[0_12px_24px_rgba(168,85,247,0.45)] transition-transform duration-300 ${
                        demoFeedback === "hit" ? "translate-x-2 opacity-60" : "animate-float"
                      }`}
                    />
                  </div>
                </div>

                {/* Mini Interactive Question Panel */}
                <div className="p-5 bg-zinc-950 text-white space-y-3 border-t border-zinc-800">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center gap-2">
                      <span className="text-xl font-black text-amber-400">{currentDemo.word}</span>
                      <Badge variant="outline" className="text-[11px] border-zinc-700 text-zinc-300">
                        {currentDemo.type}
                      </Badge>
                    </div>
                    <button
                      type="button"
                      onClick={() => speakDemo(currentDemo.word)}
                      className="p-2 rounded-full bg-zinc-800 hover:bg-zinc-700 text-zinc-300 transition-colors"
                      title="ฟังเสียงอ่าน"
                    >
                      <Volume2 className="h-4 w-4" />
                    </button>
                  </div>

                  <div className="grid grid-cols-2 gap-2">
                    {currentDemo.options.map((opt) => {
                      const isCorrect = opt === currentDemo.correct
                      return (
                        <button
                          key={opt}
                          type="button"
                          onClick={() => handleDemoAnswer(opt)}
                          className={`rounded-xl border px-3 py-2.5 text-left text-xs sm:text-sm font-semibold transition-all ${
                            demoFeedback && isCorrect
                              ? "border-emerald-500 bg-emerald-500/20 text-emerald-300"
                              : "border-zinc-800 bg-zinc-900 hover:border-amber-500/60 hover:bg-zinc-800 text-zinc-200"
                          }`}
                        >
                          {opt}
                        </button>
                      )
                    })}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Public Word Bank Categories Strip */}
      <section className="py-12 border-y border-zinc-200/70 dark:border-zinc-800/70 bg-zinc-50/70 dark:bg-zinc-900/30">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between mb-6">
            <h2 className="text-lg sm:text-xl font-black tracking-tight">เลือกคลังศัพท์สาธารณะที่อยากเริ่ม</h2>
            <Link href="/learn/oxford3000" className="text-sm font-semibold text-amber-500 hover:underline flex items-center gap-0.5">
              ดูทั้งหมด <ChevronRight className="h-4 w-4" />
            </Link>
          </div>
          <div className="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3">
            {CATEGORIES.map((cat) => (
              <Link
                key={cat.slug}
                href={`/learn/${cat.slug}`}
                className={`group rounded-2xl border p-4 transition-all hover:-translate-y-0.5 hover:shadow-md ${cat.color}`}
              >
                <p className="font-black text-base group-hover:text-amber-500 transition-colors">{cat.label}</p>
                <p className="text-xs text-muted-foreground mt-1">{cat.desc}</p>
              </Link>
            ))}
          </div>
        </div>
      </section>

      {/* Features Bento Grid */}
      <section id="features" className="py-20">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="text-center max-w-2xl mx-auto mb-14 space-y-3">
            <Badge variant="outline" className="border-amber-500/30 text-amber-500 font-bold px-3 py-1">
              ALL-IN-ONE VOCAB RPG
            </Badge>
            <h2 className="text-3xl sm:text-4xl font-black tracking-tight">
              ครบเครื่องทุกเครื่องมือที่ช่วยให้จำศัพท์ได้จริง
            </h2>
            <p className="text-muted-foreground">
              ออกแบบมาเพื่อคนไทยโดยเฉพาะ เรียนสนุก จำแม่น และเห็นพัฒนาการของตัวเองทุกวัน
            </p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {[
              {
                icon: Flame,
                color: "text-orange-500 bg-orange-500/10",
                title: "Daily Streak & XP Leveling",
                desc: "เล่นทุกวันเพื่อรักษา Streak สะสม XP อัปเลเวล และปลดล็อก Pixel Avatar 6 แบบสุดเท่",
              },
              {
                icon: Brain,
                color: "text-rose-500 bg-rose-500/10",
                title: "SRS ทบทวนคำที่ผิดบ่อย",
                desc: "ระบบดึงคำที่คุณตอบผิดจากทุกโหมดมาจัดคิวทบทวนแบบเว้นระยะ (1 → 3 → 7 → 14 → 30 วัน)",
              },
              {
                icon: Headphones,
                color: "text-sky-500 bg-sky-500/10",
                title: "Listening & Dictation Mode",
                desc: "ฝึกฟังเสียงคำศัพท์พร้อมโหมดสโลว์ (0.6x) เลือกเล่นได้ทั้งแบบ 4 ตัวเลือกหรือพิมพ์สะกดคำ",
              },
              {
                icon: Trophy,
                color: "text-amber-500 bg-amber-500/10",
                title: "Weekly Leaderboard",
                desc: "แข่งอันดับ Top 20 ผู้พิชิตคำศัพท์ประจำสัปดาห์ อวดเลเวลและ Streak กับผู้เล่นทั่วประเทศ",
              },
              {
                icon: PackagePlus,
                color: "text-violet-500 bg-violet-500/10",
                title: "สุ่มเพิ่มชุดคำศัพท์ในคลิกเดียว",
                desc: "เลือกสุ่มเพิ่ม 10 หรือ 20 คำจากคลัง Oxford 3000 / TOEIC / Business เข้าคลังส่วนตัวทันที",
              },
              {
                icon: Smartphone,
                color: "text-emerald-500 bg-emerald-500/10",
                title: "เร็ว ลื่น รองรับ PWA มือถือ",
                desc: "ติดตั้งลงหน้าจอมือถือใช้งานเหมือนแอปแท้ ออกเสียงได้ในตัว ไม่ต้องโหลดจากสโตร์",
              },
            ].map((f) => (
              <div
                key={f.title}
                className="rounded-3xl border border-zinc-200/70 dark:border-zinc-800/70 bg-white dark:bg-zinc-900/40 p-6 hover:border-amber-500/40 hover:shadow-lg transition-all"
              >
                <div className={`w-12 h-12 rounded-2xl flex items-center justify-center mb-4 ${f.color}`}>
                  <f.icon className="h-6 w-6" />
                </div>
                <h3 className="text-lg font-bold mb-2">{f.title}</h3>
                <p className="text-sm text-muted-foreground leading-relaxed">{f.desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Game Modes Showcase */}
      <section className="py-20 bg-zinc-50 dark:bg-zinc-900/30 border-y border-zinc-200/70 dark:border-zinc-800/70">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="flex flex-col sm:flex-row sm:items-end justify-between mb-12 gap-4">
            <div>
              <h2 className="text-3xl sm:text-4xl font-black tracking-tight mb-2">มินิเกมหลากหลาย สนุกไม่มีเบื่อ</h2>
              <p className="text-muted-foreground">เลือกโหมดที่ใช่ จะสายลุย สายฟัง หรือสายสะกดคำ ก็เล่นได้หมด</p>
            </div>
            <Button variant="pill-outline" size="pill-sm" className="gap-1.5 self-start sm:self-auto" asChild>
              <Link href="/games">
                ดูเกมทั้งหมด <ChevronRight className="h-4 w-4" />
              </Link>
            </Button>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <GameShowcaseCard
              title="RPG Battle Mode"
              badge="POPULAR"
              description="สู้มอนสเตอร์ด้วยคำศัพท์ ตอบถูกโจมตี ตอบผิดโดนตี! สะสม XP อัปเลเวล"
              image="/assets/pages/home/mini_boss.png"
              href="/games/oxford3000"
              accent="from-violet-500/15 to-transparent border-violet-500/30"
            />
            <GameShowcaseCard
              title="Time Attack & Speed"
              badge="SPEED"
              description="แข่งกับเวลาทำคอมโบตอบศัพท์ให้ไวที่สุด พร้อมเก็บแต้มขึ้น Weekly Leaderboard"
              image="/assets/pages/home/soldier.png"
              href="/games"
              accent="from-amber-500/15 to-transparent border-amber-500/30"
            />
            <GameShowcaseCard
              title="Vocab & Verb Writing"
              badge="WRITE"
              description="ท้าทายการสะกดคำและผันกริยา 3 ช่อง (V1/V2/V3) ให้แม่นเป๊ะทุกตัวอักษร"
              image="/assets/pages/home/mage_writing.png"
              href="/games/public-verb-writing"
              accent="from-emerald-500/15 to-transparent border-emerald-500/30"
            />
          </div>
        </div>
      </section>

      {/* Interactive Stories Showcase */}
      <section className="py-20">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div className="flex flex-col sm:flex-row sm:items-end justify-between mb-12 gap-4">
            <div className="space-y-2">
              <Badge variant="outline" className="border-emerald-500/40 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 font-bold px-3 py-1">
                INTERACTIVE STORIES
              </Badge>
              <h2 className="text-3xl sm:text-4xl font-black tracking-tight">
                ฝึกอ่านเรื่องสั้น 2 ภาษา พร้อมแตะดูคำศัพท์
              </h2>
              <p className="text-muted-foreground">
                อ่านเรื่องราวสนุกๆ แปลไทยเทียบประโยค แตะคำศัพท์ไฮไลต์เพื่อฟังเสียงและเพิ่มเข้าคลังส่วนตัวได้ทันที
              </p>
            </div>
            <Button variant="pill-outline" size="pill-sm" className="gap-1.5 self-start sm:self-auto" asChild>
              <Link href="/stories">
                ดูเรื่องราวทั้งหมด <ChevronRight className="h-4 w-4" />
              </Link>
            </Button>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            {(stories.length > 0
              ? stories
              : [
                  {
                    id: "fallback-1",
                    slug: "a-rainy-morning-in-kyoto",
                    title: "A Rainy Morning in Kyoto",
                    title_th: "เช้าวันฝนพรำในเกียวโต",
                    summary_th: "มิ้นท์เดินเล่นยามเช้าท่ามกลางสายฝนในย่านบ้านไม้เก่าของเกียวโต และได้พบกับร้านน้ำชาเล็กๆ แห่งหนึ่ง",
                    level: "A2",
                    category: "travel",
                    reading_time_minutes: 3,
                  },
                  {
                    id: "fallback-2",
                    slug: "the-midnight-coffee-shop",
                    title: "The Midnight Coffee Shop",
                    title_th: "ร้านกาแฟเที่ยงคืน",
                    summary_th: "เรื่องราวอบอุ่นใจในร้านกาแฟเล็กๆ ที่เปิดเฉพาะตอนกลางคืนสำหรับคนนอนไม่หลับ",
                    level: "B1",
                    category: "daily-life",
                    reading_time_minutes: 3,
                  },
                  {
                    id: "fallback-3",
                    slug: "the-missing-boarding-pass",
                    title: "The Missing Boarding Pass",
                    title_th: "บัตรขึ้นเครื่องที่หายไป",
                    summary_th: "พลอยต้องแข่งกับเวลาในสนามบินเพื่อตามหาบัตรขึ้นเครื่องก่อนเที่ยวบินไปโตเกียวจะออก",
                    level: "B1",
                    category: "travel",
                    reading_time_minutes: 3,
                  },
                ]
            ).map((story) => (
              <Link
                key={story.id}
                href={`/stories/${story.slug}`}
                className="group rounded-3xl border border-zinc-200/80 dark:border-zinc-800 bg-white dark:bg-zinc-900/50 p-6 flex flex-col justify-between gap-4 hover:border-emerald-500/50 hover:shadow-xl hover:-translate-y-1 transition-all"
              >
                <div className="space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <Badge variant="outline" className="border-amber-500/40 bg-amber-500/10 text-amber-600 dark:text-amber-400 font-black text-[11px]">
                        {story.level}
                      </Badge>
                      <Badge variant="secondary" className="text-[11px] capitalize">
                        {story.category}
                      </Badge>
                    </div>
                    <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                      <Clock className="h-3.5 w-3.5" /> {story.reading_time_minutes} นาที
                    </span>
                  </div>
                  <div>
                    <h3 className="text-xl font-black group-hover:text-emerald-500 transition-colors line-clamp-1">
                      {story.title}
                    </h3>
                    <p className="text-sm font-semibold text-amber-600 dark:text-amber-400 mt-0.5 line-clamp-1">
                      {story.title_th}
                    </p>
                  </div>
                  <p className="text-sm text-muted-foreground leading-relaxed line-clamp-3">
                    {story.summary_th}
                  </p>
                </div>
                <span className="inline-flex items-center gap-1 text-sm font-bold text-emerald-600 dark:text-emerald-400 group-hover:translate-x-1 transition-transform pt-2">
                  อ่านเรื่องนี้ <ChevronRight className="h-4 w-4" />
                </span>
              </Link>
            ))}
          </div>
        </div>
      </section>

      {/* Support & Final CTA */}
      <section className="py-20">
        <div className="mx-auto max-w-5xl px-4 sm:px-6 lg:px-8">
          <div className="rounded-3xl border border-rose-500/25 bg-gradient-to-br from-rose-500/10 via-amber-500/5 to-transparent p-8 sm:p-12 flex flex-col md:flex-row items-center gap-8 text-center md:text-left">
            <img
              src="/assets/pages/thanks/001.png"
              alt="Support Kindee Vocab"
              className="h-32 w-32 sm:h-40 sm:w-40 object-contain pixelated shrink-0 drop-shadow-xl"
            />
            <div className="flex-1 space-y-4">
              <div className="inline-flex items-center gap-1.5 text-xs font-bold text-rose-500 uppercase tracking-wider">
                <CheckCircle2 className="h-4 w-4" /> Free Forever • Community Powered
              </div>
              <h2 className="text-2xl sm:text-3xl font-black tracking-tight">
                พร้อมอัปสกิลคำศัพท์ของคุณวันนี้หรือยัง?
              </h2>
              <p className="text-sm sm:text-base text-muted-foreground leading-relaxed">
                สมัครฟรีใน 10 วินาที หรือร่วมสนับสนุนค่าเซิร์ฟเวอร์เพื่อให้ Kindee Vocab พัฒนาฟีเจอร์ใหม่ๆ ต่อไปได้เรื่อยๆ ครับ
              </p>
              <div className="flex flex-wrap items-center justify-center md:justify-start gap-3 pt-1">
                <Button variant="pill-chart-4" size="pill" className="font-bold gap-2" asChild>
                  <Link href={user ? "/dashboard" : "/register"}>
                    <Swords className="h-4 w-4" /> {user ? "เข้าสู่ Dashboard" : "สร้างบัญชีฟรีเลย"}
                  </Link>
                </Button>
                <Button variant="pill-destructive" size="pill" className="font-bold gap-2" asChild>
                  <Link href="/donate">
                    <Heart className="h-4 w-4 fill-current" /> ซัพพอร์ตเรา
                  </Link>
                </Button>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="py-10 border-t border-zinc-200/70 dark:border-zinc-800/70">
        <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 flex flex-col md:flex-row items-center justify-between gap-6">
          <div className="flex items-center gap-2.5">
            <img src="/assets/logos/logo.png" alt="Kindee Vocab" className="h-6 w-6 object-contain pixelated" />
            <span className="text-xs font-bold uppercase tracking-widest text-muted-foreground">
              Kindee Vocab &copy; 2026
            </span>
          </div>
          <div className="flex flex-wrap justify-center gap-6 text-sm text-muted-foreground">
            <Link href="/learn/oxford3000" className="hover:text-amber-500 transition-colors">Oxford 3000</Link>
            <Link href="/learn/toeic" className="hover:text-amber-500 transition-colors">TOEIC</Link>
            <Link href="/learn/travel" className="hover:text-amber-500 transition-colors">Travel & Hotel</Link>
            <Link href="/learn/business" className="hover:text-amber-500 transition-colors">Business</Link>
            <Link href="/stories" className="hover:text-emerald-500 transition-colors">Stories</Link>
            <Link href="/games" className="hover:text-amber-500 transition-colors">Games</Link>
            <Link href="/leaderboard" className="hover:text-amber-500 transition-colors">Leaderboard</Link>
            <Link href="/donate" className="hover:text-rose-500 transition-colors">Support</Link>
          </div>
        </div>
      </footer>

      <style jsx global>{`
        @keyframes float {
          0%, 100% { transform: translateY(0px) scaleX(-1); }
          50% { transform: translateY(-10px) scaleX(-1); }
        }
        @keyframes float-slow {
          0%, 100% { transform: translateY(0px); }
          50% { transform: translateY(-8px); }
        }
        .animate-float {
          animation: float 3.5s ease-in-out infinite;
        }
        .animate-float-slow {
          animation: float-slow 4.5s ease-in-out infinite;
        }
      `}</style>
    </div>
  )
}

function GameShowcaseCard({
  title,
  badge,
  description,
  image,
  href,
  accent,
}: {
  title: string
  badge: string
  description: string
  image: string
  href: string
  accent: string
}) {
  return (
    <Link
      href={href}
      className={`group rounded-3xl border bg-gradient-to-br p-6 flex flex-col justify-between gap-6 transition-all hover:-translate-y-1 hover:shadow-xl ${accent}`}
    >
      <div className="space-y-3">
        <Badge variant="outline" className="text-[11px] font-black tracking-wider">
          {badge}
        </Badge>
        <h3 className="text-2xl font-black group-hover:text-amber-500 transition-colors">{title}</h3>
        <p className="text-sm text-muted-foreground leading-relaxed">{description}</p>
      </div>
      <div className="flex items-end justify-between pt-2">
        <span className="inline-flex items-center gap-1 text-sm font-bold text-amber-500 group-hover:translate-x-1 transition-transform">
          เล่นโหมดนี้ <ChevronRight className="h-4 w-4" />
        </span>
        <img
          src={image}
          alt={title}
          className="h-28 w-28 object-contain pixelated drop-shadow-xl group-hover:scale-110 transition-transform duration-300"
        />
      </div>
    </Link>
  )
}

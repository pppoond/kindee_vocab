"use client"

import { useEffect, useState } from "react"
import Link from "next/link"
import { apiClient, UserProfile } from "@/lib/api/client"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Flame, Trophy, Sparkles, Lock, Settings2, Brain, Loader2, Gamepad2, BookOpen } from "lucide-react"
import { useAlert } from "@/components/alert-provider"
import { PushNotificationSetting } from "@/components/push-notification-button"

const AVATAR_IMAGE_MAP: Record<string, string> = {
  knight: "/assets/logos/logo.png",
  soldier: "/assets/pages/home/soldier.png",
  mage: "/assets/pages/home/mage_writing.png",
  hero_red: "/assets/pages/home/hero_red.png",
  mini_boss: "/assets/pages/home/mini_boss.png",
  demon: "/assets/pages/home/demon_load_black.png",
}

export function getAvatarImage(avatarId?: string) {
  return AVATAR_IMAGE_MAP[avatarId || "knight"] || AVATAR_IMAGE_MAP.knight
}

export function PlayerProfileCard() {
  const [profile, setProfile] = useState<UserProfile | null>(null)
  const [openModal, setOpenModal] = useState(false)
  const [displayName, setDisplayName] = useState("")
  const [avatarId, setAvatarId] = useState("knight")
  const [showOnLeaderboard, setShowOnLeaderboard] = useState(true)
  const [saving, setSaving] = useState(false)
  const { showAlert } = useAlert()

  useEffect(() => {
    apiClient.getProfile().then((res) => {
      if (res.success && res.data) {
        setProfile(res.data)
        setDisplayName(res.data.display_name || "")
        setAvatarId(res.data.avatar_id || "knight")
        setShowOnLeaderboard(res.data.show_on_leaderboard)
      }
    })
  }, [])

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    try {
      const res = await apiClient.updateProfile({
        display_name: displayName.trim(),
        avatar_id: avatarId,
        show_on_leaderboard: showOnLeaderboard,
      })
      if (!res.success || !res.data) {
        throw new Error(res.error || "บันทึกโปรไฟล์ไม่สำเร็จ")
      }
      setProfile(res.data)
      setOpenModal(false)
      showAlert("อัปเดตโปรไฟล์เรียบร้อยแล้ว!", { type: "success" })
    } catch (err: any) {
      showAlert(err.message, { type: "error" })
    } finally {
      setSaving(false)
    }
  }

  if (!profile) return null

  const xpSpan = Math.max(1, profile.next_level_xp - profile.current_level_xp)
  const xpProgress = Math.min(
    100,
    Math.max(0, Math.round(((profile.xp - profile.current_level_xp) / xpSpan) * 100))
  )

  return (
    <>
      <div className="mb-6 relative overflow-hidden rounded-3xl border border-amber-500/25 bg-gradient-to-r from-amber-500/10 via-orange-500/5 to-violet-500/10 p-5 sm:p-6 shadow-sm backdrop-blur-xl">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-5">
          {/* Left: Avatar + Name + XP bar */}
          <div className="flex items-center gap-4 flex-1 min-w-0">
            <button
              type="button"
              onClick={() => setOpenModal(true)}
              className="relative group shrink-0 rounded-2xl border-2 border-amber-500/40 bg-white/80 dark:bg-zinc-900/80 p-2 shadow-md hover:border-amber-500 transition-all"
              title="เปลี่ยน Pixel Avatar"
            >
              <img
                src={getAvatarImage(profile.avatar_id)}
                alt="Player Avatar"
                className="h-14 w-14 sm:h-16 sm:w-16 object-contain pixelated group-hover:scale-105 transition-transform"
              />
              <Badge className="absolute -bottom-2 -right-2 bg-amber-500 text-white border-none text-[11px] font-black px-2 py-0.5 shadow">
                Lv.{profile.level}
              </Badge>
            </button>

            <div className="flex-1 min-w-0 space-y-2">
              <div className="flex flex-wrap items-center gap-2">
                <h2 className="text-lg sm:text-xl font-black tracking-tight truncate">
                  {profile.display_name || "นักผจญภัยคำศัพท์"}
                </h2>
                <Badge
                  variant="outline"
                  className="gap-1 border-orange-500/40 bg-orange-500/10 text-orange-600 dark:text-orange-400 font-bold"
                >
                  <Flame className="h-3.5 w-3.5 fill-orange-500 text-orange-500" />
                  {profile.current_streak} วันติด
                </Badge>
                {profile.longest_streak > 0 && (
                  <span className="text-xs text-muted-foreground hidden sm:inline">
                    (สูงสุด {profile.longest_streak} วัน)
                  </span>
                )}
              </div>

              {/* XP Bar */}
              <div className="space-y-1 max-w-md">
                <div className="flex items-center justify-between text-xs font-semibold text-muted-foreground">
                  <span className="flex items-center gap-1 text-amber-600 dark:text-amber-400">
                    <Sparkles className="h-3.5 w-3.5" />
                    {profile.xp.toLocaleString()} XP
                  </span>
                  <span>
                    ถัดไป Lv.{profile.level + 1} ({profile.next_level_xp.toLocaleString()} XP)
                  </span>
                </div>
                <div className="h-2.5 w-full rounded-full bg-zinc-200 dark:bg-zinc-800 overflow-hidden">
                  <div
                    className="h-full rounded-full bg-gradient-to-r from-amber-400 via-orange-500 to-rose-500 transition-all duration-700"
                    style={{ width: `${xpProgress}%` }}
                  />
                </div>
              </div>
            </div>
          </div>

          {/* Right: Quick Action Buttons */}
          <div className="flex flex-wrap items-center gap-2 shrink-0">
            <Button variant="pill-chart-4" size="pill-sm" className="gap-1.5 font-bold shadow-sm shadow-amber-500/20" asChild>
              <Link href="/games">
                <Gamepad2 className="h-4 w-4" />
                <span>เล่นเกม</span>
              </Link>
            </Button>
            <Button
              variant="pill-outline"
              size="pill-sm"
              className="gap-1.5 font-bold border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 hover:bg-emerald-500/20"
              asChild
            >
              <Link href="/stories">
                <BookOpen className="h-4 w-4" />
                <span>อ่านเรื่องราว</span>
              </Link>
            </Button>
            <Button variant="pill-outline" size="pill-sm" className="gap-1.5 text-rose-600 dark:text-rose-400 border-rose-500/30" asChild>
              <Link href="/games/review">
                <Brain className="h-4 w-4" />
                <span>ทบทวนคำผิด</span>
              </Link>
            </Button>
            <Button variant="pill-outline" size="pill-sm" className="gap-1.5 text-amber-600 dark:text-amber-400" asChild>
              <Link href="/leaderboard">
                <Trophy className="h-4 w-4" />
                <span>อันดับ</span>
              </Link>
            </Button>
            <Button variant="pill-outline" size="pill-sm" className="gap-1.5" onClick={() => setOpenModal(true)}>
              <Settings2 className="h-4 w-4" />
              <span>ตั้งค่า</span>
            </Button>
          </div>
        </div>
      </div>

      {/* Pixel Profile & Avatar Picker Dialog */}
      <Dialog open={openModal} onOpenChange={setOpenModal}>
        <DialogContent className="w-[calc(100vw-2rem)] sm:max-w-lg max-h-[82dvh] overflow-y-auto rounded-3xl p-5 sm:p-6">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-xl font-black">
              <Sparkles className="h-5 w-5 text-amber-500" />
              โปรไฟล์นักผจญภัย (Lv.{profile.level})
            </DialogTitle>
            <DialogDescription>
              ตั้งชื่อเล่นและเลือก Pixel Avatar ที่ปลดล็อกตามเลเวลของคุณ
            </DialogDescription>
          </DialogHeader>

          <form onSubmit={handleSave} className="space-y-5 py-2">
            <div className="grid gap-2">
              <Label htmlFor="display_name">ชื่อที่แสดง (Display Name)</Label>
              <Input
                id="display_name"
                maxLength={30}
                placeholder="เช่น VocabMaster99"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
              />
            </div>

            <div className="grid gap-2">
              <Label>เลือก Pixel Avatar</Label>
              <div className="grid grid-cols-3 gap-2 sm:gap-3">
                {profile.avatars.map((av) => {
                  const selected = avatarId === av.id
                  return (
                    <button
                      key={av.id}
                      type="button"
                      disabled={!av.unlocked}
                      onClick={() => av.unlocked && setAvatarId(av.id)}
                      className={`relative flex flex-col items-center gap-1 rounded-2xl border p-2 sm:p-3 transition-all ${
                        selected
                          ? "border-amber-500 bg-amber-500/10 ring-2 ring-amber-500/30"
                          : av.unlocked
                          ? "border-zinc-200 dark:border-zinc-800 hover:border-amber-500/50"
                          : "border-zinc-200/50 dark:border-zinc-800/50 opacity-50 cursor-not-allowed"
                      }`}
                    >
                      <img
                        src={av.image}
                        alt={av.name}
                        className={`h-12 w-12 sm:h-14 sm:w-14 object-contain pixelated ${!av.unlocked ? "grayscale" : ""}`}
                      />
                      <span className="text-xs font-bold text-center line-clamp-1">{av.name}</span>
                      {!av.unlocked && (
                        <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-muted-foreground">
                          <Lock className="h-3 w-3" /> Lv.{av.required_level}
                        </span>
                      )}
                    </button>
                  )
                })}
              </div>
            </div>

            <label className="flex items-center gap-2.5 cursor-pointer">
              <input
                type="checkbox"
                checked={showOnLeaderboard}
                onChange={(e) => setShowOnLeaderboard(e.target.checked)}
                className="h-4 w-4 rounded border-zinc-300 text-amber-500 focus:ring-amber-500"
              />
              <span className="text-sm font-medium">แสดงชื่อของฉันบน Weekly Leaderboard</span>
            </label>

            <PushNotificationSetting />

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setOpenModal(false)}>
                ยกเลิก
              </Button>
              <Button type="submit" disabled={saving} className="bg-amber-500 hover:bg-amber-600 text-white font-bold">
                {saving ? (
                  <>
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                    กำลังบันทึก...
                  </>
                ) : (
                  "บันทึกโปรไฟล์"
                )}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </>
  )
}

"use client"

import { useState } from "react"
import Link from "next/link"
import {
  apiClient,
  type StoryItem,
  type StoryVocabHighlight,
} from "@/lib/api/client"
import { useAlert } from "@/components/alert-provider"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Label } from "@/components/ui/label"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  BookOpen,
  Clock,
  ExternalLink,
  Eye,
  EyeOff,
  Loader2,
  Pencil,
  Plus,
  Search,
  Trash2,
  X,
} from "lucide-react"
import {
  getCategoryLabel,
  getLevelStyle,
} from "@/app/stories/StoriesListClient"

const LEVELS = ["A1", "A2", "B1", "B2", "C1", "C2"]

const CATEGORIES = [
  { value: "daily-life", label: "ชีวิตประจำวัน (daily-life)" },
  { value: "travel", label: "ท่องเที่ยว (travel)" },
  { value: "work", label: "การทำงาน (work)" },
  { value: "culture", label: "วัฒนธรรม (culture)" },
  { value: "mystery", label: "ลึกลับ (mystery)" },
  { value: "food", label: "อาหาร (food)" },
  { value: "technology", label: "เทคโนโลยี (technology)" },
]

const EMPTY_HIGHLIGHT: StoryVocabHighlight = {
  word: "",
  type: "noun",
  meaning: "",
  example: "",
}

export function StoriesAdminClient({
  initialStories,
}: {
  initialStories: StoryItem[]
}) {
  const [stories, setStories] = useState<StoryItem[]>(initialStories)
  const [search, setSearch] = useState("")
  const [openModal, setOpenModal] = useState(false)
  const [editingStory, setEditingStory] = useState<StoryItem | null>(null)
  const [saving, setSaving] = useState(false)

  const { showAlert, showConfirm } = useAlert()

  const [formData, setFormData] = useState({
    slug: "",
    title: "",
    title_th: "",
    summary: "",
    summary_th: "",
    content: "",
    content_th: "",
    level: "A2",
    category: "daily-life",
    reading_time_minutes: 3,
    is_published: true,
    vocab_highlights: [{ ...EMPTY_HIGHLIGHT }] as StoryVocabHighlight[],
  })

  const resetForm = () => {
    setFormData({
      slug: "",
      title: "",
      title_th: "",
      summary: "",
      summary_th: "",
      content: "",
      content_th: "",
      level: "A2",
      category: "daily-life",
      reading_time_minutes: 3,
      is_published: true,
      vocab_highlights: [{ ...EMPTY_HIGHLIGHT }],
    })
    setEditingStory(null)
  }

  const openCreateModal = () => {
    resetForm()
    setOpenModal(true)
  }

  const openEditModal = (story: StoryItem) => {
    setEditingStory(story)
    setFormData({
      slug: story.slug,
      title: story.title,
      title_th: story.title_th,
      summary: story.summary,
      summary_th: story.summary_th,
      content: story.content,
      content_th: story.content_th,
      level: story.level || "A2",
      category: story.category || "daily-life",
      reading_time_minutes: story.reading_time_minutes || 3,
      is_published: story.is_published,
      vocab_highlights:
        Array.isArray(story.vocab_highlights) && story.vocab_highlights.length > 0
          ? story.vocab_highlights.map((v) => ({ ...v }))
          : [{ ...EMPTY_HIGHLIGHT }],
    })
    setOpenModal(true)
  }

  const updateHighlight = (
    idx: number,
    field: keyof StoryVocabHighlight,
    value: string
  ) => {
    setFormData((prev) => {
      const next = [...prev.vocab_highlights]
      next[idx] = { ...next[idx], [field]: value }
      return { ...prev, vocab_highlights: next }
    })
  }

  const addHighlightRow = () => {
    setFormData((prev) => ({
      ...prev,
      vocab_highlights: [...prev.vocab_highlights, { ...EMPTY_HIGHLIGHT }],
    }))
  }

  const removeHighlightRow = (idx: number) => {
    setFormData((prev) => ({
      ...prev,
      vocab_highlights: prev.vocab_highlights.filter((_, i) => i !== idx),
    }))
  }

  const handleSave = async () => {
    if (
      !formData.title.trim() ||
      !formData.title_th.trim() ||
      !formData.summary.trim() ||
      !formData.summary_th.trim() ||
      !formData.content.trim() ||
      !formData.content_th.trim()
    ) {
      showAlert("กรุณากรอกหัวข้อ สรุป และเนื้อหาทั้งภาษาอังกฤษและภาษาไทยให้ครบ", {
        type: "info",
        title: "ข้อมูลไม่ครบถ้วน",
      })
      return
    }

    const cleanedHighlights = formData.vocab_highlights
      .map((v) => ({
        word: v.word.trim(),
        type: v.type.trim() || "noun",
        meaning: v.meaning.trim(),
        example: v.example.trim(),
      }))
      .filter((v) => v.word && v.meaning)

    setSaving(true)
    try {
      const payload = {
        slug: formData.slug.trim() || undefined,
        title: formData.title.trim(),
        title_th: formData.title_th.trim(),
        summary: formData.summary.trim(),
        summary_th: formData.summary_th.trim(),
        content: formData.content.trim(),
        content_th: formData.content_th.trim(),
        level: formData.level,
        category: formData.category,
        reading_time_minutes: Number(formData.reading_time_minutes) || 3,
        is_published: formData.is_published,
        vocab_highlights: cleanedHighlights,
      }

      if (editingStory) {
        const res = await apiClient.updateStory(editingStory.id, payload)
        if (!res.success || !res.data) {
          throw new Error(res.error || "ไม่สามารถอัปเดตเรื่องสั้นได้")
        }
        setStories((prev) =>
          prev.map((s) => (s.id === editingStory.id ? res.data! : s))
        )
        showAlert("อัปเดตเรื่องสั้นเรียบร้อยแล้ว", { type: "success" })
      } else {
        const res = await apiClient.createStory(payload)
        if (!res.success || !res.data) {
          throw new Error(res.error || "ไม่สามารถสร้างเรื่องสั้นได้")
        }
        setStories((prev) => [res.data!, ...prev])
        showAlert("สร้างเรื่องสั้นเรียบร้อยแล้ว", { type: "success" })
      }

      setOpenModal(false)
      resetForm()
    } catch (err: any) {
      showAlert(err?.message || "เกิดข้อผิดพลาดในการบันทึก", {
        type: "error",
        title: "บันทึกไม่สำเร็จ",
      })
    } finally {
      setSaving(false)
    }
  }

  const handleTogglePublish = async (story: StoryItem) => {
    const res = await apiClient.updateStory(story.id, {
      is_published: !story.is_published,
    })
    if (!res.success || !res.data) {
      showAlert(res.error || "ไม่สามารถเปลี่ยนสถานะได้", { type: "error" })
      return
    }
    setStories((prev) =>
      prev.map((s) => (s.id === story.id ? res.data! : s))
    )
  }

  const handleDelete = async (story: StoryItem) => {
    const confirmed = await showConfirm(
      `คุณต้องการลบเรื่องสั้น "${story.title}" ใช่หรือไม่? การลบไม่สามารถย้อนกลับได้`,
      { title: "ยืนยันการลบเรื่องสั้น" }
    )
    if (!confirmed) return

    const res = await apiClient.deleteStory(story.id)
    if (!res.success) {
      showAlert(res.error || "ไม่สามารถลบเรื่องสั้นได้", { type: "error" })
      return
    }
    setStories((prev) => prev.filter((s) => s.id !== story.id))
    showAlert("ลบเรื่องสั้นเรียบร้อยแล้ว", { type: "success" })
  }

  const filtered = stories.filter((s) => {
    const q = search.trim().toLowerCase()
    if (!q) return true
    return (
      s.title.toLowerCase().includes(q) ||
      s.title_th.toLowerCase().includes(q) ||
      s.slug.toLowerCase().includes(q) ||
      s.category.toLowerCase().includes(q)
    )
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight flex items-center gap-2">
            <BookOpen className="h-6 w-6 text-amber-500" />
            จัดการเรื่องสั้น (Stories)
          </h1>
          <p className="text-sm text-muted-foreground">
            สร้าง แก้ไข และเผยแพร่เรื่องสั้นภาษาอังกฤษ-ไทย พร้อมคำศัพท์ไฮไลต์ ({stories.length} เรื่อง)
          </p>
        </div>
        <Button
          onClick={openCreateModal}
          className="gap-2 bg-amber-500 hover:bg-amber-600 text-white"
        >
          <Plus className="h-4 w-4" />
          สร้างเรื่องสั้นใหม่
        </Button>
      </div>

      <div className="relative max-w-sm">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
        <Input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="ค้นหาชื่อเรื่อง หรือ slug..."
          className="pl-9 bg-white dark:bg-zinc-950"
        />
      </div>

      {filtered.length === 0 ? (
        <Card>
          <CardContent className="py-12 text-center text-muted-foreground">
            ยังไม่มีเรื่องสั้นในระบบ
          </CardContent>
        </Card>
      ) : (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
          {filtered.map((story) => {
            const vocabCount = Array.isArray(story.vocab_highlights)
              ? story.vocab_highlights.length
              : 0

            return (
              <Card key={story.id} className="flex flex-col justify-between">
                <CardHeader className="pb-3 space-y-2">
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex items-center gap-1.5 flex-wrap">
                      <Badge
                        variant="outline"
                        className={`font-bold ${getLevelStyle(story.level)}`}
                      >
                        {story.level}
                      </Badge>
                      <Badge variant="secondary">
                        {getCategoryLabel(story.category)}
                      </Badge>
                      <Badge
                        variant={story.is_published ? "default" : "outline"}
                        className={
                          story.is_published
                            ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-500/30"
                            : "text-muted-foreground"
                        }
                      >
                        {story.is_published ? "Published" : "Draft"}
                      </Badge>
                    </div>
                    <span className="inline-flex items-center gap-1 text-xs text-muted-foreground shrink-0">
                      <Clock className="h-3.5 w-3.5" />
                      {story.reading_time_minutes} นาที
                    </span>
                  </div>

                  <div>
                    <CardTitle className="text-lg">{story.title}</CardTitle>
                    <CardDescription className="text-amber-600 dark:text-amber-400 font-medium">
                      {story.title_th}
                    </CardDescription>
                  </div>
                </CardHeader>

                <CardContent className="space-y-4">
                  <p className="text-sm text-muted-foreground line-clamp-2">
                    {story.summary_th}
                  </p>

                  <div className="flex flex-wrap items-center justify-between gap-2 pt-3 border-t text-xs text-muted-foreground">
                    <span>
                      slug: <code className="font-mono">{story.slug}</code> •{" "}
                      {vocabCount} คำศัพท์
                    </span>

                    <div className="flex items-center gap-1">
                      {story.is_published && (
                        <Button
                          size="icon"
                          variant="ghost"
                          className="h-8 w-8"
                          asChild
                          title="เปิดดูหน้าจริง"
                        >
                          <Link
                            href={`/stories/${encodeURIComponent(story.slug)}`}
                            target="_blank"
                          >
                            <ExternalLink className="h-4 w-4" />
                          </Link>
                        </Button>
                      )}
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-8 w-8"
                        onClick={() => handleTogglePublish(story)}
                        title={
                          story.is_published ? "ซ่อน (Draft)" : "เผยแพร่ (Publish)"
                        }
                      >
                        {story.is_published ? (
                          <EyeOff className="h-4 w-4" />
                        ) : (
                          <Eye className="h-4 w-4" />
                        )}
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-8 w-8"
                        onClick={() => openEditModal(story)}
                        title="แก้ไข"
                      >
                        <Pencil className="h-4 w-4" />
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-8 w-8 text-destructive hover:text-destructive"
                        onClick={() => handleDelete(story)}
                        title="ลบ"
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </div>
                  </div>
                </CardContent>
              </Card>
            )
          })}
        </div>
      )}

      {/* Create / Edit Modal */}
      <Dialog
        open={openModal}
        onOpenChange={(open) => {
          setOpenModal(open)
          if (!open) resetForm()
        }}
      >
        <DialogContent className="max-w-3xl max-h-[90vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>
              {editingStory ? "แก้ไขเรื่องสั้น" : "สร้างเรื่องสั้นใหม่"}
            </DialogTitle>
            <DialogDescription>
              คั่นแต่ละย่อหน้าด้วยการเว้นบรรทัดว่าง (Enter 2 ครั้ง) เพื่อให้ย่อหน้าภาษาอังกฤษและภาษาไทยจับคู่กันพอดี
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-2">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="space-y-1.5">
                <Label>Title (English) *</Label>
                <Input
                  value={formData.title}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, title: e.target.value }))
                  }
                  placeholder="A Rainy Morning in Kyoto"
                />
              </div>
              <div className="space-y-1.5">
                <Label>Title (Thai) *</Label>
                <Input
                  value={formData.title_th}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, title_th: e.target.value }))
                  }
                  placeholder="เช้าวันฝนพรำในเกียวโต"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-4 gap-3">
              <div className="space-y-1.5 sm:col-span-2">
                <Label>Slug (เว้นว่างเพื่อสร้างอัตโนมัติ)</Label>
                <Input
                  value={formData.slug}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, slug: e.target.value }))
                  }
                  placeholder="a-rainy-morning-in-kyoto"
                />
              </div>
              <div className="space-y-1.5">
                <Label>CEFR Level</Label>
                <Select
                  value={formData.level}
                  onValueChange={(v) => setFormData((p) => ({ ...p, level: v }))}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {LEVELS.map((lvl) => (
                      <SelectItem key={lvl} value={lvl}>
                        {lvl}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5">
                <Label>Reading Time (นาที)</Label>
                <Input
                  type="number"
                  min={1}
                  max={60}
                  value={formData.reading_time_minutes}
                  onChange={(e) =>
                    setFormData((p) => ({
                      ...p,
                      reading_time_minutes: Number(e.target.value) || 3,
                    }))
                  }
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="space-y-1.5">
                <Label>Category</Label>
                <Select
                  value={formData.category}
                  onValueChange={(v) =>
                    setFormData((p) => ({ ...p, category: v }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {CATEGORIES.map((c) => (
                      <SelectItem key={c.value} value={c.value}>
                        {c.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-1.5 flex items-end">
                <label className="flex items-center gap-2 cursor-pointer text-sm font-medium pb-2">
                  <input
                    type="checkbox"
                    checked={formData.is_published}
                    onChange={(e) =>
                      setFormData((p) => ({
                        ...p,
                        is_published: e.target.checked,
                      }))
                    }
                    className="h-4 w-4 rounded accent-amber-500"
                  />
                  เผยแพร่ทันที (Published)
                </label>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="space-y-1.5">
                <Label>Summary (English) *</Label>
                <Textarea
                  rows={2}
                  value={formData.summary}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, summary: e.target.value }))
                  }
                />
              </div>
              <div className="space-y-1.5">
                <Label>Summary (Thai) *</Label>
                <Textarea
                  rows={2}
                  value={formData.summary_th}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, summary_th: e.target.value }))
                  }
                />
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="space-y-1.5">
                <Label>Content (English) *</Label>
                <Textarea
                  rows={8}
                  value={formData.content}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, content: e.target.value }))
                  }
                  placeholder="Paragraph 1...\n\nParagraph 2..."
                />
              </div>
              <div className="space-y-1.5">
                <Label>Content (Thai) *</Label>
                <Textarea
                  rows={8}
                  value={formData.content_th}
                  onChange={(e) =>
                    setFormData((p) => ({ ...p, content_th: e.target.value }))
                  }
                  placeholder="ย่อหน้าที่ 1...\n\nย่อหน้าที่ 2..."
                />
              </div>
            </div>

            {/* Vocab Highlights Editor */}
            <div className="space-y-3 pt-2 border-t">
              <div className="flex items-center justify-between">
                <Label className="text-base font-semibold">
                  คำศัพท์ไฮไลต์ ({formData.vocab_highlights.length})
                </Label>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={addHighlightRow}
                  className="gap-1"
                >
                  <Plus className="h-3.5 w-3.5" />
                  เพิ่มคำศัพท์
                </Button>
              </div>

              <div className="space-y-3">
                {formData.vocab_highlights.map((v, idx) => (
                  <div
                    key={idx}
                    className="grid grid-cols-1 sm:grid-cols-12 gap-2 p-3 rounded-xl border bg-zinc-50/70 dark:bg-zinc-900/50 relative"
                  >
                    <Input
                      className="sm:col-span-3"
                      placeholder="Word (e.g. cozy)"
                      value={v.word}
                      onChange={(e) =>
                        updateHighlight(idx, "word", e.target.value)
                      }
                    />
                    <Input
                      className="sm:col-span-2"
                      placeholder="Type (noun/verb)"
                      value={v.type}
                      onChange={(e) =>
                        updateHighlight(idx, "type", e.target.value)
                      }
                    />
                    <Input
                      className="sm:col-span-3"
                      placeholder="ความหมายภาษาไทย"
                      value={v.meaning}
                      onChange={(e) =>
                        updateHighlight(idx, "meaning", e.target.value)
                      }
                    />
                    <div className="sm:col-span-4 flex items-center gap-1.5">
                      <Input
                        placeholder="ตัวอย่างประโยค (Optional)"
                        value={v.example}
                        onChange={(e) =>
                          updateHighlight(idx, "example", e.target.value)
                        }
                      />
                      <Button
                        type="button"
                        size="icon"
                        variant="ghost"
                        onClick={() => removeHighlightRow(idx)}
                        className="h-9 w-9 shrink-0 text-muted-foreground hover:text-destructive"
                      >
                        <X className="h-4 w-4" />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setOpenModal(false)}
            >
              ยกเลิก
            </Button>
            <Button
              type="button"
              disabled={saving}
              onClick={handleSave}
              className="gap-2 bg-amber-500 hover:bg-amber-600 text-white"
            >
              {saving && <Loader2 className="h-4 w-4 animate-spin" />}
              {editingStory ? "บันทึกการแก้ไข" : "สร้างเรื่องสั้น"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

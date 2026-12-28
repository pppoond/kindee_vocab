import { Metadata } from "next"
import { notFound } from "next/navigation"
import { serverApi } from "@/lib/api/server"
import { StoryReaderClient } from "./StoryReaderClient"

const baseUrl = process.env.NEXT_PUBLIC_APP_URL || "https://kindee-vocab.vercel.app"

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>
}): Promise<Metadata> {
  const { slug } = await params
  const res = await serverApi.getStoryBySlug(slug)

  if (!res.success || !res.data) {
    return {
      title: "ไม่พบเรื่องสั้น | Kindee Vocab",
    }
  }

  const story = res.data
  const title = `${story.title} (${story.title_th}) — เรื่องสั้นระดับ ${story.level}`
  const description = `${story.summary_th} ฝึกอ่านภาษาอังกฤษพร้อมคำแปลไทยทีละย่อหน้าและคำศัพท์เด่น ${story.vocab_highlights?.length || 0} คำบน Kindee Vocab`
  const pageUrl = `${baseUrl}/stories/${encodeURIComponent(story.slug)}`

  return {
    title,
    description,
    keywords: [
      story.title,
      story.title_th,
      `เรื่องสั้นภาษาอังกฤษ ${story.level}`,
      "ฝึกอ่านภาษาอังกฤษ",
      "Kindee Vocab",
      ...(story.vocab_highlights || []).map((v) => v.word),
    ],
    alternates: {
      canonical: pageUrl,
    },
    openGraph: {
      title: `${title} | Kindee Vocab`,
      description,
      url: pageUrl,
      type: "article",
      locale: "th_TH",
      siteName: "Kindee Vocab",
    },
  }
}

export default async function StoryDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>
}) {
  const { slug } = await params
  const [storyRes, listRes] = await Promise.all([
    serverApi.getStoryBySlug(slug),
    serverApi.getPublishedStories(),
  ])

  if (!storyRes.success || !storyRes.data) {
    notFound()
  }

  const story = storyRes.data
  const relatedStories = (listRes.success && listRes.data ? listRes.data : [])
    .filter((s) => s.slug !== story.slug)
    .slice(0, 3)

  return <StoryReaderClient story={story} relatedStories={relatedStories} />
}

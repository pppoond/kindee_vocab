import { MetadataRoute } from 'next'
import { serverApi } from '@/lib/api/server'

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const baseUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://kindee-vocab.vercel.app'
  const now = new Date()

  // 1. Static public pages (including free public game modes & leaderboard)
  const staticRoutes: MetadataRoute.Sitemap = [
    {
      url: baseUrl,
      lastModified: now,
      changeFrequency: 'daily',
      priority: 1.0,
    },
    {
      url: `${baseUrl}/games`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.9,
    },
    {
      url: `${baseUrl}/games/fill-blank`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.85,
    },
    {
      url: `${baseUrl}/games/listening`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.85,
    },
    {
      url: `${baseUrl}/games/oxford3000`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.85,
    },
    {
      url: `${baseUrl}/games/public-verb-writing`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.8,
    },
    {
      url: `${baseUrl}/leaderboard`,
      lastModified: now,
      changeFrequency: 'daily',
      priority: 0.75,
    },
    {
      url: `${baseUrl}/donate`,
      lastModified: now,
      changeFrequency: 'monthly',
      priority: 0.4,
    },
  ]

  // 2. Dynamic vocabulary category pages from Go API (e.g. oxford3000, toeic, business, food, travel, irregular-verbs)
  try {
    const res = await serverApi.getPublicTags()
    if (res.success && res.data && res.data.length > 0) {
      const categoryRoutes: MetadataRoute.Sitemap = res.data.map((tag) => ({
        url: `${baseUrl}/learn/${encodeURIComponent(tag.name)}`,
        lastModified: now,
        changeFrequency: 'daily',
        priority: 0.9,
      }))
      return [...staticRoutes, ...categoryRoutes]
    }
  } catch (error) {
    console.error('Error generating dynamic sitemap:', error)
  }

  return staticRoutes
}

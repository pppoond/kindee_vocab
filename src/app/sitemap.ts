import { MetadataRoute } from 'next'
import { serverApi } from '@/lib/api/server'

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const baseUrl = process.env.NEXT_PUBLIC_APP_URL || 'https://kindee-vocab.vercel.app'

  // 1. Static main pages
  const staticRoutes: MetadataRoute.Sitemap = [
    {
      url: baseUrl,
      lastModified: new Date(),
      changeFrequency: 'daily',
      priority: 1.0,
    },
    {
      url: `${baseUrl}/games`,
      lastModified: new Date(),
      changeFrequency: 'weekly',
      priority: 0.8,
    },
    {
      url: `${baseUrl}/donate`,
      lastModified: new Date(),
      changeFrequency: 'monthly',
      priority: 0.5,
    },
  ]

  // 2. Dynamic category pages from Go API
  try {
    const res = await serverApi.getPublicTags()
    if (res.success && res.data && res.data.length > 0) {
      const categoryRoutes: MetadataRoute.Sitemap = res.data.map((tag) => ({
        url: `${baseUrl}/learn/${encodeURIComponent(tag.name)}`,
        lastModified: new Date(),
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

import { serverApi } from "@/lib/api/server"
import { StoriesAdminClient } from "./StoriesAdminClient"

export const metadata = {
  title: "จัดการเรื่องสั้น (Stories) - Backoffice",
}

export default async function BackofficeStoriesPage() {
  const res = await serverApi.getAdminStories()
  const stories = res.success && res.data ? res.data : []

  return <StoriesAdminClient initialStories={stories} />
}

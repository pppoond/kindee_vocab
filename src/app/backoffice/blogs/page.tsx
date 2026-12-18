import { serverApi } from "@/lib/api/server"
import { BlogsClient } from "./BlogsClient"

export const dynamic = "force-dynamic"

export default async function BlogsPage() {
  const res = await serverApi.getAdminBlogs()

  if (!res.success) {
    console.error("Error fetching blogs:", res.error)
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Blogs & Announcement Management</h2>
        <p className="text-muted-foreground">สร้างและจัดการบล็อก/ข่าวสารแจ้งเตือนสำหรับแสดงผลแก่ User บนหน้า Dashboard</p>
      </div>
      
      <BlogsClient initialBlogs={res.data || []} />
    </div>
  )
}

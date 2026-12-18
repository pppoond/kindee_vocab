import { serverApi } from "@/lib/api/server"
import { TicketsClient } from "./TicketsClient"

export const dynamic = "force-dynamic"

export default async function TicketsPage() {
  const res = await serverApi.getAdminTickets()

  if (!res.success) {
    console.error("Error fetching tickets:", res.error)
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Tickets</h2>
        <p className="text-muted-foreground">Manage user reports and feedback.</p>
      </div>
      
      <TicketsClient initialTickets={res.data || []} />
    </div>
  )
}

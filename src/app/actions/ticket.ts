"use server"

import { serverApi } from "@/lib/api/server"

export async function submitTicket(formData: FormData) {
  const title = formData.get("title") as string
  const type = formData.get("type") as string
  const description = formData.get("description") as string

  if (!title || !type || !description) {
    return { error: "Missing required fields" }
  }

  const res = await serverApi.createTicket(formData)
  if (!res.success) {
    return { error: res.error || "Failed to submit ticket" }
  }

  return { success: true }
}

export async function resolveTicket(ticketId: string) {
  const res = await serverApi.resolveTicket(ticketId)
  if (!res.success) {
    return { error: res.error || "Failed to resolve ticket" }
  }

  return { success: true }
}

export async function deleteTicket(ticketId: string, _imageUrl?: string | null) {
  const res = await serverApi.deleteTicket(ticketId)
  if (!res.success) {
    return { error: res.error || "Failed to delete ticket" }
  }

  return { success: true }
}

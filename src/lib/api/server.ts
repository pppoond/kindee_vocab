import { cookies } from "next/headers"
import type { APIEnvelope, AuthUser, StoryItem } from "./client"

const SERVER_API_BASE_URL =
  process.env.API_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  "http://localhost:8080/api/v1"

async function buildCookieHeader(): Promise<string> {
  const cookieStore = await cookies()
  return cookieStore
    .getAll()
    .map((c) => `${c.name}=${c.value}`)
    .join("; ")
}

async function serverRequest<T>(
  path: string,
  options: RequestInit = {},
  includeAuthCookies = true
): Promise<APIEnvelope<T>> {
  const isFormData =
    typeof FormData !== "undefined" && options.body instanceof FormData

  const headers: Record<string, string> = {
    ...(isFormData ? {} : { "Content-Type": "application/json" }),
    ...(options.headers as Record<string, string>),
  }

  if (includeAuthCookies) {
    const cookieHeader = await buildCookieHeader()
    if (cookieHeader) {
      headers["Cookie"] = cookieHeader
    }
  }

  const maxAttempts = !includeAuthCookies && (!options.method || options.method === "GET") ? 2 : 1

  for (let attempt = 1; attempt <= maxAttempts; attempt++) {
    try {
      const res = await fetch(`${SERVER_API_BASE_URL}${path}`, {
        ...options,
        headers,
        cache: options.cache ?? "no-store",
        signal: options.signal ?? AbortSignal.timeout(12000),
      })

      const json: APIEnvelope<T> = await res.json().catch(() => ({
        success: false,
        error: `HTTP ${res.status}`,
      }))

      if (!res.ok || !json.success) {
        if (attempt < maxAttempts && res.status >= 500) {
          await new Promise((r) => setTimeout(r, 300))
          continue
        }
        return {
          success: false,
          error: json.error || `Request failed with status ${res.status}`,
        }
      }

      return json
    } catch (err: any) {
      if (attempt < maxAttempts) {
        await new Promise((r) => setTimeout(r, 300))
        continue
      }
      return {
        success: false,
        error: err?.message || "Failed to reach API server",
      }
    }
  }

  return { success: false, error: "Failed to reach API server" }
}

export const serverApi = {
  baseURL: SERVER_API_BASE_URL,

  getMe: () => serverRequest<AuthUser>("/auth/me"),

  getPublicTags: () =>
    serverRequest<{ name: string }[]>("/public/tags", {}, false),

  getPublicWords: (category: string) =>
    serverRequest<any[]>(
      `/public/words?category=${encodeURIComponent(category)}`,
      {},
      false
    ),

  // Public Stories
  getPublishedStories: (params?: { category?: string; level?: string }) => {
    const qs = new URLSearchParams()
    if (params?.category) qs.set("category", params.category)
    if (params?.level) qs.set("level", params.level)
    const query = qs.toString()
    return serverRequest<StoryItem[]>(
      `/stories${query ? `?${query}` : ""}`,
      {},
      false
    )
  },

  getStoryBySlug: (slug: string) =>
    serverRequest<StoryItem>(
      `/stories/${encodeURIComponent(slug)}`,
      {},
      false
    ),

  // Admin
  getAdminBlogs: () => serverRequest<any[]>("/admin/blogs"),

  getAdminStories: () => serverRequest<StoryItem[]>("/admin/stories"),

  getAdminTickets: () => serverRequest<any[]>("/admin/tickets"),

  // Tickets
  createTicket: (formData: FormData) =>
    serverRequest<any>("/tickets", {
      method: "POST",
      body: formData,
    }),

  resolveTicket: (ticketId: string) =>
    serverRequest<{ resolved: boolean }>(`/admin/tickets/${ticketId}/resolve`, {
      method: "PATCH",
    }),

  deleteTicket: (ticketId: string) =>
    serverRequest<{ deleted: boolean }>(`/admin/tickets/${ticketId}`, {
      method: "DELETE",
    }),
}

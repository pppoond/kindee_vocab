const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "/api/v1"

export type APIEnvelope<T> = {
  success: boolean
  data?: T
  error?: string
  meta?: {
    total?: number
    page?: number
    page_size?: number
  }
}

export type AuthUser = {
  id: string
  email: string
  role: string
  word_sort_order: string
}

export type AvatarOption = {
  id: string
  name: string
  image: string
  required_level: number
  unlocked: boolean
}

export type UserProfile = {
  user_id: string
  display_name: string
  avatar_id: string
  show_on_leaderboard: boolean
  xp: number
  level: number
  current_level_xp: number
  next_level_xp: number
  current_streak: number
  longest_streak: number
  avatars: AvatarOption[]
}

export type LeaderboardEntry = {
  rank: number
  user_id: string
  display_name: string
  avatar_id: string
  weekly_correct: number
  weekly_games: number
  xp: number
  level: number
  current_streak: number
}

export type WordLookupResult = {
  word: string
  queried: string
  type: string
  meaning: string
  example: string
  cefr_level?: string
  source: "word_bank" | "translate" | "not_found"
}

export type StoryVocabHighlight = {
  word: string
  type: string
  meaning: string
  example: string
}

export type StoryItem = {
  id: string
  slug: string
  title: string
  title_th: string
  summary: string
  summary_th: string
  content: string
  content_th: string
  level: string
  category: string
  reading_time_minutes: number
  vocab_highlights: StoryVocabHighlight[]
  is_published: boolean
  created_at: string
  updated_at: string
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<APIEnvelope<T>> {
  const isFormData =
    typeof FormData !== "undefined" && options.body instanceof FormData

  const headers: Record<string, string> = {
    ...(isFormData ? {} : { "Content-Type": "application/json" }),
    ...(options.headers as Record<string, string>),
  }

  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
    credentials: "include",
  })

  const json: APIEnvelope<T> = await res.json().catch(() => ({
    success: false,
    error: `HTTP ${res.status}`,
  }))

  if (!res.ok || !json.success) {
    return {
      success: false,
      error: json.error || `Request failed with status ${res.status}`,
    }
  }

  return json
}

export const apiClient = {
  baseURL: API_BASE_URL,

  // Auth
  login: (email: string, password: string) =>
    request<{ user: AuthUser; access_token: string }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  register: (email: string, password: string) =>
    request<{ user: AuthUser }>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  logout: () =>
    request<{ logged_out: boolean }>("/auth/logout", {
      method: "POST",
    }),

  forgotPassword: (email: string, redirectTo: string) =>
    request<{ sent: boolean }>("/auth/forgot-password", {
      method: "POST",
      body: JSON.stringify({ email, redirect_to: redirectTo }),
    }),

  updatePassword: (password: string, accessToken?: string) =>
    request<{ updated: boolean }>("/auth/password", {
      method: "PUT",
      body: JSON.stringify({ password, access_token: accessToken }),
    }),

  getMe: () => request<AuthUser>("/auth/me"),

  // Vocabularies
  getVocabularies: (params: {
    page?: number
    page_size?: number
    search?: string
    type?: string
    memorized?: string
    sort?: string
  }) => {
    const qs = new URLSearchParams()
    if (params.page) qs.set("page", String(params.page))
    if (params.page_size) qs.set("page_size", String(params.page_size))
    if (params.search) qs.set("search", params.search)
    if (params.type) qs.set("type", params.type)
    if (params.memorized) qs.set("memorized", params.memorized)
    if (params.sort) qs.set("sort", params.sort)
    return request<any[]>(`/vocabularies?${qs.toString()}`)
  },

  getAllVocabularies: (params?: {
    search?: string
    type?: string
    memorized?: string
    sort?: string
    has_v2_v3?: boolean
  }) => {
    const qs = new URLSearchParams()
    if (params?.search) qs.set("search", params.search)
    if (params?.type) qs.set("type", params.type)
    if (params?.memorized) qs.set("memorized", params.memorized)
    if (params?.sort) qs.set("sort", params.sort)
    if (params?.has_v2_v3) qs.set("has_v2_v3", "true")
    const query = qs.toString()
    return request<any[]>(`/vocabularies/all${query ? `?${query}` : ""}`)
  },

  createVocabulary: (payload: {
    word: string
    type?: string
    meaning: string
    v2?: string
    v3?: string
    example?: string
    cefr_level?: string
  }) =>
    request<any>("/vocabularies", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  updateVocabulary: (
    id: string,
    payload: {
      word: string
      type?: string
      meaning: string
      v2?: string
      v3?: string
      example?: string
    }
  ) =>
    request<any>(`/vocabularies/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),

  updateVocabularyMemorized: (id: string, memorized: boolean) =>
    request<{ id: string; memorized: boolean }>(`/vocabularies/${id}/memorized`, {
      method: "PATCH",
      body: JSON.stringify({ memorized }),
    }),

  deleteVocabulary: (id: string) =>
    request<{ deleted: boolean }>(`/vocabularies/${id}`, {
      method: "DELETE",
    }),

  bulkCreateVocabularies: (
    words: {
      word: string
      type?: string
      meaning: string
      v2?: string
      v3?: string
      example?: string
      cefr_level?: string
    }[]
  ) =>
    request<{ added: number; skipped: number }>("/vocabularies/bulk", {
      method: "POST",
      body: JSON.stringify({ words }),
    }),

  getWeakVocabularies: (limit = 30) =>
    request<any[]>(`/vocabularies/weak?limit=${limit}`),

  reviewVocabulary: (id: string, correct: boolean) =>
    request<any>(`/vocabularies/${id}/review`, {
      method: "POST",
      body: JSON.stringify({ correct }),
    }),

  // Profile & Leaderboard
  getProfile: () => request<UserProfile>("/profile"),

  updateProfile: (payload: {
    display_name: string
    avatar_id: string
    show_on_leaderboard: boolean
  }) =>
    request<UserProfile>("/profile", {
      method: "PUT",
      body: JSON.stringify(payload),
    }),

  getLeaderboard: (limit = 20) =>
    request<LeaderboardEntry[]>(`/leaderboard?limit=${limit}`),

  // Game Sessions
  getDailyStats: (sinceISO: string) =>
    request<{
      gamesPlayed: number
      bestLevel: number
      correctCount: number
      wrongCount: number
    }>(`/game-sessions/daily-stats?since=${encodeURIComponent(sinceISO)}`),

  createGameSession: (payload: {
    mode: string
    level: number
    result: string
    correct_count: number
    wrong_count: number
    wrong_words: any[]
  }) =>
    request<any>("/game-sessions", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  updateGameSession: (
    id: string,
    payload: {
      level: number
      result: string
      correct_count: number
      wrong_count: number
      wrong_words: any[]
    }
  ) =>
    request<{ updated: boolean }>(`/game-sessions/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),

  // User Settings
  getUserSettings: () =>
    request<{ role: string; word_sort_order: string }>("/user-settings"),

  updateSortOrder: (wordSortOrder: string) =>
    request<{ word_sort_order: string }>("/user-settings", {
      method: "PUT",
      body: JSON.stringify({ word_sort_order: wordSortOrder }),
    }),

  // Public Word Bank & Tags
  getPublicTags: () => request<{ name: string }[]>("/public/tags"),

  getPublicWords: (params?: {
    category?: string
    has_v2_v3?: boolean
    cefr_level?: string
    limit?: number
  }) => {
    const qs = new URLSearchParams()
    if (params?.category) qs.set("category", params.category)
    if (params?.has_v2_v3) qs.set("has_v2_v3", "true")
    if (params?.cefr_level) qs.set("cefr_level", params.cefr_level)
    if (params?.limit) qs.set("limit", String(params.limit))
    const query = qs.toString()
    return request<any[]>(`/public/words${query ? `?${query}` : ""}`)
  },

  lookupWord: (word: string) =>
    request<WordLookupResult>(
      `/public/lookup?word=${encodeURIComponent(word)}`
    ),

  // Blogs
  getPublishedBlogs: () => request<any[]>("/blogs"),

  createBlog: (payload: any) =>
    request<any>("/admin/blogs", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  updateBlog: (id: string, payload: any) =>
    request<any>(`/admin/blogs/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),

  deleteBlog: (id: string) =>
    request<{ deleted: boolean }>(`/admin/blogs/${id}`, {
      method: "DELETE",
    }),

  // Stories
  getPublishedStories: (params?: { category?: string; level?: string }) => {
    const qs = new URLSearchParams()
    if (params?.category) qs.set("category", params.category)
    if (params?.level) qs.set("level", params.level)
    const query = qs.toString()
    return request<StoryItem[]>(`/stories${query ? `?${query}` : ""}`)
  },

  getStoryBySlug: (slug: string) =>
    request<StoryItem>(`/stories/${encodeURIComponent(slug)}`),

  createStory: (payload: {
    slug?: string
    title: string
    title_th: string
    summary: string
    summary_th: string
    content: string
    content_th: string
    level: string
    category: string
    reading_time_minutes: number
    vocab_highlights: StoryVocabHighlight[]
    is_published?: boolean
  }) =>
    request<StoryItem>("/admin/stories", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  updateStory: (
    id: string,
    payload: Partial<{
      slug: string
      title: string
      title_th: string
      summary: string
      summary_th: string
      content: string
      content_th: string
      level: string
      category: string
      reading_time_minutes: number
      vocab_highlights: StoryVocabHighlight[]
      is_published: boolean
    }>
  ) =>
    request<StoryItem>(`/admin/stories/${id}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    }),

  deleteStory: (id: string) =>
    request<{ deleted: boolean }>(`/admin/stories/${id}`, {
      method: "DELETE",
    }),

  // Banners & System Settings
  getBanners: (position: string) =>
    request<any[]>(`/banners?position=${encodeURIComponent(position)}`),

  getSystemSettings: () => request<Record<string, string>>("/system-settings"),

  // Upload
  uploadImage: (file: File, folder: "blogs" | "tickets" = "blogs") => {
    const fd = new FormData()
    fd.append("file", file)
    fd.append("folder", folder)
    return request<{ url: string }>("/upload", {
      method: "POST",
      body: fd,
    })
  },

  // PWA Web Push Notifications
  getVapidPublicKey: () =>
    request<{ public_key: string; enabled: boolean }>("/push/vapid-public-key"),

  getPushStatus: () =>
    request<{
      enabled: boolean
      subscribed: boolean
      device_count: number
      reminder_hour: number
    }>("/push/status"),

  subscribePush: (payload: {
    endpoint: string
    p256dh: string
    auth: string
    user_agent?: string
  }) =>
    request<{ subscribed: boolean }>("/push/subscribe", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  unsubscribePush: (endpoint: string) =>
    request<{ subscribed: boolean }>("/push/unsubscribe", {
      method: "POST",
      body: JSON.stringify({ endpoint }),
    }),

  sendTestPush: () =>
    request<{ sent: number }>("/push/test", {
      method: "POST",
    }),
}

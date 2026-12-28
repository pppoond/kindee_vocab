import { NextResponse, type NextRequest } from "next/server"

const SERVER_API_BASE_URL =
  process.env.API_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  "http://localhost:8080/api/v1"

function isPublicPath(pathname: string): boolean {
  if (pathname === "/") return true
  if (pathname.startsWith("/login")) return true
  if (pathname.startsWith("/register")) return true
  if (pathname.startsWith("/auth")) return true
  if (pathname.startsWith("/donate")) return true
  if (pathname.startsWith("/learn")) return true
  if (pathname.startsWith("/stories")) return true
  if (pathname.startsWith("/leaderboard")) return true
  if (pathname === "/games") return true
  if (pathname.startsWith("/games/oxford3000")) return true
  if (pathname.startsWith("/games/public-verb-writing")) return true
  if (pathname.startsWith("/games/listening")) return true
  if (pathname.startsWith("/games/fill-blank")) return true
  if (pathname.startsWith("/googlee9b399be387fb935.html")) return true
  if (pathname.startsWith("/sitemap.xml")) return true
  if (pathname.startsWith("/robots.txt")) return true
  if (pathname.startsWith("/BingSiteAuth.xml")) return true
  if (pathname === "/sw.js" || pathname.startsWith("/workbox-") || pathname.startsWith("/worker-")) return true
  if (pathname === "/manifest.webmanifest") return true
  if (pathname.startsWith("/api/")) return true
  return false
}

export async function updateSession(request: NextRequest) {
  const response = NextResponse.next({ request })

  // Skip auth check on public routes when no session cookies exist (including legacy @supabase/ssr cookies)
  const accessToken = request.cookies.get("access_token")?.value
  const refreshToken = request.cookies.get("refresh_token")?.value
  const hasLegacySupabaseCookie = request.cookies
    .getAll()
    .some((c) => c.name.startsWith("sb-") && c.name.includes("-auth-token"))
  const publicRoute = isPublicPath(request.nextUrl.pathname)

  if (!accessToken && !refreshToken && !hasLegacySupabaseCookie) {
    if (!publicRoute) {
      const url = request.nextUrl.clone()
      url.pathname = "/login"
      return NextResponse.redirect(url)
    }
    return response
  }

  let isAuthenticated = false

  try {
    const cookieHeader = request.cookies
      .getAll()
      .map((c) => `${c.name}=${c.value}`)
      .join("; ")

    const res = await fetch(`${SERVER_API_BASE_URL}/auth/me`, {
      method: "GET",
      headers: {
        Cookie: cookieHeader,
      },
      cache: "no-store",
    })

    // Forward any refreshed Set-Cookie headers from Go backend
    const setCookieHeader = res.headers.getSetCookie?.() || []
    for (const cookieStr of setCookieHeader) {
      response.headers.append("Set-Cookie", cookieStr)
    }

    isAuthenticated = res.ok
  } catch (err) {
    console.error("Auth middleware check failed:", err)
    isAuthenticated = false
  }

  if (!isAuthenticated && !publicRoute) {
    const url = request.nextUrl.clone()
    url.pathname = "/login"
    return NextResponse.redirect(url)
  }

  return response
}

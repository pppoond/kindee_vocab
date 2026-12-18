import { NextResponse } from 'next/server'

const SERVER_API_BASE_URL =
  process.env.API_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  'http://localhost:8080/api/v1'

export async function GET(request: Request) {
  const { searchParams, origin } = new URL(request.url)
  const code = searchParams.get('code')
  const next = searchParams.get('next') ?? '/'

  if (code) {
    try {
      const res = await fetch(`${SERVER_API_BASE_URL}/auth/exchange-code`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ code }),
        cache: 'no-store',
      })

      if (res.ok) {
        const redirectResponse = NextResponse.redirect(`${origin}${next}`)
        const setCookies = res.headers.getSetCookie?.() || []
        for (const cookieStr of setCookies) {
          redirectResponse.headers.append('Set-Cookie', cookieStr)
        }
        return redirectResponse
      }
    } catch (err) {
      console.error('Auth callback exchange failed:', err)
    }
  }

  return NextResponse.redirect(`${origin}/login?error=auth_callback_error`)
}

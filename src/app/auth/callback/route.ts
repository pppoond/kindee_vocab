import { NextResponse } from 'next/server'

const SERVER_API_BASE_URL =
  process.env.API_URL ||
  process.env.NEXT_PUBLIC_API_URL ||
  'http://localhost:8080/api/v1'

export async function GET(request: Request) {
  const { searchParams, origin } = new URL(request.url)
  const code = searchParams.get('code')
  const tokenHash = searchParams.get('token_hash')
  const type = searchParams.get('type')
  const next = searchParams.get('next') ?? '/'

  try {
    let res: Response | null = null

    if (tokenHash && type === 'recovery') {
      res = await fetch(`${SERVER_API_BASE_URL}/auth/verify-recovery`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ token_hash: tokenHash }),
        cache: 'no-store',
      })
    } else if (code) {
      res = await fetch(`${SERVER_API_BASE_URL}/auth/exchange-code`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ code }),
        cache: 'no-store',
      })
    }

    if (res && res.ok) {
      const redirectResponse = NextResponse.redirect(`${origin}${next}`)
      const setCookies = res.headers.getSetCookie?.() || []
      for (const cookieStr of setCookies) {
        redirectResponse.headers.append('Set-Cookie', cookieStr)
      }
      return redirectResponse
    }
  } catch (err) {
    console.error('Auth callback verification failed:', err)
  }

  return NextResponse.redirect(`${origin}/login?error=auth_callback_error`)
}

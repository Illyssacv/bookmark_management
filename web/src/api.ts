// Empty = same origin (Vite proxy in dev). Set VITE_API_URL when the API lives elsewhere.
const API_URL: string = import.meta.env.VITE_API_URL ?? ''

const CODE_RE = /^[a-zA-Z0-9]{7}$/

export async function shorten(url: string, ttl: number): Promise<string> {
  let res: Response
  try {
    res = await fetch(`${API_URL}/v1/links/shorten`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url, ttl }),
    })
  } catch {
    throw new Error('Không kết nối được server.')
  }
  if (res.status === 400) throw new Error('URL không hợp lệ. Chỉ nhận link bắt đầu bằng http:// hoặc https://')
  if (res.status === 429) throw new Error('Bạn thao tác quá nhanh, chờ một chút rồi thử lại.')
  if (!res.ok) throw new Error('Server đang lỗi, thử lại sau.')
  const data: { short_url: string } = await res.json()
  return data.short_url
}

export function redirectUrl(code: string): string {
  return `${API_URL || window.location.origin}/v1/links/redirect/${code}`
}

// Accepts a bare code or a full short link; returns the code, or null if invalid.
export function parseCode(input: string): string | null {
  const code = input.trim().replace(/\/+$/, '').split('/').pop() ?? ''
  return CODE_RE.test(code) ? code : null
}

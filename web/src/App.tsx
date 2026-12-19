import { useState, type FormEvent } from 'react'
import { parseCode, redirectUrl, shorten } from './api'

const TTL_OPTIONS = [
  { label: '1 giờ', value: 3600 },
  { label: '1 ngày', value: 86400 },
  { label: '7 ngày', value: 604800 },
  { label: '30 ngày', value: 2592000 },
  { label: '1 năm', value: 31536000 },
]

function ShortenForm() {
  const [url, setUrl] = useState('')
  const [ttl, setTtl] = useState(604800)
  const [link, setLink] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [copied, setCopied] = useState(false)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    setLink('')
    setCopied(false)
    setLoading(true)
    try {
      setLink(redirectUrl(await shorten(url.trim(), ttl)))
    } catch (err) {
      setError((err as Error).message)
    } finally {
      setLoading(false)
    }
  }

  async function copy() {
    await navigator.clipboard.writeText(link)
    setCopied(true)
  }

  return (
    <section className="card">
      <h2>Rút gọn link</h2>
      <form onSubmit={onSubmit}>
        <label htmlFor="url">Link gốc</label>
        <input
          id="url"
          type="url"
          required
          placeholder="https://example.com/bai-viet-rat-dai"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
        />
        <label htmlFor="ttl">Hết hạn sau</label>
        <div className="row">
          <select id="ttl" value={ttl} onChange={(e) => setTtl(Number(e.target.value))}>
            {TTL_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
          <button type="submit" disabled={loading}>
            {loading ? 'Đang tạo…' : 'Rút gọn'}
          </button>
        </div>
      </form>

      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}

      {link && (
        <div className="result" aria-live="polite">
          <a href={link} target="_blank" rel="noreferrer">
            {link}
          </a>
          <button type="button" className="secondary" onClick={copy}>
            {copied ? 'Đã copy' : 'Copy'}
          </button>
        </div>
      )}
    </section>
  )
}

function RedirectForm() {
  const [input, setInput] = useState('')
  const [error, setError] = useState('')

  function onSubmit(e: FormEvent) {
    e.preventDefault()
    const code = parseCode(input)
    if (!code) {
      setError('Code phải gồm đúng 7 chữ cái hoặc chữ số.')
      return
    }
    setError('')
    window.location.href = redirectUrl(code)
  }

  return (
    <section className="card">
      <h2>Mở link rút gọn</h2>
      <form onSubmit={onSubmit}>
        <label htmlFor="code">Code hoặc link rút gọn</label>
        <div className="row">
          <input
            id="code"
            required
            placeholder="aB3dE9x"
            value={input}
            onChange={(e) => setInput(e.target.value)}
          />
          <button type="submit">Mở</button>
        </div>
      </form>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </section>
  )
}

export default function App() {
  return (
    <main>
      <h1>Bookmark · Rút gọn link</h1>
      <ShortenForm />
      <RedirectForm />
    </main>
  )
}

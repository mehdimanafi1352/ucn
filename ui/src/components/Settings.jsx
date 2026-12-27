import React, { useState, useEffect } from 'react'
import { getBase, setBase, api } from '../api.js'

export default function Settings({ onSaved }) {
  const [url, setUrl] = useState(getBase())
  const [msg, setMsg] = useState(null)
  const [err, setErr] = useState(null)
  const [theme, setTheme] = useState(localStorage.getItem('ucn_theme') || 'dark')
  const [health, setHealth] = useState(null)

  useEffect(() => {
    api.health().then(setHealth).catch(() => setHealth(null))
  }, [])

  async function save() {
    setMsg(null); setErr(null)
    setBase(url.trim())
    try {
      await api.status()
      setMsg('اتصال موفق بود ✓')
      onSaved?.()
    } catch (e) { setErr('اتصال ناموفق: ' + e.message) }
  }

  function toggleTheme() {
    const next = theme === 'dark' ? 'light' : 'dark'
    setTheme(next)
    localStorage.setItem('ucn_theme', next)
    document.documentElement.setAttribute('data-theme', next)
  }

  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header"><h3 className="card-title">⚙️ تنظیمات</h3></div>
        <label className="label">آدرس RPC</label>
        <input className="input mono" value={url} onChange={e => setUrl(e.target.value)} />
        <div className="row" style={{ marginTop: 12 }}>
          <button className="btn btn-primary" onClick={save}>💾 ذخیره و تست</button>
          <button className="btn" onClick={() => setUrl('http://127.0.0.1:8545')}>تست‌نت (8545)</button>
          <button className="btn" onClick={() => setUrl('http://127.0.0.1:8546')}>مین‌نت (8546)</button>
        </div>
        {msg && <div className="pill ok" style={{ marginTop: 12 }}>{msg}</div>}
        {err && <div className="pill bad" style={{ marginTop: 12 }}>{err}</div>}
      </div>

      <div className="glass card">
        <div className="card-header"><h3 className="card-title">🎨 تم</h3></div>
        <p className="muted" style={{ marginBottom: 12 }}>تم فعلی: {theme === 'dark' ? 'تاریک' : 'روشن'}</p>
        <button className="btn" onClick={toggleTheme}>{theme === 'dark' ? '☀️ روشن کردن' : '🌙 تاریک کردن'}</button>
      </div>

      <div className="glass card">
        <div className="card-header"><h3 className="card-title">📊 وضعیت شبکه</h3></div>
        {health ? (
          <div className="col">
            <div><span className="muted">ارتفاع: </span>{health.height ?? '—'}</div>
            <div><span className="muted">Mempool: </span>{health.mempool ?? '—'}</div>
            <div><span className="muted">Dim: </span>{health.dim ?? '—'}</div>
            <div><span className="muted">Difficulty: </span>{health.difficultyBits ?? '—'}</div>
            <div><span className="muted">PeerID: </span></div>
            <div className="hash" style={{ width: '100%' }}><span className="val">{health.peerID || '—'}</span></div>
          </div>
        ) : (
          <div className="pill bad">اتصال ندی</div>
        )}
      </div>
    </div>
  )
}

import React, { useEffect, useState } from 'react'
import { getBase, setBase, api } from '../api.js'

const ACCENTS = [
  { name: 'فیروزه‌ای', value: '#36d6b0' },
  { name: 'آبی', value: '#6c9cff' },
  { name: 'بنفش', value: '#a78bfa' },
  { name: 'کهربایی', value: '#f3b64d' },
  { name: 'صورتی', value: '#ef7cae' },
]

export default function Settings({ onSaved, theme, setTheme, accent, setAccent, density, setDensity }) {
  const [url, setUrl] = useState(getBase())
  const [msg, setMsg] = useState(null)
  const [err, setErr] = useState(null)
  const [health, setHealth] = useState(null)

  useEffect(() => { api.health().then(setHealth).catch(() => setHealth(null)) }, [])

  async function save() {
    setMsg(null); setErr(null)
    setBase(url.trim())
    try {
      const nodeStatus = await api.status()
      setHealth(nodeStatus)
      setMsg('اتصال موفق بود')
      onSaved?.()
    } catch (e) { setErr('اتصال ناموفق: ' + e.message) }
  }

  function chooseAccent(value) {
    setAccent(value)
    localStorage.setItem('ucn_accent', value)
    document.documentElement.style.setProperty('--accent', value)
  }

  function chooseDensity(value) {
    setDensity(value)
    localStorage.setItem('ucn_density', value)
    document.documentElement.dataset.density = value
  }

  function toggleTheme() { setTheme(theme === 'dark' ? 'light' : 'dark') }

  return (
    <div className="settings-page">
      <header className="dash-header"><div><div className="section-eyebrow">PREFERENCES / NODE</div><h1>تنظیمات و شخصی‌سازی</h1><p className="muted">ظاهر رابط و اتصال به نود را مدیریت کنید.</p></div></header>
      <div className="settings-grid">
        <section className="glass card settings-card">
          <div className="card-header"><h3 className="card-title">ظاهر رابط</h3></div>
          <label className="label">پوسته</label>
          <div className="row">
            <button className={`btn ${theme === 'dark' ? 'btn-primary' : ''}`} onClick={() => setTheme('dark')}>تاریک</button>
            <button className={`btn ${theme === 'light' ? 'btn-primary' : ''}`} onClick={() => setTheme('light')}>روشن</button>
          </div>
          <label className="label settings-label">رنگ تأکیدی</label>
          <div className="accent-options">
            {ACCENTS.map(c => <button key={c.value} type="button" title={c.name} aria-label={c.name} className={`accent-swatch ${accent === c.value ? 'selected' : ''}`} style={{ '--swatch': c.value }} onClick={() => chooseAccent(c.value)} />)}
            <input aria-label="رنگ سفارشی" type="color" value={accent} onChange={e => chooseAccent(e.target.value)} />
          </div>
          <label className="label settings-label">تراکم نمایش</label>
          <div className="row">
            <button className={`btn ${density === 'compact' ? 'btn-primary' : ''}`} onClick={() => chooseDensity('compact')}>فشرده</button>
            <button className={`btn ${density === 'comfortable' ? 'btn-primary' : ''}`} onClick={() => chooseDensity('comfortable')}>استاندارد</button>
          </div>
        </section>
        <section className="glass card settings-card">
          <div className="card-header"><h3 className="card-title">اتصال شبکه</h3></div>
          <label className="label">آدرس RPC</label>
          <input className="input mono" value={url} onChange={e => setUrl(e.target.value)} />
          <div className="row settings-actions">
            <button className="btn btn-primary" onClick={save}>ذخیره و آزمایش اتصال</button>
            <button className="btn" onClick={() => setUrl('http://127.0.0.1:8545')}>تست‌نت</button>
            <button className="btn" onClick={() => setUrl('http://127.0.0.1:8546')}>مین‌نت</button>
          </div>
          {msg && <div className="pill ok settings-feedback">{msg}</div>}
          {err && <div className="pill bad settings-feedback">{err}</div>}
          <p className="muted settings-note">تغییر RPC فقط تنظیم اتصال رابط را عوض می‌کند؛ شبکهٔ بلاکچین یا تنظیمات اجماع تغییر نمی‌کند.</p>
        </section>
        <section className="glass card settings-card settings-network">
          <div className="card-header"><h3 className="card-title">وضعیت نود</h3></div>
          {health ? <dl className="kv">
            <dt>Chain ID</dt><dd>{health.chain_id || '—'}</dd>
            <dt>ارتفاع</dt><dd>{health.height ?? '—'}</dd>
            <dt>Mempool</dt><dd>{health.mempool ?? '—'}</dd>
            <dt>Dim</dt><dd>{health.dim ?? '—'}</dd>
            <dt>Difficulty</dt><dd>{health.difficultyBits ?? '—'}</dd>
            <dt>Peer ID</dt><dd className="break-value">{health.peerID || '—'}</dd>
          </dl> : <div className="pill bad">وضعیت نود دریافت نشد</div>}
        </section>
      </div>
    </div>
  )
}

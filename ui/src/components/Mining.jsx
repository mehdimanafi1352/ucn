import React, { useCallback, useEffect, useState } from 'react'
import { api } from '../api.js'

export default function Mining({ status, onRefresh }) {
  const [mining, setMining] = useState(false)
  const [dim, setDim] = useState(Number(status?.dim) || 128)
  const [pubkey, setPubkey] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [lastCheck, setLastCheck] = useState(null)

  const refresh = useCallback(async () => {
    try {
      const s = await api.mineStatus()
      setMining(Boolean(s.running))
      setLastCheck(new Date())
    } catch (e) {
      setError('وضعیت ماین قابل دریافت نیست: ' + e.message)
    }
  }, [])

  useEffect(() => {
    refresh()
    const timer = setInterval(refresh, 2500)
    return () => clearInterval(timer)
  }, [refresh])

  async function start() {
    setBusy(true); setError(''); setMessage('')
    try {
      const proof = await api.walletProof()
      if (!proof?.pubkey) throw new Error('کلید عمومی کیف پول دریافت نشد؛ ابتدا کیف پول را باز کنید.')
      setPubkey(proof.pubkey)
      await api.mineStart(proof.pubkey, Number(dim) || 0)
      setMessage('فرمان شروع استخراج به نود ارسال شد.')
      await refresh()
      onRefresh?.()
    } catch (e) { setError(e.message) }
    finally { setBusy(false) }
  }

  async function stop() {
    setBusy(true); setError(''); setMessage('')
    try {
      await api.mineStop()
      setMessage('فرمان توقف استخراج ارسال شد.')
      await refresh()
      onRefresh?.()
    } catch (e) { setError(e.message) }
    finally { setBusy(false) }
  }

  return (
    <div className="mining-page">
      <section className="mining-hero">
        <div className="mining-hero-copy">
          <div className="mining-eyebrow">UCN NETWORK / COMPUTE NODE</div>
          <h1>مرکز استخراج UCN</h1>
          <p>مدیریت استخراج بلوک و محاسبات شبکه از طریق نود محلی</p>
          <div className="mining-status">
            <span className={`mining-indicator ${mining ? 'running' : ''}`} />
            <strong>{mining ? 'استخراج فعال است' : 'استخراج متوقف است'}</strong>
            <small>{lastCheck ? 'به‌روزرسانی: ' + lastCheck.toLocaleTimeString() : 'در انتظار وضعیت نود'}</small>
          </div>
        </div>
        <div className="mining-emblem" aria-hidden="true"><span>⛏</span><i>UCN</i></div>
      </section>

      <div className="mining-stats">
        <article className="mining-stat"><span>ارتفاع شبکه</span><b>#{status?.height ?? '—'}</b><small>آخرین بلوک ثبت‌شده</small></article>
        <article className="mining-stat"><span>سختی شبکه</span><b>{status?.difficultyBits ?? '—'} <small>bits</small></b><small>Difficulty target</small></article>
        <article className="mining-stat"><span>تراکنش‌های منتظر</span><b>{status?.mempool ?? '—'}</b><small>Mempool</small></article>
        <article className="mining-stat"><span>ابعاد محاسبه</span><b>{status?.dim ?? dim}</b><small>Matrix dimension</small></article>
      </div>

      <div className="mining-columns">
        <section className="glass card mining-control">
          <div className="mining-section-title"><div><span>CONTROL CENTER</span><h2>کنترل استخراج</h2></div><span className={`pill ${mining ? 'ok' : 'bad'}`}>{mining ? 'RUNNING' : 'STOPPED'}</span></div>
          <label className="label" htmlFor="mine-dim">ابعاد محاسبه (Dim)</label>
          <input id="mine-dim" className="input" type="number" min="1" max="4096" step="1" value={dim} onChange={e => setDim(e.target.value)} disabled={mining || busy} />
          <p className="muted mining-help">در صورت خالی بودن مقدار یا خارج بودن از محدوده مجاز، نود مقدار پیش‌فرض و محدودیت‌های تنظیم‌شده شبکه را اعمال می‌کند.</p>
          <div className="mining-actions">
            <button className="btn btn-primary mining-action" onClick={start} disabled={busy || mining}>{busy ? 'در حال ارسال...' : '▶ شروع استخراج'}</button>
            <button className="btn btn-danger mining-action" onClick={stop} disabled={busy || !mining}>{busy ? 'در حال ارسال...' : '■ توقف استخراج'}</button>
          </div>
          {message && <div className="pill ok mining-message">{message}</div>}
          {error && <div className="pill bad mining-message">{error}</div>}
        </section>

        <section className="glass card mining-info">
          <div className="mining-section-title"><div><span>REWARD IDENTITY</span><h2>هویت پاداش</h2></div><span className="mining-lock">محلی</span></div>
          <p>پاداش بلوک به کلید عمومی کیف پول بارگذاری‌شده تعلق می‌گیرد. برای شروع استخراج، ابتدا کیف پول را در بخش «کیف پول» باز کنید.</p>
          <div className="mining-key">{pubkey ? pubkey.slice(0, 18) + '…' + pubkey.slice(-12) : 'پس از دریافت کلید عمومی نمایش داده می‌شود'}</div>
          <div className="mining-note"><b>نکته امنیتی</b><span>کلید خصوصی از کیف پول خارج نمی‌شود؛ نود فقط کلید عمومی را برای آدرس دریافت پاداش استفاده می‌کند.</span></div>
        </section>
      </div>
    </div>
  )
}

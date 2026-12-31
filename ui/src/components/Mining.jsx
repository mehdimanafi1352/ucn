import React, { useCallback, useEffect, useState } from 'react'
import { api, fmtAmount } from '../api.js'

export default function Mining({ status, onRefresh }) {
  const [mining, setMining] = useState(false)
  const [waitingForWork, setWaitingForWork] = useState(false)
  const [pendingTasks, setPendingTasks] = useState(0)
  const [pendingTransactions, setPendingTransactions] = useState(0)
  const [dim, setDim] = useState(Number(status?.dim) || 128)
  const [pubkey, setPubkey] = useState('')
  const [address, setAddress] = useState('')
  const [rewardAddress, setRewardAddress] = useState('')
  const [balance, setBalance] = useState('0')
  const [walletLoaded, setWalletLoaded] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [lastCheck, setLastCheck] = useState(null)

  const refresh = useCallback(async () => {
    try {
      const s = await api.mineStatus()
      setMining(Boolean(s.running))
      setWaitingForWork(Boolean(s.waiting_for_work))
      setPendingTasks(Number(s.pending_tasks) || 0)
      setPendingTransactions(Number(s.pending_transactions) || 0)
      setPubkey(s.reward_pubkey || '')
      setRewardAddress(s.reward_address || '')
      setLastCheck(new Date())
      setError('')

      try {
        const [a, b] = await Promise.all([api.walletAddress(), api.walletBalance()])
        setAddress(a.address || '')
        setBalance(b.balance || '0')
        setWalletLoaded(true)
      } catch {
        setAddress('')
        setBalance('0')
        setWalletLoaded(false)
      }
    } catch (e) {
      setError('وضعیت استخراج قابل دریافت نیست: ' + e.message)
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
      if (!proof?.pubkey) throw new Error('ابتدا کیف پول را در بخش «کیف پول» باز کنید.')
      setPubkey(proof.pubkey)
      await api.mineStart(proof.pubkey, Number(dim) || 0)
      setMessage('استخراج فعال شد. پاداش به همین کیف پول تعلق می‌گیرد.')
      await refresh()
      onRefresh?.()
    } catch (e) { setError(e.message) }
    finally { setBusy(false) }
  }

  async function stop() {
    setBusy(true); setError(''); setMessage('')
    try {
      await api.mineStop()
      setMessage('استخراج متوقف شد.')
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
          <p>استخراج تک‌نودی با ثبت پاداش مستقیم در کیف پول محلی</p>
          <div className="mining-status">
            <span className={'mining-indicator ' + (mining ? 'running' : '')} />
            <strong>{mining ? (waitingForWork ? 'استخراج فعال؛ در انتظار کار' : 'استخراج فعال است') : 'استخراج متوقف است'}</strong>
            <small>{lastCheck ? 'به‌روزرسانی: ' + lastCheck.toLocaleTimeString() : 'در انتظار وضعیت نود'}</small>
          </div>
        </div>
        <div className="mining-emblem" aria-hidden="true"><span>⛏</span><i>UCN</i></div>
      </section>

      <div className="mining-stats">
        <article className="mining-stat"><span>ارتفاع شبکه</span><b>#{status?.height ?? '—'}</b><small>آخرین بلوک ثبت‌شده</small></article>
        <article className="mining-stat"><span>سختی شبکه</span><b>{status?.difficultyBits ?? '—'} <small>bits</small></b><small>Difficulty target</small></article>
        <article className="mining-stat"><span>وظایف محاسباتی</span><b>{pendingTasks}</b><small>در انتظار پردازش</small></article>
        <article className="mining-stat"><span>تراکنش‌های منتظر</span><b>{pendingTransactions}</b><small>Mempool</small></article>
      </div>

      <div className="mining-columns">
        <section className="glass card mining-control">
          <div className="mining-section-title"><div><span>CONTROL CENTER</span><h2>کنترل استخراج</h2></div><span className={'pill ' + (mining ? 'ok' : 'bad')}>{mining ? 'RUNNING' : 'STOPPED'}</span></div>
          <label className="label" htmlFor="mine-dim">ابعاد محاسبه (Dim)</label>
          <input id="mine-dim" className="input" type="number" min="1" max="4096" step="1" value={dim} onChange={e => setDim(e.target.value)} disabled={mining || busy} />
          <p className="muted mining-help">نود ابعاد را با محدوده مجاز شبکه تطبیق می‌دهد. برای تولید بلوک، باید وظیفه محاسباتی معتبر یا تراکنش در انتظار وجود داشته باشد.</p>
          <div className="mining-actions">
            <button className="btn btn-primary mining-action" onClick={start} disabled={busy || mining || !walletLoaded}>{busy ? 'در حال ارسال...' : '▶ شروع استخراج'}</button>
            <button className="btn btn-danger mining-action" onClick={stop} disabled={busy || !mining}>{busy ? 'در حال ارسال...' : '■ توقف استخراج'}</button>
          </div>
          {!walletLoaded && <div className="pill bad mining-message">ابتدا کیف پول را باز کنید تا مقصد پاداش مشخص شود.</div>}
          {waitingForWork && <div className="pill mining-message">نود آماده است اما کار قابل استخراج ندارد. از بخش «بازار محاسباتی» یک وظیفه معتبر ثبت کنید یا منتظر تراکنش بمانید.</div>}
          {message && <div className="pill ok mining-message">{message}</div>}
          {error && <div className="pill bad mining-message">{error}</div>}
        </section>

        <section className="glass card mining-info">
          <div className="mining-section-title"><div><span>WALLET REWARDS</span><h2>کیف پول و پاداش</h2></div><span className="mining-lock">محلی</span></div>
          <p>پاداش بلوک مستقیماً به آدرس مشتق‌شده از کلید عمومی کیف پول انتخاب‌شده تعلق می‌گیرد و موجودی از دفترکل نود خوانده می‌شود.</p>
          <div className="mining-key">{address || 'کیف پول بارگذاری نشده است'}</div>
          {mining && rewardAddress && address && rewardAddress.toLowerCase() !== address.toLowerCase() && <div className="pill bad mining-message">کیف پول فعلی با مقصد پاداش استخراج یکسان نیست؛ پاداش به آدرس ثبت‌شده هنگام شروع استخراج می‌رود.</div>}
          <div className="mining-reward-balance">
            <span>موجودی UCN</span>
            <strong>{walletLoaded ? fmtAmount(balance) : '—'} UCN</strong>
          </div>
          <div className="mining-note"><b>کلید پاداش</b><span>{pubkey ? pubkey.slice(0, 24) + '…' + pubkey.slice(-16) : 'پس از شروع استخراج نمایش داده می‌شود'}</span></div>
          <div className="mining-note"><b>ذخیره‌سازی</b><span>پاداش در دفترکل پایدار نود ثبت می‌شود؛ با باز کردن مجدد همین فایل کیف پول، موجودی قابل بازیابی است.</span></div>
        </section>
      </div>
    </div>
  )
}

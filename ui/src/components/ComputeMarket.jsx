import React, { useCallback, useEffect, useState } from 'react'
import { api } from '../api.js'

const STATUS = ['در انتظار', 'اختصاص‌یافته', 'تکمیل‌شده', 'تأییدشده', 'ردشده', 'منقضی']
const hex = value => Array.from(new TextEncoder().encode(value), b => b.toString(16).padStart(2, '0')).join('')

export default function ComputeMarket() {
  const [tasks, setTasks] = useState([])
  const [count, setCount] = useState(0)
  const [dim, setDim] = useState('128')
  const [network, setNetwork] = useState(null)
  const [deadline, setDeadline] = useState('3600')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [lastUpdate, setLastUpdate] = useState(null)

  const refresh = useCallback(async () => {
    try {
      const [result, nodeHealth] = await Promise.all([api.taskList(), api.health()])
      setNetwork(nodeHealth?.chain_id || null)
      setTasks(Array.isArray(result.tasks) ? result.tasks : [])
      setCount(Number(result.count ?? result.tasks?.length ?? 0))
      setLastUpdate(new Date())
      setError('')
    } catch (e) { setError('دریافت فهرست وظایف ناموفق بود: ' + e.message) }
  }, [])

  useEffect(() => {
    refresh()
    const timer = setInterval(refresh, 6000)
    return () => clearInterval(timer)
  }, [refresh])

  async function submit() {
    setBusy(true); setError(''); setMessage('')
    try {
      const proof = await api.walletProof()
      if (!proof?.pubkey) throw new Error('ابتدا کیف پول را باز کنید تا کلید عمومی در دسترس باشد.')
      const minDim = network === 'ucn-testnet-1' ? 64 : 128
      const maxDim = network === 'ucn-testnet-1' ? 1024 : 4096
      const n = Math.max(minDim, Math.min(maxDim, Math.floor(Number(dim) || 128)))
      const length = n * n
      const a = Array.from({ length }, (_, i) => (i % n) + 1)
      const b = Array.from({ length }, (_, i) => (Math.floor(i / n) % n) + 1)
      const payloadHex = hex(JSON.stringify({ a, b }))
      const result = await api.taskSubmit({ type: 1, creator_hex: proof.pubkey, payload_hex: payloadHex, deadline_sec: Number(deadline) || 3600 })
      setMessage('وظیفه محاسباتی ثبت شد: ' + result.id)
      await refresh()
    } catch (e) { setError(e.message) }
    finally { setBusy(false) }
  }

  return (
    <div className="compute-page">
      <section className="compute-hero">
        <div><div className="section-eyebrow">UCN / COMPUTE MARKETPLACE</div><h1>بازار خدمات محاسباتی</h1><p>ثبت و مشاهدهٔ وظایف محاسباتی شبکه. در نسخهٔ فعلی، نوع ماتریسی MatMul از سوی نود پشتیبانی می‌شود و ابعاد با محدودیت اجماع شبکه هماهنگ است.</p></div>
        <div className="compute-mark" aria-hidden="true">◈</div>
      </section>
      <div className="compute-stats">
        <article className="compute-stat"><span>وظایف موجود در استخر نود</span><b>{count}</b></article>
        <article className="compute-stat"><span>وظایف در انتظار</span><b>{tasks.filter(t => Number(t.status) === 0).length}</b></article>
        <article className="compute-stat"><span>آخرین همگام‌سازی</span><b style={{fontSize:15}}>{lastUpdate ? lastUpdate.toLocaleTimeString() : '—'}</b></article>
      </div>
      <section className="glass card">
        <div className="card-header"><h3 className="card-title">ثبت وظیفهٔ محاسباتی آزمایشی</h3></div>
        <div className="compute-form">
          <div><label className="label">ابعاد ماتریس</label><input className="input" type="number" min={network === "ucn-testnet-1" ? 64 : 128} max={network === "ucn-testnet-1" ? 1024 : 4096} step="1" value={dim} onChange={e => setDim(e.target.value)} /></div>
          <div><label className="label">مهلت (ثانیه)</label><input className="input" type="number" min="60" max="86400" value={deadline} onChange={e => setDeadline(e.target.value)} /></div>
          <div className="wide"><button className="btn btn-primary" onClick={submit} disabled={busy}>{busy ? 'در حال ثبت...' : 'ثبت وظیفه در شبکه'}</button><p className="compute-help">ابعاد مجاز: {network === 'ucn-testnet-1' ? '۶۴ تا ۱۰۲۴' : '۱۲۸ تا ۴۰۹۶'}. این فرم دادهٔ ماتریسی آزمایشی می‌سازد؛ برای ثبت، کیف پول باید باز باشد. این بخش بازار قیمت‌گذاری یا پرداخت تجاری نیست.</p></div>
        </div>
        {message && <div className="pill ok compute-error">{message}</div>}
        {error && <div className="pill bad compute-error">{error}</div>}
      </section>
      <section className="glass card">
        <div className="card-header"><h3 className="card-title">وظایف ثبت‌شده در استخر محلی</h3><button className="btn btn-sm" onClick={refresh}>به‌روزرسانی</button></div>
        {tasks.length === 0 ? <div className="empty">وظیفه‌ای در استخر این نود موجود نیست.</div> : tasks.map(task => <article className="task-row" key={task.id}><div><div className="task-id">{task.id}</div><div className="task-meta"><span>نوع: {Number(task.type) === 1 ? 'MatMul' : 'Type ' + task.type}</span><span>ابعاد/وضعیت: {STATUS[Number(task.status)] || 'نامشخص'}</span><span>ثبت: {task.created_at ? new Date(task.created_at * 1000).toLocaleString() : '—'}</span></div></div><span className="task-status">{STATUS[Number(task.status)] || 'نامشخص'}</span></article>)}
      </section>
    </div>
  )
}

import React, { useState, useEffect } from 'react'
import { api, fmtAmount } from '../api.js'

const KEY = 'ucn_invoices'

function loadInvoices() {
  try { return JSON.parse(localStorage.getItem(KEY) || '[]') } catch { return [] }
}
function saveInvoices(l) { localStorage.setItem(KEY, JSON.stringify(l)) }

export default function Gateway() {
  const [invoices, setInvoices] = useState(loadInvoices())
  const [amount, setAmount] = useState('')
  const [description, setDescription] = useState('')
  const [address, setAddress] = useState(null)
  const [msg, setMsg] = useState(null)
  const [err, setErr] = useState(null)
  const [copied, setCopied] = useState(null)

  useEffect(() => {
    api.walletAddress().then(a => setAddress(a.address)).catch(() => setAddress(null))
  }, [])

  function createInvoice() {
    setErr(null); setMsg(null)
    if (!address) { setErr('کیف پول باز نیست'); return }
    if (!amount || !Number.isFinite(Number(amount)) || Number(amount) <= 0) { setErr('مبلغ معتبر و بزرگ‌تر از صفر وارد کنید'); return }
    const inv = {
      id: 'INV-' + Date.now().toString(36),
      amount, description,
      owner: address,
      status: 'pending',
      created: Date.now(),
    }
    const next = [inv, ...invoices]
    setInvoices(next); saveInvoices(next)
    setAmount(''); setDescription('')
    setMsg('فاکتور ساخته شد: ' + inv.id)
  }

  function copy(text) {
    navigator.clipboard.writeText(text).then(() => {
      setCopied(text)
      setTimeout(() => setCopied(null), 1500)
    })
  }

  function markPaid(id) {
    const next = invoices.map(i => i.id === id ? { ...i, status: 'paid' } : i)
    setInvoices(next); saveInvoices(next)
  }

  function removeInvoice(id) {
    const next = invoices.filter(i => i.id !== id)
    setInvoices(next); saveInvoices(next)
  }

  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header"><h3 className="card-title">🏦 فاکتور پرداخت محلی</h3><span className="pill warn">بدون تأیید خودکار</span></div>\n        <p className="muted">فاکتورها فقط در همین مرورگر ذخیره می‌شوند. علامت‌گذاری پرداخت دستی است و از روی بلاکچین بررسی نمی‌شود.</p>
        <div className="row">
          <input className="input" placeholder="توضیح (اختیاری)"
                 value={description} onChange={e => setDescription(e.target.value)} style={{ flex: 2 }} />
          <input className="input" placeholder="مبلغ (UCN)"
                 value={amount} onChange={e => setAmount(e.target.value)} style={{ flex: 1 }} />
          <button className="btn btn-primary" onClick={createInvoice}>ایجاد فاکتور</button>
        </div>
        {msg && <div className="pill ok" style={{ marginTop: 12 }}>{msg}</div>}
        {err && <div className="pill bad" style={{ marginTop: 12 }}>{err}</div>}
      </div>

      {invoices.length === 0 && (
        <div className="glass card span-2">
          <div className="empty"><div className="icon">📄</div><p>هنوز فاکتوری ساخته نشده</p></div>
        </div>
      )}

      {invoices.map(inv => (
        <div key={inv.id} className="glass card">
          <div className="card-header">
            <h3 className="card-title">{inv.id}</h3>
            <div className={inv.status === 'paid' ? 'pill ok' : 'pill warn'}>
              {inv.status === 'paid' ? 'دستی علامت‌گذاری شد' : '⏳ در انتظار'}
            </div>
          </div>
          <div className="col" style={{ gap: 8 }}>
            <div><span className="label">به </span>{inv.owner.slice(0, 12)}…</div>
            {inv.description && <div><span className="label">توضیح </span>{inv.description}</div>}
            <div><span className="label">مبلغ </span>{inv.amount} UCN</div>
            <div><span className="label">زمان </span>{new Date(inv.created).toLocaleString()}</div>
          </div>
          <div className="row" style={{ marginTop: 12 }}>
            <button className="btn btn-sm" onClick={() => copy(inv.owner)}>
              {copied === inv.owner ? '✓ کپی شد' : '📋 کپی آدرس'}
            </button>
            {inv.status === 'pending' && (
              <button className="btn btn-sm btn-primary" onClick={() => markPaid(inv.id)}>علامت‌گذاری دستی</button>
            )}
            <button className="btn btn-sm btn-danger" onClick={() => removeInvoice(inv.id)}>حذف</button>
          </div>
        </div>
      ))}
    </div>
  )
}

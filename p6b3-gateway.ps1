# UCN UI - Part 6b3 (Gateway — Final, here-string)
$ErrorActionPreference = "Stop"
if (-not (Test-Path ".\cmd\ucnd")) { Write-Host "ERROR: Run from D:\ucn" -ForegroundColor Red; exit 1 }
$root = Get-Location
$ui = Join-Path $root "ui"
$src = Join-Path $ui "src"
$comp = Join-Path $src "components"
New-Item -ItemType Directory -Path $comp -Force | Out-Null
Write-Host "=== Part 6b3 (Gateway) ===" -ForegroundColor Cyan

$content = @'
import React, { useState, useEffect } from 'react'
import { api, fmtAmount } from '../api.js'

const KEY = 'ucn_invoices'

function load() {
  try { return JSON.parse(localStorage.getItem(KEY) || '[]') } catch { return [] }
}
function save(l) { localStorage.setItem(KEY, JSON.stringify(l)) }

export default function Gateway() {
  const [invoices, setInvoices] = useState(load())
  const [amount, setAmount] = useState('')
  const [description, setDescription] = useState('')
  const [address, setAddress] = useState(null)
  const [msg, setMsg] = useState(null)
  const [err, setErr] = useState(null)
  const [copied, setCopied] = useState(null)

  useEffect(() => {
    api.walletAddress().then(a => setAddress(a.address)).catch(() => setAddress(null))
  }, [])

  function create() {
    setErr(null); setMsg(null)
    if (!address) { setErr('کیف پول باز نکنید'); return }
    if (!amount) { setErr('مبلغ را وارد کنید'); return }
    const inv = {
      id: 'INV-' + Date.now().toString(36),
      amount, description,
      owner: address,
      status: 'pending',
      created: Date.now(),
    }
    const next = [inv, ...invoices]
    setInvoices(next); save(next)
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
    setInvoices(next); save(next)
  }

  function remove(id) {
    const next = invoices.filter(i => i.id !== id)
    setInvoices(next); save(next)
  }

  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header"><h3 className="card-title">درگاه پرداخت</h3></div>
        <div className="row">
          <input className="input" placeholder="توضیح"
                 value={description} onChange={e => setDescription(e.target.value)} style={{ flex: 2 }} />
          <input className="input" placeholder="مبلغ (UCN)"
                 value={amount} onChange={e => setAmount(e.target.value)} style={{ flex: 1 }} />
          <button className="btn btn-primary" onClick={create}>ایجاد فاکتور</button>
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
              {inv.status === 'paid' ? '✓ تایید شده' : '⏳ در انتظار'}
            </div>
          </div>
          <div className="col" style={{ gap: 8 }}>
            <div><span className="label">به </span>{inv.owner.slice(0, 12)}…</div>
            {inv.description && <div><span className="label">توضیح </span>{inv.description}</div>}
            <div><span className="label">مبلغ </span>{fmtAmount(inv.amount)} UCN</div>
            <div><span className="label">زمان </span>{new Date(inv.created).toLocaleString()}</div>
          </div>
          <div className="row" style={{ marginTop: 12 }}>
            <button className="btn btn-sm" onClick={() => copy(inv.owner)}>
              {copied === inv.owner ? '✓ کپی شد' : '📋 کپی آدرس'}
            </button>
            {inv.status === 'pending' && (
              <button className="btn btn-sm btn-primary" onClick={() => markPaid(inv.id)}>✓ تایید</button>
            )}
            <button className="btn btn-sm btn-danger" onClick={() => remove(inv.id)}>حذف</button>
          </div>
        </div>
      ))}
    </div>
  )
}
'@

[IO.File]::WriteAllText((Join-Path $comp "Gateway.jsx"), $content, [Text.UTF8Encoding]::new($false))
Write-Host "OK: Gateway.jsx written" -ForegroundColor Green
Write-Host "`n=== ALL PARTS COMPLETE ===" -ForegroundColor Cyan
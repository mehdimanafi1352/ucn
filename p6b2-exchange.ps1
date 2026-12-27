# UCN UI - Part 6b2 (Exchange — Final, here-string)
$ErrorActionPreference = "Stop"
if (-not (Test-Path ".\cmd\ucnd")) { Write-Host "ERROR: Run from D:\ucn" -ForegroundColor Red; exit 1 }
$root = Get-Location
$ui = Join-Path $root "ui"
$src = Join-Path $ui "src"
$comp = Join-Path $src "components"
New-Item -ItemType Directory -Path $comp -Force | Out-Null
Write-Host "=== Part 6b2 (Exchange) ===" -ForegroundColor Cyan

$content = @'
import React, { useState, useEffect } from 'react'
import { api, fmtAmount, parseAmount } from '../api.js'

const KEY = 'ucn_orderbook'

function loadOrders() {
  try { return JSON.parse(localStorage.getItem(KEY) || '[]') } catch { return [] }
}
function saveOrders(o) { localStorage.setItem(KEY, JSON.stringify(o)) }

export default function Exchange() {
  const [orders, setOrders] = useState(loadOrders())
  const [side, setSide] = useState('buy')
  const [amount, setAmount] = useState('')
  const [price, setPrice] = useState('')
  const [selected, setSelected] = useState(null)
  const [address, setAddress] = useState(null)
  const [msg, setMsg] = useState(null)
  const [settleTo, setSettleTo] = useState('')
  const [settleAmount, setSettleAmount] = useState('')
  const [settleFee, setSettleFee] = useState('0')
  const [err, setErr] = useState(null)

  useEffect(() => {
    api.walletAddress().then(a => setAddress(a.address)).catch(() => setAddress(null))
  }, [])

  function publish() {
    setErr(null)
    if (!address) { setErr('کیف پول باز نیست'); return }
    if (!amount || !price) { setErr('مقدار و قیمت را وارد کنید'); return }
    const o = {
      id: Date.now().toString(36),
      side, amount, price,
      owner: address,
      time: Date.now(),
    }
    const next = [o, ...orders]
    setOrders(next); saveOrders(next)
    setAmount(''); setPrice('')
    setMsg('سفارش ثبت شد')
  }

  async function settle() {
    setErr(null)
    if (!selected) return
    if (!address) { setErr('کیف پول باز نیست'); return }
    if (!settleTo || !settleAmount) { setErr('آدرس و مقدار را وارد کنید'); return }
    try {
      const r = await api.walletSend(
        settleTo.trim().toLowerCase().replace(/^0x/, ''),
        parseAmount(settleAmount),
        parseAmount(settleFee || '0'),
        0
      )
      setMsg('تسویه انجام شد: ' + (r.txhash || ''))
      const next = orders.filter(o => o.id !== selected.id)
      setOrders(next); saveOrders(next)
      setSelected(null)
    } catch (e) { setErr('خطا در تسویه: ' + e.message) }
  }

  function remove(id) {
    const next = orders.filter(o => o.id !== id)
    setOrders(next); saveOrders(next)
  }

  const buys = orders.filter(o => o.side === 'buy')
  const sells = orders.filter(o => o.side === 'sell')

  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header"><h3 className="card-title">💱 سفارش جدید UCN</h3></div>
        <div className="row">
          <select className="input" value={side} onChange={e => setSide(e.target.value)} style={{ maxWidth: 120 }}>
            <option value="buy">خرید</option>
            <option value="sell">فروش</option>
          </select>
          <input className="input" placeholder="مقدار UCN"
                 value={amount} onChange={e => setAmount(e.target.value)} style={{ flex: 1 }} />
          <input className="input" placeholder="قیمت (به هر واحد)"
                 value={price} onChange={e => setPrice(e.target.value)} style={{ flex: 1 }} />
          <button className="btn btn-primary" onClick={publish}>ثبت سفارش</button>
        </div>
        {msg && <div className="pill ok" style={{ marginTop: 12 }}>{msg}</div>}
        {err && <div className="pill bad" style={{ marginTop: 12 }}>{err}</div>}
      </div>

      <div className="glass card">
        <div className="card-header"><h3 className="card-title">🟢 خریدها (Bid)</h3></div>
        {buys.length === 0 && <p className="muted">سفارشی نیست</p>}
        {buys.map(o => (
          <div key={o.id} className="row" style={{ justifyContent: 'space-between', padding: 8, borderBottom: '1px solid var(--border)' }}>
            <span><strong>{o.amount}</strong> @ {o.price}</span>
            <div className="row">
              <button className="btn btn-sm" onClick={() => { setSelected(o); setSettleTo(o.owner); setSettleAmount(o.amount) }}>تسویه</button>
              <button className="btn btn-sm btn-danger" onClick={() => remove(o.id)}>حذف</button>
            </div>
          </div>
        ))}
      </div>

      <div className="glass card">
        <div className="card-header"><h3 className="card-title">🔴 فروش‌ها (Ask)</h3></div>
        {sells.length === 0 && <p className="muted">سفارشی نیست</p>}
        {sells.map(o => (
          <div key={o.id} className="row" style={{ justifyContent: 'space-between', padding: 8, borderBottom: '1px solid var(--border)' }}>
            <span><strong>{o.amount}</strong> @ {o.price}</span>
            <div className="row">
              <button className="btn btn-sm" onClick={() => { setSelected(o); setSettleTo(o.owner); setSettleAmount(o.amount) }}>تسویه</button>
              <button className="btn btn-sm btn-danger" onClick={() => remove(o.id)}>حذف</button>
            </div>
          </div>
        ))}
      </div>

      {selected && (
        <div className="glass card span-2">
          <div className="card-header"><h3 className="card-title">❌ تسویه سفارش</h3></div>
          <p className="muted">طرف دوم به انجام تراکنش مقدار است</p>
          <div className="col" style={{ marginTop: 12 }}>
            <label className="label">آدرس مقصد</label>
            <input className="input mono" value={settleTo} onChange={e => setSettleTo(e.target.value)} />
            <label className="label">مقدار</label>
            <input className="input" value={settleAmount} onChange={e => setSettleAmount(e.target.value)} />
            <label className="label">کارمزد</label>
            <input className="input" value={settleFee} onChange={e => setSettleFee(e.target.value)} />
          </div>
          <div className="row" style={{ marginTop: 16 }}>
            <button className="btn btn-primary" onClick={settle}>✓ تسویه و ارسال UCN</button>
            <button className="btn" onClick={() => { setSelected(null); setSettleTo(''); setSettleAmount('') }}>لغو</button>
          </div>
        </div>
      )}
    </div>
  )
}
'@

[IO.File]::WriteAllText((Join-Path $comp "Exchange.jsx"), $content, [Text.UTF8Encoding]::new($false))
Write-Host "OK: Exchange.jsx written" -ForegroundColor Green
Write-Host "`n=== Part 6b2 DONE ===" -ForegroundColor Cyan
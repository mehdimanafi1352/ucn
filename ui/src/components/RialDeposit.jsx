import { useState } from 'react'
import { getConfig } from '../payment-config'

const copy = (t) => { navigator.clipboard?.writeText(t) }

export default function RialDeposit({ onBack }) {
  const c = getConfig('rial')
  const [amount, setAmount] = useState('')
  const [receipt, setReceipt] = useState(null)
  const [msg, setMsg] = useState('')

  const submit = (e) => {
    e.preventDefault()
    if (!receipt) { setMsg('لطفاً تصویر رسید را انتخاب کنید.'); return }
    const pending = JSON.parse(localStorage.getItem('ucn_pending_deposits') || '[]')
    pending.push({ type:'rial', amount, fileName: receipt.name, at: new Date().toISOString(), status:'pending' })
    localStorage.setItem('ucn_pending_deposits', JSON.stringify(pending))
    setMsg('رسید ثبت شد. پس از تأیید، UCN به کیف پول شما واریز می‌شود.')
    setReceipt(null); setAmount('')
  }

  return (
    <div style={{ padding:16, background:'#0f0f0f', borderRadius:8, border:'1px solid #333' }}>
      <button onClick={onBack} style={btn}>→ بازگشت</button>
      <h3 style={{ marginTop:12 }}>واریز ریالی</h3>
      <div style={{ fontSize:13, color:'#aaa', marginBottom:12 }}>{c.note}</div>

      <div style={{ marginBottom:12 }}>
        <div style={{ fontSize:12, color:'#888' }}>شماره کارت</div>
        <div style={{ display:'flex', alignItems:'center', gap:8 }}>
          <code style={{ background:'#1a1a1a', padding:'8px 12px', borderRadius:6, fontSize:15 }}>{c.cardNumber || '— هنوز تنظیم نشده —'}</code>
          {c.cardNumber && <button onClick={()=>copy(c.cardNumber)} style={btn}>کپی</button>}
        </div>
      </div>

      {c.iban && (
        <div style={{ marginBottom:12 }}>
          <div style={{ fontSize:12, color:'#888' }}>شبا</div>
          <code style={{ background:'#1a1a1a', padding:'8px 12px', borderRadius:6 }}>{c.iban}</code>
        </div>
      )}

      {c.holderName && (
        <div style={{ marginBottom:12 }}>
          <div style={{ fontSize:12, color:'#888' }}>صاحب حساب</div>
          <div>{c.holderName}</div>
        </div>
      )}

      <div style={{ marginBottom:12, fontSize:13, color:'#ffd27a' }}>کارمزد: {c.feePercent}٪</div>

      <form onSubmit={submit} style={{ display:'flex', flexDirection:'column', gap:10 }}>
        <label style={{ fontSize:13 }}>
          مبلغ واریزشده (ریال):
          <input type="number" value={amount} onChange={e=>setAmount(e.target.value)}
                 style={{ width:'100%', padding:8, marginTop:4, background:'#1a1a1a', color:'#eee', border:'1px solid #444', borderRadius:6 }} />
        </label>
        <label style={{ fontSize:13 }}>
          تصویر رسید:
          <input type="file" accept="image/*" onChange={e=>setReceipt(e.target.files[0])} style={{ display:'block', marginTop:4 }} />
        </label>
        <button type="submit" style={btnPrimary}>ثبت رسید</button>
      </form>
      {msg && <div style={{ marginTop:12, padding:8, background:'#1b3a1e', color:'#8f8', borderRadius:6, fontSize:13 }}>{msg}</div>}
    </div>
  )
}

const btn = { padding:'6px 12px', background:'#333', color:'#eee', border:'1px solid #555', borderRadius:6, cursor:'pointer' }
const btnPrimary = { padding:'10px 16px', background:'#1e40af', color:'#fff', border:'none', borderRadius:6, cursor:'pointer', fontSize:14 }
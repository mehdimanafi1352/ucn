import { useState } from 'react'
import { getConfig, isConfigured } from './payment-config'
import RialDeposit from './components/RialDeposit'
import UsdtDeposit from './components/UsdtDeposit'

export default function PaymentOptions() {
  const [view, setView] = useState(null)
  const [msg, setMsg] = useState('')

  if (view === 'rial') return <RialDeposit onBack={() => setView(null)} />
  if (view === 'usdt') return <UsdtDeposit onBack={() => setView(null)} />

  const handle = (method) => {
    if (!isConfigured(method)) {
      const c = getConfig(method)
      const missing = method === 'rial' ? 'شماره کارت / شبا' : 'آدرس کیف پول USDT'
      setMsg(`«${c.title}» هنوز پیکربندی نشده است. مورد خالی: ${missing}`)
      return
    }
    setMsg(''); setView(method)
  }

  return (
    <div style={{ padding:16, border:'1px solid #333', borderRadius:8, background:'#111', color:'#eee' }}>
      <h3 style={{ marginTop:0 }}>روش پرداخت</h3>
      <div style={{ display:'flex', gap:12, flexWrap:'wrap', marginTop:12 }}>
        {['rial','usdt'].map((m) => {
          const c = getConfig(m); const ready = isConfigured(m)
          return (
            <button key={m} onClick={()=>handle(m)}
              style={{ flex:'1 1 200px', padding:'14px 16px', textAlign:'right',
                borderRadius:8, border: ready ? '1px solid #2e7d32' : '1px solid #555',
                background: ready ? '#13281a' : '#1a1a1a', color:'#eee', cursor:'pointer' }}>
              <div style={{ fontWeight:'bold', marginBottom:4 }}>{c.title}</div>
              <div style={{ fontSize:12, color:'#aaa' }}>{c.subtitle}</div>
              <div style={{ fontSize:12, marginTop:6, color:'#ffd27a' }}>کارمزد: {c.feePercent}٪</div>
              {!ready && <div style={{ fontSize:11, color:'#f59e0b', marginTop:4 }}>(تنظیم نشده)</div>}
            </button>
          )
        })}
      </div>
      {msg && <div style={{ marginTop:12, padding:8, borderRadius:6, background:'#3a2a1a', color:'#ffd27a', fontSize:13 }}>{msg}</div>}
    </div>
  )
}
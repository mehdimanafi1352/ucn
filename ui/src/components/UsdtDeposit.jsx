import { useState } from 'react'
import { getConfig } from '../payment-config'

const copy = (t) => { navigator.clipboard?.writeText(t) }

export default function UsdtDeposit({ onBack }) {
  const c = getConfig('usdt')
  const [net, setNet] = useState(c.defaultNetwork || 'BEP20')
  const netCfg = c.networks[net]
  const addr = netCfg?.address || ''
  const qrUrl = addr ? `https://api.qrserver.com/v1/create-qr-code/?size=200x200&data=${encodeURIComponent(addr)}` : ''

  return (
    <div style={{ padding:16, background:'#0f0f0f', borderRadius:8, border:'1px solid #333' }}>
      <button onClick={onBack} style={btn}>→ بازگشت</button>
      <h3 style={{ marginTop:12 }}>واریز USDT</h3>
      <div style={{ fontSize:13, color:'#aaa', marginBottom:12 }}>{c.note}</div>

      <div style={{ marginBottom:12 }}>
        <div style={{ fontSize:12, color:'#888', marginBottom:6 }}>شبکه</div>
        <div style={{ display:'flex', gap:8 }}>
          {Object.entries(c.networks).map(([k,v]) => (
            <button key={k} onClick={()=>setNet(k)}
              style={{ ...btn, background: net===k ? '#1e40af' : '#333', borderColor: net===k ? '#3b82f6' : '#555' }}>
              {v.label}
            </button>
          ))}
        </div>
      </div>

      <div style={{ marginBottom:12 }}>
        <div style={{ fontSize:12, color:'#888', marginBottom:4 }}>آدرس کیف پول</div>
        <div style={{ display:'flex', alignItems:'center', gap:8, flexWrap:'wrap' }}>
          <code style={{ background:'#1a1a1a', padding:'8px 12px', borderRadius:6, fontSize:12, wordBreak:'break-all', maxWidth:'100%' }}>{addr || '— هنوز تنظیم نشده —'}</code>
          {addr && <button onClick={()=>copy(addr)} style={btn}>کپی</button>}
        </div>
      </div>

      {qrUrl && (
        <div style={{ marginBottom:12, textAlign:'center' }}>
          <img src={qrUrl} alt="QR" style={{ width:180, height:180, background:'#fff', padding:8, borderRadius:6 }} />
        </div>
      )}

      <div style={{ marginBottom:12, fontSize:12, color:'#aaa' }}>حداقل تأییدیه: {netCfg?.minConfirm || '—'} بلاک</div>
      <div style={{ marginBottom:12, fontSize:13, color:'#ffd27a' }}>کارمزد تبدیل فعلاً: {c.feePercent}٪</div>

      <div style={{ borderTop:'1px solid #333', paddingTop:12 }}>
        <div style={{ fontSize:12, color:'#888', marginBottom:6 }}>USDT را از این‌جا بخرید و به آدرس بالا بفرستید:</div>
        <div style={{ display:'flex', gap:8, flexWrap:'wrap' }}>
          {Object.entries(c.buyLinks).map(([k,v]) => (
            <a key={k} href={v} target="_blank" rel="noreferrer"
               style={{ ...btn, textDecoration:'none', display:'inline-block' }}>{k}</a>
          ))}
        </div>
      </div>
    </div>
  )
}

const btn = { padding:'6px 12px', background:'#333', color:'#eee', border:'1px solid #555', borderRadius:6, cursor:'pointer' }
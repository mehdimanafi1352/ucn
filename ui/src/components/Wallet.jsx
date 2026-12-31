import React, { useState, useEffect } from 'react'
import { api, fmtAmount, parseAmount, setBase, getBase } from '../api.js'
import Hash from './Hash.jsx'

const NETWORKS = [
  { id: 'testnet', label: 'تست‌نت', rpc: 'http://127.0.0.1:8545', chain: 'ucn-testnet-1', file: 'testnet-wallet.dat' },
  { id: 'mainnet', label: 'مین‌نت', rpc: 'http://127.0.0.1:8546', chain: 'ucn-mainnet-1', file: 'mainnet-wallet.dat' },
]

export default function Wallet({ onChange }) {
  const [network, setNetwork] = useState(() => {
    const base = getBase()
    return NETWORKS.find(n => n.rpc === base)?.id || 'testnet'
  })
  const [file, setFile] = useState('')
  const [pass, setPass] = useState('')
  const [mnemonic, setMnemonic] = useState('')
  const [mode, setMode] = useState('load')
  const [info, setInfo] = useState(null)
  const [newWallet, setNewWallet] = useState(null)
  const [msg, setMsg] = useState(null)
  const [err, setErr] = useState(null)
  const [busy, setBusy] = useState(false)
  const [txHistory, setTxHistory] = useState([])
  const [sendTo, setSendTo] = useState('')
  const [sendAmount, setSendAmount] = useState('')
  const [sendFee, setSendFee] = useState('0')

  const currentNet = NETWORKS.find(n => n.id === network) || NETWORKS[0]

  useEffect(() => {
    setFile(currentNet.file)
  }, [network])

  async function refresh() {
    try {
      const a = await api.walletAddress().catch(() => null)
      if (!a) { setInfo(null); return }
      const b = await api.walletBalance()
      setInfo({ address: a.address, balance: b.balance, nonce: b.nonce })
      const h = await api.walletTxs().catch(() => ({ transactions: [] }))
      setTxHistory(h.transactions || [])
    } catch { setInfo(null) }
  }
  useEffect(() => { refresh() }, [network])

  function switchNetwork(id) {
    const net = NETWORKS.find(n => n.id === id)
    if (!net) return
    if (!confirm(`تغییر شبکه به ${net.label}؟\n\nRPC: ${net.rpc}\n\nکیف پول فعلی بسته می‌شود.`)) return
    setBase(net.rpc)
    setNetwork(id)
    setInfo(null)
    setTxHistory([])
  }

  async function run() {
    setErr(null); setMsg(null); setBusy(true)
    try {
      let r
      if (mode === 'create') r = await api.walletCreate(file, pass)
      else if (mode === 'restore') r = await api.walletRestore(file, pass, mnemonic)
      else r = await api.walletLoad(file, pass)
      if (mode === 'create' && r.mnemonic) setNewWallet(r)
      setMsg('انجام شد')
      await refresh()
      onChange?.()
    } catch (e) { setErr(e.message) }
    setBusy(false)
  }

  async function send() {
    setErr(null); setMsg(null); setBusy(true)
    try {
      const r = await api.walletSend(
        sendTo.trim().toLowerCase().replace(/^0x/, ''),
        parseAmount(sendAmount),
        parseAmount(sendFee || '0'),
        Number(info.nonce)
      )
      setMsg('تراکنش ارسال شد: ' + (r.txhash || ''))
      setSendTo(''); setSendAmount(''); setSendFee('0')
      await refresh()
      onChange?.()
    } catch (e) { setErr(e.message) }
    setBusy(false)
  }

  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header"><h3 className="card-title">🌐 انتخاب شبکه</h3></div>
        <div className="row">
          {NETWORKS.map(n => (
            <button
              key={n.id}
              className={`btn ${network === n.id ? 'btn-primary' : 'btn-ghost'}`}
              onClick={() => switchNetwork(n.id)}
              disabled={network === n.id}
            >
              {network === n.id ? '● ' : '○ '} {n.label}
            </button>
          ))}
        </div>
        <p className="muted" style={{ marginTop: 12 }}>
          شبکه فعلی: <strong>{currentNet.label}</strong> · Chain: <code>{currentNet.chain}</code> · RPC: <code>{currentNet.rpc}</code>
        </p>
      </div>

      {!info && (
        <div className="glass card">
          <div className="card-header"><h3 className="card-title">👛 کیف پول</h3></div>
          <div className="row" style={{ marginBottom: 12 }}>
            {['load', 'create', 'restore'].map(m => (
              <button key={m} className={`btn ${mode === m ? 'btn-primary' : ''}`} onClick={() => setMode(m)}>
                {m === 'load' ? 'باز کردن' : m === 'create' ? 'ساخت جدید' : 'بازیابی'}
              </button>
            ))}
          </div>
          <label className="label">نام فایل</label>
          <input className="input" value={file} onChange={e => setFile(e.target.value)} />
          <label className="label" style={{ marginTop: 12 }}>رمز عبور</label>
          <input className="input" type="password" value={pass} onChange={e => setPass(e.target.value)} />
          {mode === 'restore' && (
            <>
              <label className="label" style={{ marginTop: 12 }}>عبارت بازیابی</label>
              <textarea className="input" rows={3} value={mnemonic} onChange={e => setMnemonic(e.target.value)} />
            </>
          )}
          <div className="row" style={{ marginTop: 16 }}>
            <button className="btn btn-primary" onClick={run} disabled={busy || !pass}>{busy ? '...' : 'اجرا'}</button>
          </div>
          {msg && <div className="pill ok" style={{ marginTop: 12 }}>{msg}</div>}
          {err && <div className="pill bad" style={{ marginTop: 12 }}>{err}</div>}
        </div>
      )}

      {info && (
        <>
          <div className="glass card">
            <div className="card-header"><h3 className="card-title">💂 حساب من</h3></div>
            <label className="label">آدرس</label>
            <div className="hash" style={{ width: '100%', padding: 10 }}>
              <span className="val" style={{ flex: 1 }}>{info.address}</span>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginTop: 12 }}>
              <div>
                <label className="label">موجودی</label>
                <div className="value accent" style={{ fontSize: 20 }}>{fmtAmount(info.balance)} UCN</div>
              </div>
              <div>
                <label className="label">Nonce</label>
                <div className="value" style={{ fontSize: 20 }}>{info.nonce}</div>
              </div>
            </div>
            <div className="row" style={{ marginTop: 16 }}>
              <button className="btn btn-ghost" onClick={refresh}>🔄 بروزرسانی</button>
            </div>
          </div>

          <div className="glass card">
            <div className="card-header"><h3 className="card-title">📤 ارسال UCN</h3></div>
            <label className="label">به</label>
            <input className="input mono" value={sendTo} onChange={e => setSendTo(e.target.value)} placeholder="آدرس ۶۴ کاراکتری" />
            <label className="label" style={{ marginTop: 12 }}>مقدار (UCN)</label>
            <input className="input" value={sendAmount} onChange={e => setSendAmount(e.target.value)} placeholder="1.5" />
            <label className="label" style={{ marginTop: 12 }}>کارمزد</label>
            <input className="input" value={sendFee} onChange={e => setSendFee(e.target.value)} placeholder="0" />
            <div className="row" style={{ marginTop: 16 }}>
              <button className="btn btn-primary" onClick={send} disabled={busy || !sendTo || !sendAmount}>
                {busy ? '...' : '📤 ارسال'}
              </button>
            </div>
          </div>
        </>
      )}

      {newWallet?.mnemonic && (
        <div className="glass card span-2" style={{ borderColor: 'rgba(255,181,71,0.4)' }}>
          <div className="card-header"><h3 className="card-title">⚠️ عبارت بازیابی</h3></div>
          <pre className="hash" style={{ whiteSpace: 'pre-wrap', padding: 16, fontSize: 14, lineHeight: 1.7 }}>{newWallet.mnemonic}</pre>
        </div>
      )}

      {info && txHistory.length > 0 && (
        <div className="glass card span-2">
          <div className="card-header"><h3 className="card-title">📜 تاریخچه</h3></div>
          <table className="table">
            <thead><tr><th>جهت</th><th>مقدار</th><th>ارتفاع</th><th>هش</th></tr></thead>
            <tbody>
              {txHistory.map((row, i) => (
                <tr key={i}>
                  <td>{row.direction}</td>
                  <td>{fmtAmount(row.amount)}</td>
                  <td>#{row.height}</td>
                  <td><Hash value={row.hash} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
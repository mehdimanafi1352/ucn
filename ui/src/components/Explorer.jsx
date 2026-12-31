import React, { useState, useEffect, useCallback } from 'react'
import { api, fmtAmount } from '../api.js'
import Hash from './Hash.jsx'

export default function Explorer({ searchResult, onClearSearch }) {
  const [status, setStatus] = useState(null)
  const [blocks, setBlocks] = useState([])
  const [selected, setSelected] = useState(null)
  const [selType, setSelType] = useState(null)
  const [err, setErr] = useState(null)
  const [loading, setLoading] = useState(false)
  const [searchQ, setSearchQ] = useState('')

  const load = useCallback(async () => {
    try {
      const s = await api.status()
      setStatus(s)
      const from = Math.max(0, s.height - 19)
      const r = await api.blocks(from, 20)
      setBlocks(r.blocks || [])
    } catch (e) { setErr(e.message) }
  }, [])

  useEffect(() => {
    load()
    const t = setInterval(load, 8000)
    return () => clearInterval(t)
  }, [load])

  useEffect(() => {
    if (!searchResult) return
    if (searchResult.kind === 'error') { setErr(searchResult.message); return }
    setSelType(searchResult.kind)
    setSelected(searchResult.data)
  }, [searchResult])

  async function doSearch() {
    const v = searchQ.trim().replace(/^0x/, '')
    if (!v) return
    setErr(null); setLoading(true)
    try {
      if (/^\d+$/.test(v)) {
        setSelType('block')
        setSelected(await api.block(v))
      } else if (v.length === 64) {
        try { setSelType('tx'); setSelected(await api.tx(v)); return } catch (e1) { }
        try { setSelType('address'); setSelected(await api.address(v)); return } catch (e2) { }
        setErr('یافت نشد')
      } else setErr('ورودی نامعتبر')
    } catch (e) { setErr(e.message) }
    finally { setLoading(false) }
  }

  async function openBlock(h) {
    setErr(null)
    try { setSelType('block'); setSelected(await api.block(h)) } catch (e) { setErr(e.message) }
  }

  async function openAddress(a) {
    setErr(null)
    try { setSelType('address'); setSelected(await api.address(a)) } catch (e) { setErr(e.message) }
  }

  function clearSelection() {
    setSelected(null)
    setSelType(null)
    if (onClearSearch) onClearSearch()
  }

  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header"><h3 className="card-title">🔍 اکسپلورر</h3></div>
        <div className="row">
          <input className="input mono" placeholder="ارتفاع بلوک، هش تراکنش، یا آدرس"
                 value={searchQ} onChange={e => setSearchQ(e.target.value)}
                 onKeyDown={e => e.key === 'Enter' && doSearch()}
                 style={{ flex: 1 }} />
          <button className="btn btn-primary" onClick={doSearch} disabled={loading}>
            {loading ? '...' : 'جستجو'}
          </button>
          {selected && (
            <button className="btn" onClick={clearSelection}>✖ بستن</button>
          )}
        </div>
        {err && <div className="pill bad" style={{ marginTop: 12 }}>{err}</div>}
        {status && (
          <p className="muted" style={{ marginTop: 12 }}>
            ارتفاع فعلی: #{status.height} · Mempool: {status.mempool} · Dim: {status.dim}
          </p>
        )}
      </div>

      {!selected && (
        <div className="glass card span-2">
          <div className="card-header"><h3 className="card-title">🧱 ۲۰ بلوک اخیر</h3></div>
          <table className="table">
            <thead><tr><th>#</th><th>هش</th><th>Tx</th><th>Reward</th><th>زمان</th><th></th></tr></thead>
            <tbody>
              {blocks.map(b => (
                <tr key={b.height}>
                  <td>{b.height}</td>
                  <td><Hash value={b.hash} /></td>
                  <td>{b.transactions?.length ?? 0}</td>
                  <td>{b.reward}</td>
                  <td>{new Date(b.timestamp * 1000).toLocaleTimeString()}</td>
                  <td><button className="btn btn-sm" onClick={() => openBlock(b.height)}>مشاهده</button></td>
                </tr>
              ))}
              {blocks.length === 0 && <tr><td colSpan={6} className="muted">بلوکی یافت نشد</td></tr>}
            </tbody>
          </table>
        </div>
      )}

      {selected && selType === 'block' && (
        <div className="glass card span-2">
          <div className="card-header"><h3 className="card-title">🧱 بلوک #{selected.height}</h3></div>
          <div className="col" style={{ gap: 8 }}>
            <KV k="هش"><Hash value={selected.hash} short={false} /></KV>
            <KV k="هش قبلی"><Hash value={selected.prev_hash} short={false} /></KV>
            <KV k="تولیدکننده"><Hash value={selected.producer} short={false} /></KV>
            <KV k="پاداش" value={`${selected.reward} UCN`} />
            <KV k="زمان" value={new Date(selected.timestamp * 1000).toLocaleString()} />
            <KV k="Dim" value={selected.dim} />
            <KV k="Tasks" value={selected.task_count} />
          </div>
          {selected.transactions && selected.transactions.length > 0 && (
            <div style={{ marginTop: 20 }}>
              <h4 style={{ marginBottom: 12 }}>تراکنش‌ها ({selected.transactions.length})</h4>
              <table className="table">
                <thead><tr><th>هش</th><th>از</th><th>به</th><th>مقدار</th></tr></thead>
                <tbody>
                  {selected.transactions.map((tx, i) => (
                    <tr key={i}>
                      <td><Hash value={tx.hash} /></td>
                      <td><Hash value={tx.from} /></td>
                      <td><Hash value={tx.to} /></td>
                      <td>{fmtAmount(tx.amount)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}

      {selected && selType === 'tx' && (
        <div className="glass card span-2">
          <div className="card-header"><h3 className="card-title">📋 تراکنش</h3></div>
          <div className="col" style={{ gap: 8 }}>
            <KV k="هش"><Hash value={selected.hash} short={false} /></KV>
            <KV k="از"><Hash value={selected.from} short={false} /></KV>
            <KV k="به"><Hash value={selected.to} short={false} /></KV>
            <KV k="مقدار" value={`${fmtAmount(selected.amount)} UCN`} />
            <KV k="کارمزد" value={selected.fee} />
            <KV k="Nonce" value={selected.nonce} />
            <KV k="بلوک" value={selected.height ? '#' + selected.height : 'غیرساخته'} />
            <KV k="زمان" value={selected.timestamp ? new Date(selected.timestamp * 1000).toLocaleString() : '-'} />
          </div>
        </div>
      )}

      {selected && selType === 'address' && (
        <div className="glass card span-2">
          <div className="card-header"><h3 className="card-title">👤 آدرس</h3></div>
          <div className="col" style={{ gap: 8 }}>
            <KV k="آدرس"><Hash value={selected.address} short={false} /></KV>
            <KV k="موجودی" value={`${fmtAmount(selected.balance)} UCN`} />
            <KV k="Nonce" value={selected.nonce} />
          </div>
          {selected.transactions && selected.transactions.length > 0 && (
            <div style={{ marginTop: 20 }}>
              <h4 style={{ marginBottom: 12 }}>تراکنش‌ها</h4>
              <table className="table">
                <thead><tr><th>هش</th><th>از</th><th>به</th><th>مقدار</th></tr></thead>
                <tbody>
                  {selected.transactions.map((tx, i) => (
                    <tr key={i}>
                      <td><Hash value={tx.hash} /></td>
                      <td><Hash value={tx.from} /></td>
                      <td><Hash value={tx.to} /></td>
                      <td>{fmtAmount(tx.amount)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function KV({ k, value, children }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
      <span className="label" style={{ margin: 0, minWidth: 100 }}>{k}</span>
      {children || <span>{value}</span>}
    </div>
  )
}
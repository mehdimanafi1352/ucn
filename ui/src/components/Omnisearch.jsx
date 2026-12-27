import React, { useState } from 'react'
import { api } from '../api.js'

export default function Omnisearch({ onResult }) {
  const [q, setQ] = useState('')
  const [busy, setBusy] = useState(false)

  async function search() {
    const v = q.trim().replace(/^0x/, '')
    if (!v) return
    setBusy(true)
    try {
      if (/^\d+$/.test(v)) {
        onResult?.({ kind: 'block', data: await api.block(v) })
      } else if (v.length === 64) {
        try { onResult?.({ kind: 'tx', data: await api.tx(v) }); return } catch {}
        try { onResult?.({ kind: 'address', data: await api.address(v) }); return } catch {}
        onResult?.({ kind: 'error', message: 'هش پیدا نشد' })
      } else {
        onResult?.({ kind: 'error', message: 'ورودی نامعتبر' })
      }
    } catch (e) {
      onResult?.({ kind: 'error', message: e.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="omnisearch">
      <span className="search-icon">🔍</span>
      <input placeholder="ارتفاع بلوک، هش تراکنش، آدرس یا هش بلوک..."
             value={q} onChange={e => setQ(e.target.value)}
             onKeyDown={e => e.key === 'Enter' && search()}
             disabled={busy} className="mono" />
      <span className="hint">Enter</span>
    </div>
  )
}

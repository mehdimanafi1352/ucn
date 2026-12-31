import React, { useState, useEffect, useCallback } from 'react'
import { api, getBase } from '../api.js'
import { t } from '../i18n.js'

function Metric({ label, value, unit, hint, icon, tone = '' }) {
  return (
    <article className={`kpi metric-card ${tone}`}>
      <div className="metric-top"><span className="metric-icon">{icon}</span><span className="kpi-label">{label}</span></div>
      <div className="kpi-value">{value}<small>{unit}</small></div>
      <div className="metric-hint">{hint}</div>
    </article>
  )
}

export default function Dashboard() {
  const [health, setHealth] = useState(null)
  const [peers, setPeers] = useState([])
  const [online, setOnline] = useState(false)
  const [updated, setUpdated] = useState(null)

  const load = useCallback(async () => {
    try {
      const h = await api.status()
      setHealth(h)
      const p = await api.peers().catch(() => ({ peers: [] }))
      setPeers(Array.isArray(p.peers) ? p.peers : [])
      setOnline(true)
      setUpdated(new Date())
    } catch { setOnline(false) }
  }, [])

  useEffect(() => {
    load()
    const id = setInterval(load, 5000)
    return () => clearInterval(id)
  }, [load])

  const height = health?.height ?? 0
  const mempool = health?.mempool ?? 0
  const diffBits = health?.difficultyBits ?? 0

  return (
    <div className="dashboard">
      <div className="dash-header dashboard-heading">
        <div><div className="section-eyebrow">UCN / NETWORK OVERVIEW</div><h1>{t('dashboardTitle')}</h1><p className="muted">نمای زنده از وضعیت نود و شبکه</p></div>
        <span className={`pill ${online ? 'ok' : 'bad'}`}><span className="dot" />{online ? t('connected') : t('disconnected')}</span>
      </div>

      <div className="kpi-grid">
        <Metric label={t('height')} value={`#${height}`} icon="▦" hint="آخرین ارتفاع ثبت‌شده" tone="metric-green" />
        <Metric label={t('mempool')} value={mempool} icon="⇄" hint="تراکنش‌های در انتظار" tone="metric-blue" />
        <Metric label={t('peers')} value={peers.length} icon="◎" hint="همتایان متصل" tone="metric-violet" />
        <Metric label={t('difficulty')} value={diffBits} unit=" bits" icon="⌁" hint={`Matrix Dim: ${health?.dim ?? '—'}`} tone="metric-amber" />
      </div>

      <div className="dash-panels dashboard-panels">
        <section className="panel network-panel">
          <div className="panel-heading"><div><div className="section-eyebrow">NODE DETAILS</div><h3>{t('networkStatus')}</h3></div><span className="live-mark"><i /> LIVE</span></div>
          <dl className="kv">
            <dt>{t('chainId')}</dt><dd>{health?.chain_id || '—'}</dd>
            <dt>Peer ID</dt><dd className="break-value">{health?.peerID || '—'}</dd>
            <dt>Matrix Dim</dt><dd>{health?.dim ?? '—'}</dd>
            <dt>RPC Endpoint</dt><dd>{getBase()}</dd>
            <dt>Last Update</dt><dd>{updated ? updated.toLocaleTimeString() : '—'}</dd>
          </dl>
        </section>
        <section className="panel peers-panel">
          <div className="panel-heading"><div><div className="section-eyebrow">P2P CONNECTIVITY</div><h3>{t('peers')}</h3></div><span className="peer-count">{peers.length} connected</span></div>
          {peers.length === 0 ? <div className="peer-empty"><span>◎</span><strong>همتایی متصل نیست</strong><p>با اتصال نودهای دیگر، شناسه آن‌ها در این بخش نمایش داده می‌شود.</p></div> : (
            <ul className="peer-list">{peers.map((p, i) => <li key={p}><span className="peer-dot" /><span>{p}</span><small>PEER {i + 1}</small></li>)}</ul>
          )}
        </section>
      </div>
      <div className="dashboard-footnote"><span className="status-led" /> اطلاعات مستقیماً از نود محلی دریافت می‌شود؛ مقادیر نمایشی یا ساختگی در شاخص‌های شبکه استفاده نشده‌اند.</div>
    </div>
  )
}

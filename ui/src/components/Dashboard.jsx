import React, { useState, useEffect, useCallback } from 'react'
import { api, getBase } from '../api.js'
import { t } from '../i18n.js'

export default function Dashboard() {
  const [health, setHealth] = useState(null)
  const [peers, setPeers] = useState([])
  const [online, setOnline] = useState(false)

  const load = useCallback(async () => {
    try {
      const h = await api.status()
      setHealth(h); setOnline(true)
      const p = await api.peers()
      setPeers(p.peers || [])
    } catch { setOnline(false) }
  }, [])

  useEffect(() => {
    load()
    const id = setInterval(load, 5000)
    return () => clearInterval(id)
  }, [load])

  const height = health?.height ?? 0
  const mempool = health?.mempool ?? 0
  const peerCount = peers.length
  const diffBits = health?.difficultyBits ?? 0

  return (
    <div className="dashboard">
      <div className="dash-header">
        <h1>{t('dashboardTitle')}</h1>
        <span className={`pill ${online ? 'ok' : 'bad'}`}>
          <span className="dot" /> {online ? t('connected') : t('disconnected')}
        </span>
      </div>

      <div className="kpi-grid">
        <div className="kpi">
          <div className="kpi-label">{t('height')}</div>
          <div className="kpi-value">#{height}</div>
        </div>
        <div className="kpi">
          <div className="kpi-label">{t('mempool')}</div>
          <div className="kpi-value">{mempool}</div>
        </div>
        <div className="kpi">
          <div className="kpi-label">{t('peers')}</div>
          <div className="kpi-value">{peerCount}</div>
        </div>
        <div className="kpi">
          <div className="kpi-label">{t('difficulty')}</div>
          <div className="kpi-value">{diffBits} <span style={{fontSize:14,fontWeight:400,opacity:.7}}>bits</span></div>
        </div>
      </div>

      <div className="dash-panels">
        <div className="panel">
          <h3>{t('networkStatus')}</h3>
          <dl className="kv">
            <dt>{t('chainId')}</dt><dd>{health?.chain_id || '—'}</dd>
            <dt>PeerID</dt><dd>{health?.peerID || '—'}</dd>
            <dt>Matrix dim</dt><dd>{health?.dim ?? '—'}</dd>
            <dt>RPC</dt><dd>{getBase()}</dd>
          </dl>
        </div>
        <div className="panel">
          <h3>{t('peers')}</h3>
          {peerCount === 0 ? (
            <p className="muted">{t('noOrders')}</p>
          ) : (
            <ul className="peer-list">
              {peers.slice(0, 10).map(p => (
                <li key={p}>{p}</li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </div>
  )
}
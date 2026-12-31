import React from 'react'
import Omnisearch from './Omnisearch.jsx'
import { getBase } from '../api.js'
import { t, getLang, setLang, LANGUAGES } from '../i18n.js'

export default function Layout({ tab, setTab, status, online, theme, setTheme, onSearchResult, children }) {
  const lang = getLang()

  function switchLang(l) {
    setLang(l)
    window.location.reload()
  }

  const NAV = [
    { id: 'dashboard', label: t('dashboard'), icon: '📊' },
    { id: 'wallet',    label: t('wallet'),    icon: '👛' },
    { id: 'explorer',  label: t('explorer'),  icon: '🔍' },
    { id: 'exchange',  label: t('exchange'),  icon: '💱' },
    { id: 'compute',   label: 'بازار محاسبات', icon: '◈' },
    { id: 'mining',    label: 'استخراج', icon: '⛏️' },
    { id: 'gateway',   label: t('gateway'),   icon: '🏦' },
    { id: 'rial-deposit', label: 'واریز ریالی', icon: '﷼' },
    { id: 'usdt-deposit', label: 'واریز USDT', icon: '₮' },
    { id: 'settings',  label: t('settings'),  icon: '⚙️' },
  ]

  return (
    <div className="app">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-logo">U</div>
          <div className="brand-text">
            <div className="title">UCN</div>
            <div className="sub">Ultra Compact Network</div>
          </div>
        </div>
        <nav className="nav">
          {NAV.map(n => (
            <button key={n.id} className={`nav-item ${tab === n.id ? 'active' : ''}`} onClick={() => setTab(n.id)}>
              <span className="icon">{n.icon}</span><span>{n.label}</span>
            </button>
          ))}
        </nav>
        <div className="sidebar-footer">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span className={`pill ${online ? 'ok' : 'bad'}`}>
              <span className="dot" /> {online ? t('connected') : t('disconnected')}
            </span>
          </div>
          <div className="rpc">{getBase()}</div>
          <div style={{ display: 'flex', gap: 6, marginTop: 4 }}>
            <button className="btn btn-ghost btn-sm" onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')} title={t('theme')}>
              {theme === 'dark' ? '☀️' : '🌙'}
            </button>
            <select className="btn btn-ghost btn-sm" value={lang} onChange={e => switchLang(e.target.value)} style={{ padding: '6px' }}>
              {LANGUAGES.map(l => (
                <option key={l.id} value={l.id}>{l.flag} {l.label}</option>
              ))}
            </select>
          </div>
        </div>
      </aside>
      <main className="main">
        <header className="topbar">
          <Omnisearch onResult={onSearchResult} />
          <div className="actions">
            <span className="pill info">⛓️ {status?.chain_id || '—'}</span>
            <span className="pill">#{status?.height ?? '—'}</span>
            <span className="pill">⚡ {status?.mempool ?? '—'}</span>
            <span className="pill">🌐 {status?.peers ?? '—'}</span>
          </div>
        </header>
        <section className="content">{children}</section>
      </main>
    </div>
  )
}
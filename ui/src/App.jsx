import React, { useState, useEffect, useCallback } from 'react'
import PaymentOptions from './PaymentOptions'
import Layout from './components/Layout.jsx'
import Dashboard from './components/Dashboard.jsx'
import Wallet from './components/Wallet.jsx'
import Explorer from './components/Explorer.jsx'
import Exchange from './components/Exchange.jsx'
import Gateway from './components/Gateway.jsx'
import Settings from './components/Settings.jsx'
import Mining from './components/Mining.jsx'
import { api } from './api.js'

export default function App() {
  const [tab, setTab] = useState('dashboard')
  const [status, setStatus] = useState(null)
  const [online, setOnline] = useState(false)
  const [theme, setTheme] = useState(localStorage.getItem('ucn_theme') || 'dark')
  const [searchResult, setSearchResult] = useState(null)

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme)
    localStorage.setItem('ucn_theme', theme)
  }, [theme])

  const refresh = useCallback(async () => {
    try {
      const s = await api.status()
      setStatus(s); setOnline(true)
    } catch { setOnline(false) }
  }, [])

  useEffect(() => {
    refresh()
    const t = setInterval(refresh, 5000)
    return () => clearInterval(t)
  }, [refresh])

  function handleSearch(r) {
    setSearchResult(r)
    if (r?.kind === 'block' || r?.kind === 'tx' || r?.kind === 'address') setTab('explorer')
  }

  return (
    <Layout tab={tab} setTab={setTab} status={status} online={online}
            theme={theme} setTheme={setTheme} onSearchResult={handleSearch}>
      {tab === 'dashboard' && <Dashboard />}
      {tab === 'wallet'   && <Wallet onChange={refresh} />}
      {tab === 'explorer' && <Explorer searchResult={searchResult} onClearSearch={() => setSearchResult(null)} />}
      {tab === 'exchange' && <Exchange />}
      {tab === 'gateway'  && (
        <div>
          <Gateway />
          <div style={{ marginTop: 16 }}>
            <PaymentOptions />
          </div>
        </div>
      )}
      {tab === 'settings' && <Settings onSaved={refresh} />}
      {tab === 'mining' && <Mining status={status} onRefresh={refresh} />}
    </Layout>
  )
}

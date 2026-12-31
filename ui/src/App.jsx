import React, { useState, useEffect, useCallback } from 'react'
import Layout from './components/Layout.jsx'
import Dashboard from './components/Dashboard.jsx'
import Wallet from './components/Wallet.jsx'
import Explorer from './components/Explorer.jsx'
import Exchange from './components/Exchange.jsx'
import Gateway from './components/Gateway.jsx'
import Settings from './components/Settings.jsx'
import Mining from './components/Mining.jsx'
import ComputeMarket from './components/ComputeMarket.jsx'
import PaymentOptions from './PaymentOptions.jsx'
import { api } from './api.js'

export default function App() {
  const [tab, setTab] = useState('dashboard')
  const [status, setStatus] = useState(null)
  const [online, setOnline] = useState(false)
  const [theme, setTheme] = useState(localStorage.getItem('ucn_theme') || 'dark')
  const [searchResult, setSearchResult] = useState(null)
  const [accent, setAccent] = useState(localStorage.getItem('ucn_accent') || '#36d6b0')
  const [density, setDensity] = useState(localStorage.getItem('ucn_density') || 'comfortable')

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme)
    localStorage.setItem('ucn_theme', theme)
    document.documentElement.style.setProperty('--accent', accent)
    document.documentElement.dataset.density = density
  }, [theme, accent, density])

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
      {tab === 'compute' && <ComputeMarket />}
      {tab === 'gateway'  && (
        <>
          <Gateway />
          <div style={{ marginTop: 16 }}>
            <PaymentOptions />
          </div>
        </>
      )}
      {tab === 'rial-deposit' && <PaymentOptions method="rial" />}
      {tab === 'usdt-deposit' && <PaymentOptions method="usdt" />}
      {tab === 'settings' && <Settings onSaved={refresh} theme={theme} setTheme={setTheme} accent={accent} setAccent={setAccent} density={density} setDensity={setDensity} />}
      {tab === 'mining'   && <Mining status={status} onRefresh={refresh} />}
    </Layout>
  )
}

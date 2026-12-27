import { useEffect, useRef, useState } from 'react'
import { createChart } from 'lightweight-charts'

function mockData(n = 100) {
  const now = Math.floor(Date.now() / 1000)
  const out = []
  let base = 100
  for (let i = n; i > 0; i--) {
    const t = now - i * 3600
    const open = base
    const close = base + (Math.random() - 0.5) * 6
    const high = Math.max(open, close) + Math.random() * 2
    const low = Math.min(open, close) - Math.random() * 2
    out.push({ time: t, open, high, low, close })
    base = close
  }
  return out
}

async function fetchOHLC() {
  const r = await fetch('https://api.coingecko.com/api/v3/coins/bitcoin/ohlc?vs_currency=usd&days=7')
  if (!r.ok) throw new Error(`HTTP ${r.status}`)
  const raw = await r.json()
  return raw.map(([t, o, h, l, c]) => ({ time: Math.floor(t/1000), open: o, high: h, low: l, close: c }))
}

export default function Chart() {
  const ref = useRef(null)
  const [source, setSource] = useState('در حال بارگذاری...')

  useEffect(() => {
    if (!ref.current) return
    const chart = createChart(ref.current, {
      height: 400,
      layout: { background: { color: '#0f0f0f' }, textColor: '#ddd' },
      grid: { vertLines: { color: '#1f1f1f' }, horzLines: { color: '#1f1f1f' } },
      timeScale: { timeVisible: true, secondsVisible: false },
      rightPriceScale: { borderColor: '#333' },
    })
    const series = chart.addCandlestickSeries({
      upColor: '#22c55e', downColor: '#ef4444', borderVisible: false,
      wickUpColor: '#22c55e', wickDownColor: '#ef4444',
    })

    fetchOHLC()
      .then(data => { series.setData(data); chart.timeScale().fitContent(); setSource('BTC/USD — CoinGecko (نمایشی)') })
      .catch(() => { series.setData(mockData()); chart.timeScale().fitContent(); setSource('داده نمایشی — بعداً endpoint نود') })

    const onResize = () => chart.applyOptions({ width: ref.current.clientWidth })
    window.addEventListener('resize', onResize); onResize()
    return () => { window.removeEventListener('resize', onResize); chart.remove() }
  }, [])

  return (
    <div style={{ padding:16, background:'#0f0f0f', borderRadius:8, border:'1px solid #333', color:'#eee' }}>
      <div style={{ display:'flex', justifyContent:'space-between', alignItems:'center', marginBottom:8 }}>
        <h3 style={{ margin:0 }}>نمودار قیمت</h3>
        <span style={{ fontSize:11, color:'#888' }}>{source}</span>
      </div>
      <div ref={ref} style={{ width:'100%' }} />
    </div>
  )
}
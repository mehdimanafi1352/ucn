// UCN REST layer — از طریق پروکسی Vite (/api -> 127.0.0.1:8545)
// مسیرهای تأییدشده روی نود: /health , /peers
// بقیه مسیرها پس از کشف endpointهای واقعی نود تکمیل می‌شوند.

let BASE = (() => { try { return localStorage.getItem('ucn_base') || '/api' } catch { return '/api' } })()
export const getBase = () => BASE
export function setBase(u) {
  BASE = (u || '/api').replace(/\/$/, '')
  // برای سازگاری با نسخه‌های قبلی؛ مسیر مطلق توصیه نمی‌شود
  try { localStorage.setItem('ucn_base', BASE) } catch {}
}

async function req(method, path, body) {
  const res = await fetch(BASE + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
  })
  const text = await res.text()
  let data
  try { data = text ? JSON.parse(text) : {} } catch { data = { raw: text } }
  if (!res.ok) throw new Error(data.error || data.raw || `HTTP ${res.status}`)
  return data
}

export const api = {
  // --- تأییدشده روی نود ---
  health:    ()               => req('GET', '/health'),
  peers:     ()               => req('GET', '/peers'),

  // --- نام‌های منطقی (نگاشت به /health برای status) ---
  status:    ()               => req('GET', '/health'),

  // --- بقیه: فعلاً همان مسیرهای قبلی؛ در صورت 404 بعداً اصلاح می‌شوند ---
  blocks:    (from, limit=20) => req('GET', `/blocks?from=${from}&limit=${limit}`),
  block:     (h)              => req('GET', `/getblock?h=${h}`),
  tx:        (hash)           => req('GET', `/gettx?hash=${hash}`),
  address:   (addr, limit=50) => req('GET', `/address?addr=${addr}&limit=${limit}`),
  mempool:   ()               => req('GET', '/mempool'),
  checkpoint:()               => req('GET', '/checkpoints/latest'),
  taskList:  ()               => req('GET', '/task/list'),
  taskGet:   (id)             => req('GET', `/task/get?id=${encodeURIComponent(id)}`),
  taskSubmit:(payload)        => req('POST', '/task/submit', payload),

  walletCreate:  (file, pass)             => req('POST', '/wallet/create',  { file, pass }),
  walletRestore: (file, pass, mnemonic)   => req('POST', '/wallet/restore', { file, pass, mnemonic }),
  walletLoad:    (file, pass)             => req('POST', '/wallet/load',    { file, pass }),
  walletAddress: ()                       => req('GET',  '/wallet/address'),
  walletBalance: ()                       => req('GET',  '/wallet/balance'),
  walletTxs:     ()                       => req('GET',  '/wallet/transactions'),
  walletProof:   ()                       => req('GET',  '/wallet/proof'),
  mineStatus:    ()                       => req('GET',  '/mine/status'),
  mineStart:     (address, dim)           => req('POST', '/mine/start', { address, dim }),
  mineStop:      ()                       => req('POST', '/mine/stop'),
  walletSend:    (to, amount, fee, nonce) => req('POST', '/wallet/send', { to, amount, fee, nonce }),
}

export function fmtAmount(str, decimals = 18) {
  if (!str) return '0'
  const neg = String(str).startsWith('-')
  const s = neg ? String(str).slice(1) : String(str)
  const padded = s.padStart(decimals + 1, '0')
  const intPart = padded.slice(0, padded.length - decimals)
  const fracPart = padded.slice(padded.length - decimals).replace(/0+$/, '')
  return (neg ? '-' : '') + intPart + (fracPart ? '.' + fracPart : '')
}

export function parseAmount(input, decimals = 18) {
  if (!input) return '0'
  const [i, f = ''] = String(input).trim().split('.')
  const frac = (f + '0'.repeat(decimals)).slice(0, decimals)
  return (i || '0') + frac
}

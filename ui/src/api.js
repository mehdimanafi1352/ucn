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

export function fmtAmount(value, decimals = 8) {
  if (!Number.isInteger(decimals) || decimals < 0 || decimals > 30) throw new Error('invalid token precision')
  const raw = String(value ?? '0').trim()
  if (!/^-?\\d+$/.test(raw)) return '0'
  const negative = raw.startsWith('-')
  const digits = negative ? raw.slice(1) : raw
  if (decimals === 0) return (negative && digits !== '0' ? '-' : '') + digits
  const padded = digits.padStart(decimals + 1, '0')
  const whole = padded.slice(0, -decimals)
  const fraction = padded.slice(-decimals).replace(/0+$/, '')
  return (negative && digits !== '0' ? '-' : '') + whole + (fraction ? '.' + fraction : '')
}

export function parseAmount(input, decimals = 8) {
  if (!Number.isInteger(decimals) || decimals < 0 || decimals > 30) throw new Error('invalid token precision')
  const raw = String(input ?? '').trim()
  if (!raw || !/^\\d*(?:\\.\\d*)?$/.test(raw) || !/\\d/.test(raw)) throw new Error('مقدار واردشده معتبر نیست')
  const [whole = '0', fraction = ''] = raw.split('.')
  if (fraction.length > decimals) throw new Error(`حداکثر ${decimals} رقم اعشار مجاز است`)
  const scale = 10n ** BigInt(decimals)
  const units = BigInt(whole || '0') * scale + BigInt((fraction + '0'.repeat(decimals)).slice(0, decimals) || '0')
  return units.toString()
}

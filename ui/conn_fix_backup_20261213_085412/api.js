let BASE = localStorage.getItem('ucn_base') || 'http://127.0.0.1:8545'
export const getBase = () => BASE
export function setBase(u) {
  BASE = u.replace(/\/$/, '')
  localStorage.setItem('ucn_base', BASE)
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
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
  return data
}

export const api = {
  // === explorer (explorer_rpc.go) ===
  status:   ()               => req('GET', '/status'),
  blocks:   (from, limit=20) => req('GET', `/blocks?from=${from}&limit=${limit}`),
  block:    (h)              => req('GET', `/getblock?h=${h}`),
  tx:       (hex)            => req('GET', `/gettx?hash=${hex}`),
  address:  (addr, limit=50) => req('GET', `/address?addr=${addr}&limit=${limit}`),
  mempool:  ()               => req('GET', '/mempool'),
  health:   ()               => req('GET', '/health'),
  peers:    ()               => req('GET', '/peers'),
  checkpoint: ()             => req('GET', '/checkpoints/latest'),

  // === wallet (wallet_rpc.go) ===
  walletCreate:  (file, pass)           => req('POST', '/wallet/create',  { file, pass }),
  walletRestore: (file, pass, mnemonic) => req('POST', '/wallet/restore', { file, pass, mnemonic }),
  walletLoad:    (file, pass)           => req('POST', '/wallet/load',    { file, pass }),
  walletAddress: ()                     => req('GET',  '/wallet/address'),
  walletBalance: ()                     => req('GET',  '/wallet/balance'),
  walletTxs:     ()                     => req('GET',  '/wallet/transactions'),
  walletProof:   ()                     => req('GET',  '/wallet/proof'),
  walletSend:    (to, amount, fee, nonce) => req('POST', '/wallet/send', { to, amount, fee, nonce }),
}

export function fmtAmount(str, decimals = 18) {
  if (!str) return '0'
  const neg = str.startsWith('-')
  const s = neg ? str.slice(1) : str
  const padded = s.padStart(decimals + 1, '0')
  const intPart = padded.slice(0, padded.length - decimals)
  const fracPart = padded.slice(padded.length - decimals).replace(/0+$/, '')
  return (neg ? '-' : '') + intPart + (fracPart ? '.' + fracPart : '')
}

export function parseAmount(input, decimals = 18) {
  if (!input) return '0'
  const [i, f = ''] = String(input).trim().split('.')
  const frac = (f + '0'.repeat(decimals)).slice(0, decimals)
  return (i||'0') + frac


export function setBase(url) {
  localStorage.setItem('ucn_base', url)
  window.location.reload()
}
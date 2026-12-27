const PAYMENT_CONFIG = {
  rial: {
    enabled: true,
    title: 'واریز ریالی',
    subtitle: 'کارت به کارت / شتاب',
    feePercent: 1.5,
    bankName: '',
    cardNumber: '',
    iban: '',
    holderName: '',
    note: 'پس از واریز، رسید را آپلود کنید. تأیید معمولاً تا ۳۰ دقیقه کاری.',
  },
  usdt: {
    enabled: true,
    title: 'واریز USDT',
    subtitle: 'BEP20 / TRC20',
    feePercent: 0,
    defaultNetwork: 'BEP20',
    networks: {
      BEP20: { label: 'BEP20 (BSC)', address: '', minConfirm: 15 },
      TRC20: { label: 'TRC20 (Tron)', address: '', minConfirm: 20 },
    },
    note: 'USDT را از هر درگاه/صرافی بخرید و به آدرس بالا بفرستید. کارمزد تبدیل فعلاً ۰٪ است.',
    buyLinks: {
      tnetpay: 'https://tnetpay.com',
      moonpay: 'https://www.moonpay.com',
      binance: 'https://www.binance.com',
    },
  },
}

export function getConfig(method) { return PAYMENT_CONFIG[method] }

export function isConfigured(method) {
  const c = PAYMENT_CONFIG[method]
  if (!c || !c.enabled) return false
  if (method === 'rial') return !!(c.cardNumber || c.iban)
  if (method === 'usdt') return Object.values(c.networks).some(n => !!n.address)
  return false
}

export default PAYMENT_CONFIG
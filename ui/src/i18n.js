const dict = {
  fa: {
    // Nav
    dashboard: 'داشبورد',
    wallet: 'کیف پول',
    explorer: 'اکسپلورر',
    exchange: 'صرافی',
    gateway: 'درگاه',
    settings: 'تنظیمات',

    // Layout
    connected: 'متصل',
    disconnected: 'قطع',
    theme: 'تم',

    // Wallet
    walletTitle: 'کیف پول',
    loadWallet: 'باز کردن',
    createWallet: 'ساخت جدید',
    restoreWallet: 'بازیابی',
    fileName: 'نام فایل',
    password: 'رمز عبور',
    mnemonic: 'عبارت بازیابی',
    run: 'اجرا',
    myAccount: 'حساب من',
    address: 'آدرس',
    balance: 'موجودی',
    nonce: 'Nonce',
    refresh: 'بروزرسانی',
    sendUCN: 'ارسال UCN',
    to: 'به',
    amount: 'مقدار',
    fee: 'کارمزد',
    send: 'ارسال',
    newMnemonic: 'عبارت بازیابی جدید',
    txHistory: 'تاریخچه',

    // Explorer
    explorerTitle: 'اکسپلورر',
    search: 'جستجو',
    searchPlaceholder: 'ارتفاع بلوک، هش تراکنش، یا آدرس',
    close: 'بستن',
    recentBlocks: 'بلوک‌های اخیر',
    height: 'ارتفاع',
    hash: 'هش',
    reward: 'پاداش',
    time: 'زمان',
    view: 'مشاهده',
    block: 'بلوک',
    transaction: 'تراکنش',
    account: 'حساب',
    from: 'از',
    prevHash: 'هش قبلی',
    producer: 'تولیدکننده',
    tasks: 'تسک‌ها',
    notFound: 'یافت نشد',
    invalidInput: 'ورودی نامعتبر',

    // Exchange
    exchangeTitle: 'صرافی',
    newOrder: 'سفارش جدید',
    buy: 'خرید',
    sell: 'فروش',
    price: 'قیمت',
    placeOrder: 'ثبت سفارش',
    bids: 'خریدها (Bid)',
    asks: 'فروش‌ها (Ask)',
    noOrders: 'سفارشی نیست',
    settle: 'تسویه',
    cancel: 'لغو',
    settleOrder: 'تسویه سفارش',

    // Gateway
    gatewayTitle: 'درگاه پرداخت',
    description: 'توضیح',
    createInvoice: 'ایجاد فاکتور',
    noInvoices: 'هنوز فاکتوری ساخته نشده',
    pending: 'در انتظار',
    paid: 'تایید شده',
    copy: 'کپی',
    confirm: 'تایید',
    delete: 'حذف',

    // Settings
    settingsTitle: 'تنظیمات',
    rpcUrl: 'آدرس RPC',
    save: 'ذخیره',
    testnet: 'تست‌نت',
    mainnet: 'مین‌نت',
    dark: 'تاریک',
    light: 'روشن',
    networkStatus: 'وضعیت شبکه',
    difficulty: 'سختی',

    // Dashboard
    dashboardTitle: 'داشبورد شبکه',
    peers: 'همتاها',
    chainId: 'Chain ID',
    txsRecent: 'تراکنش‌های اخیر',
    rewardsRecent: 'پاداش‌های اخیر',
    avgBlockTime: 'میانگین زمان بلوک',
    latestBlocks: 'آخرین بلوک‌ها',
    txsChart: 'تراکنش‌ها در بلوک‌های اخیر',

    // Common
    error: 'خطا',
    success: 'موفق',
    loading: 'در حال بارگذاری...',
    copySuccess: 'کپی شد',
  },
  en: {
    // Nav
    dashboard: 'Dashboard',
    wallet: 'Wallet',
    explorer: 'Explorer',
    exchange: 'Exchange',
    gateway: 'Gateway',
    settings: 'Settings',

    // Layout
    connected: 'Connected',
    disconnected: 'Disconnected',
    theme: 'Theme',

    // Wallet
    walletTitle: 'Wallet',
    loadWallet: 'Load',
    createWallet: 'Create New',
    restoreWallet: 'Restore',
    fileName: 'File name',
    password: 'Password',
    mnemonic: 'Mnemonic',
    run: 'Run',
    myAccount: 'My Account',
    address: 'Address',
    balance: 'Balance',
    nonce: 'Nonce',
    refresh: 'Refresh',
    sendUCN: 'Send UCN',
    to: 'To',
    amount: 'Amount',
    fee: 'Fee',
    send: 'Send',
    newMnemonic: 'New Mnemonic',
    txHistory: 'Transaction History',

    // Explorer
    explorerTitle: 'Explorer',
    search: 'Search',
    searchPlaceholder: 'Block height, tx hash, or address',
    close: 'Close',
    recentBlocks: 'Recent Blocks',
    height: 'Height',
    hash: 'Hash',
    reward: 'Reward',
    time: 'Time',
    view: 'View',
    block: 'Block',
    transaction: 'Transaction',
    account: 'Account',
    from: 'From',
    prevHash: 'Prev Hash',
    producer: 'Producer',
    tasks: 'Tasks',
    notFound: 'Not found',
    invalidInput: 'Invalid input',

    // Exchange
    exchangeTitle: 'Exchange',
    newOrder: 'New Order',
    buy: 'Buy',
    sell: 'Sell',
    price: 'Price',
    placeOrder: 'Place Order',
    bids: 'Bids',
    asks: 'Asks',
    noOrders: 'No orders',
    settle: 'Settle',
    cancel: 'Cancel',
    settleOrder: 'Settle Order',

    // Gateway
    gatewayTitle: 'Payment Gateway',
    description: 'Description',
    createInvoice: 'Create Invoice',
    noInvoices: 'No invoices yet',
    pending: 'Pending',
    paid: 'Paid',
    copy: 'Copy',
    confirm: 'Confirm',
    delete: 'Delete',

    // Settings
    settingsTitle: 'Settings',
    rpcUrl: 'RPC URL',
    save: 'Save',
    testnet: 'Testnet',
    mainnet: 'Mainnet',
    dark: 'Dark',
    light: 'Light',
    networkStatus: 'Network Status',
    difficulty: 'Difficulty',

    // Dashboard
    dashboardTitle: 'Network Dashboard',
    peers: 'Peers',
    chainId: 'Chain ID',
    txsRecent: 'Recent Transactions',
    rewardsRecent: 'Recent Rewards',
    avgBlockTime: 'Avg Block Time',
    latestBlocks: 'Latest Blocks',
    txsChart: 'Transactions in recent blocks',

    // Common
    error: 'Error',
    success: 'Success',
    loading: 'Loading...',
    copySuccess: 'Copied',
  }
}

export function getLang() {
  return localStorage.getItem('ucn_lang') || 'en'
}

export function setLang(lang) {
  localStorage.setItem('ucn_lang', lang)
  document.documentElement.setAttribute('lang', lang)
  document.documentElement.setAttribute('dir', lang === 'fa' ? 'rtl' : 'ltr')
}

export function t(key) {
  const lang = getLang()
  return dict[lang]?.[key] || dict.en?.[key] || key
}

export const LANGUAGES = [
  { id: 'fa', label: 'فارسی', flag: '🇮🇷' },
  { id: 'en', label: 'English', flag: '🇬🇧' },
]
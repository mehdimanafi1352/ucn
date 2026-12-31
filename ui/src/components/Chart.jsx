import React from 'react'

export default function Chart() {
  return (
    <div className="glass card" style={{ minHeight: 190 }}>
      <div className="card-header"><h3 className="card-title">نمودار قیمت UCN</h3><span className="pill warn">منبع قیمت متصل نیست</span></div>
      <div className="empty" style={{ padding: '34px 12px' }}>
        <strong>دادهٔ بازار UCN در دسترس نیست</strong>
        <p className="muted">تا زمان اتصال منبع قیمت معتبر یا بازار واقعی UCN، نمودار بدون داده نمایش داده می‌شود.</p>
      </div>
    </div>
  )
}

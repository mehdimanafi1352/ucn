import React from 'react'

export default function Gateway() {
  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header">
          <h3 className="card-title">🏦 درگاه پرداخت UCN</h3>
          <span className="pill warn">در انتظار پیاده‌سازی شبکه</span>
        </div>
        <p className="muted">
          درگاه ریالی، اتصال به شبکه‌های پرداخت خارجی، پایش واریز و تأیید خودکار پرداخت هنوز در کد شبکه پیاده‌سازی نشده‌اند.
        </p>
        <div className="empty" data-feature="GATEWAY_BACKEND_NOT_IMPLEMENTED">
          <strong>درگاه پرداخت هنوز فعال نیست</strong>
          <p className="muted">تا زمان ایجاد API و سازوکار تأیید واقعی، هیچ فاکتور، رسید یا وضعیت پرداختی ثبت نمی‌شود.</p>
        </div>
      </div>
    </div>
  )
}

import React from 'react'
import Chart from './Chart'

export default function Exchange() {
  return (
    <div className="grid">
      <div className="glass card span-2">
        <div className="card-header">
          <h3 className="card-title">💱 صرافی و بازار تبادل UCN</h3>
          <span className="pill warn">در انتظار پیاده‌سازی شبکه</span>
        </div>
        <p className="muted">
          این بخش تا زمان وجود موتور واقعی بازار در پروتکل غیرفعال است.
          دفتر سفارش مشترک، تطبیق سفارش‌ها، استخر نقدینگی و تسویه اتمیک هنوز از APIهای نود قابل استفاده نیستند.
        </p>
        <div className="empty" data-feature="EXCHANGE_BACKEND_NOT_IMPLEMENTED">
          <strong>قابلیت تبادل هنوز به شبکه متصل نشده است</strong>
          <p className="muted">هیچ سفارش آزمایشی یا دادهٔ ساختگی ثبت و نمایش داده نمی‌شود.</p>
        </div>
      </div>
      <div className="glass card span-2">
        <Chart />
      </div>
    </div>
  )
}

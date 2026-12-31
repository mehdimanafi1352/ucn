export default function PaymentOptions() {
  return (
    <section className="glass card" data-feature="PAYMENT_OPTIONS_BACKEND_NOT_IMPLEMENTED">
      <div className="card-header">
        <h3 className="card-title">روش‌های پرداخت</h3>
        <span className="pill warn">غیرفعال</span>
      </div>
      <p className="muted">این روش‌ها تا زمان اتصال به درگاه معتبر، تأیید مستقل پرداخت و API شبکه قابل استفاده نیستند.</p>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', marginTop: 12, gap: 12 }}>
        <div className="glass card">
          <strong>واریز ریالی</strong>
          <p className="muted">در انتظار پیاده‌سازی درگاه و تأیید سمت سرور</p>
          <span className="pill warn">غیرفعال</span>
        </div>
        <div className="glass card">
          <strong>واریز USDT</strong>
          <p className="muted">در انتظار پایش تراکنش و تأیید تعداد بلاک‌های شبکه مربوط</p>
          <span className="pill warn">غیرفعال</span>
        </div>
      </div>
    </section>
  )
}

export default function PaymentOptions({ method }) {
  const methods = [
    {
      id: 'rial',
      title: 'واریز ریالی',
      detail: 'در انتظار پیاده‌سازی درگاه و تأیید سمت سرور',
    },
    {
      id: 'usdt',
      title: 'واریز USDT',
      detail: 'در انتظار پایش تراکنش و تأیید تعداد بلاک‌های شبکه مربوط',
    },
  ]
  const visible = method ? methods.filter(item => item.id === method) : methods
  return (
    <section className="glass card" data-feature="PAYMENT_OPTIONS_BACKEND_NOT_IMPLEMENTED">
      <div className="card-header">
        <h3 className="card-title">{method ? visible[0]?.title : 'روش‌های پرداخت'}</h3>
        <span className="pill warn">غیرفعال</span>
      </div>
      <p className="muted">این روش‌ها تا زمان اتصال به درگاه معتبر، تأیید مستقل پرداخت و API شبکه قابل استفاده نیستند.</p>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', marginTop: 12, gap: 12 }}>
        {visible.map(item => (
          <div className="glass card" key={item.id}>
            <strong>{item.title}</strong>
            <p className="muted">{item.detail}</p>
            <span className="pill warn">غیرفعال</span>
          </div>
        ))}
      </div>
    </section>
  )
}

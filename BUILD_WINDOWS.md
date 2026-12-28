# UCN — Build on Windows

## دریافت شاخه مستقل

در PowerShell:

```powershell
cd D:\
git clone --branch work/ucn-ui-and-core-fixes --single-branch https://github.com/mehdimanafi1352/ucn.git ucn-ui-build
cd D:\ucn-ui-build
```

اگر مخزن از قبل روی سیستم موجود است:

```powershell
cd D:\ucn
git fetch origin
git switch --create work/ucn-ui-and-core-fixes --track origin/work/ucn-ui-and-core-fixes
```

## ساخت رابط گرافیکی

نیازمند Node.js LTS و npm:

```powershell
cd D:\ucn-ui-build\ui
npm ci
npm run build
```

خروجی رابط در `ui\dist` قرار می‌گیرد.

## ساخت نود ویندوز

نیازمند Go مطابق نسخه درج‌شده در `go.mod`:

```powershell
cd D:\ucn-ui-build
go test ./...
go build -trimpath -o .\dist\ucnd.exe .\cmd\ucnd
```

## اجرای رابط در حالت توسعه

ترمینال اول: نود UCN را با RPC محلی روی `127.0.0.1:8545` اجرا کنید.

ترمینال دوم:

```powershell
cd D:\ucn-ui-build\ui
npm run dev
```

سپس نشانی `http://127.0.0.1:3100` را باز کنید.

> رابط ماین برای شروع استخراج به کیف پول بازشده نیاز دارد. کلید عمومی از مسیر محلی `/wallet/proof` خوانده می‌شود و کلید خصوصی در رابط نمایش داده یا ارسال نمی‌شود.

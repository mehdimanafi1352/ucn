# UCN — Build on Windows

این راهنما فقط برای شاخه مرجع پروتکل فعلی است:

`protocol/third-gen-post-quantum-useful-consensus`

## دریافت کد

در PowerShell:

```powershell
cd D:\
git clone --branch protocol/third-gen-post-quantum-useful-consensus --single-branch https://github.com/mehdimanafi1352/ucn.git ucn
cd D:\ucn
```

برای به‌روزرسانی نسخه موجود:

```powershell
cd D:\ucn
git fetch origin
git switch protocol/third-gen-post-quantum-useful-consensus
git pull --ff-only origin protocol/third-gen-post-quantum-useful-consensus
```

## ساخت رابط گرافیکی و نود مستقل

پیش‌نیازها: Go نسخه تعیین‌شده در `go.mod`، Node.js 20 و npm.

```powershell
cd D:\ucn
go test ./...

cd D:\ucn\ui
npm ci
npm run build

cd D:\ucn
New-Item -ItemType Directory -Force internal\node\web, dist | Out-Null
Copy-Item -Path ui\dist\* -Destination internal\node\web\ -Recurse -Force
go build -trimpath -ldflags="-s -w" -o dist\ucnd-windows-amd64.exe .\cmd\ucnd
```

فایل اجرایی مستقل در مسیر `dist\ucnd-windows-amd64.exe` ساخته می‌شود و رابط گرافیکی را داخل خود دارد.

## اجرای نود

```powershell
cd D:\ucn
.\dist\ucnd-windows-amd64.exe -chain ucn-testnet-1 -db .\data\ucn-testnet.db -key .\data\node.key -identity .\data\node.id -port 4001 -rpc 127.0.0.1:8545
```

رابط و RPC از نشانی `http://127.0.0.1:8545/` در دسترس هستند. برای شروع استخراج، کیف پول را در رابط باز کنید و از بخش Mining استفاده کنید؛ کلید خصوصی به رابط ارسال نمی‌شود.

## اجرای رابط در حالت توسعه

ترمینال اول: نود را با RPC محلی روی `127.0.0.1:8545` اجرا کنید.

ترمینال دوم:

```powershell
cd D:\ucn\ui
npx vite --host 127.0.0.1 --port 3100
```

سپس `http://127.0.0.1:3100` را باز کنید. رابط توسعه درخواست‌های `/api` را به RPC محلی نود روی پورت 8545 هدایت می‌کند.

> داده‌های نود و کلیدها را قبل از تغییر نسخه یا جابه‌جایی دیتابیس پشتیبان‌گیری کنید. پروتکل v2 و Genesis آن با دیتابیس v1 سازگار نیست؛ برای راه‌اندازی v2 از مسیر دیتابیس جداگانه استفاده کنید.

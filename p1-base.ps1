# UCN UI - Part 1/6 (Base: clean + config + entry)
$ErrorActionPreference = "Stop"
if (-not (Test-Path ".\cmd\ucnd")) { Write-Host "ERROR: Run from D:\ucn" -ForegroundColor Red; exit 1 }

$root = Get-Location
$ui = Join-Path $root "ui"
$src = Join-Path $ui "src"
$comp = Join-Path $src "components"

Write-Host "=== UCN UI Builder — Part 1/6 ===" -ForegroundColor Cyan

# Backup + clean
if (Test-Path $src) {
    $ts = Get-Date -Format "yyyyMMdd_HHmmss"
    $bk = Join-Path $root "ui_backup_$ts"
    Copy-Item -Path "$src\*" -Destination $bk -Recurse -Force -ErrorAction SilentlyContinue
    Write-Host "Backup: $bk" -ForegroundColor Green
    Remove-Item -Path "$src\*" -Recurse -Force -ErrorAction SilentlyContinue
}
New-Item -ItemType Directory -Path $comp -Force | Out-Null

function S($p, $b64) {
    [IO.File]::WriteAllBytes($p, [Convert]::FromBase64String($b64))
    Write-Host "OK: $p" -ForegroundColor Green
}

# package.json
S "$ui\package.json" "ewogICJuYW1lIjogInVjbi11aSIsCiAgInByaXZhdGUiOiB0cnVlLAogICJ2ZXJzaW9uIjogIjEuMC4wIiwKICAidHlwZSI6ICJtb2R1bGUiLAogICJzY3JpcHRzIjogewogICAgImRldiI6ICJ2aXRlIC0taG9zdCAwLjAuMC4wIC0tcG9ydCAzMDAwIiwKICAgICJidWlsZCI6ICJ2aXRlIGJ1aWxkIiwKICAgICJwcmV2aWV3IjogInZpdGUgcHJldmlldyAtLWhvc3QgMC4wLjAuMCAtLXBvcnQgMzAwMCIKICB9LAogICJkZXBlbmRlbmNpZXMiOiB7CiAgICAicmVhY3QiOiAiXjE4LjMuMSIsCiAgICAicmVhY3QtZG9tIjogIl4xOC4zLjEiCiAgfSwKICAiZGV2RGVwZW5kZW5jaWVzIjogewogICAgIkB2aXRlanMvcGx1Z2luLXJlYWN0IjogIl40LjMuMSIsCiAgICAidml0ZSI6ICJeNS40LjAiCiAgfQp9"

# vite.config.js
S "$ui\vite.config.js" "aW1wb3J0IHsgZGVmaW5lQ29uZmlnIH0gZnJvbSAndml0ZScKaW1wb3J0IHJlYWN0IGZyb20gJ0B2aXRlanMvcGx1Z2luLXJlYWN0JwpleHBvcnQgZGVmYXVsdCBkZWZpbmVDb25maWcoeyBwbHVnaW5zOiBbcmVhY3QoKV0sIHNlcnZlcjogeyBwb3J0OiAzMDAwLCBob3N0OiAnMC4wLjAuMCcgfSB9KQo="

# index.html
S "$ui\index.html" "PCFkb2N0eXBlIGh0bWw+CjxodG1sIGxhbmc9ImZhIiBkaXI9InJ0bCIgZGF0YS10aGVtZT0iZGFyayI+CjxoZWFkPgogIDxtZXRhIGNoYXJzZXQ9IlVURi04IiAvPgogIDxtZXRhIG5hbWU9InZpZXdwb3J0IiBjb250ZW50PSJ3aWR0aD1kZXZpY2Utd2lkdGgsIGluaXRpYWwtc2NhbGU9MS4wIiAvPgogIDx0aXRsZT5VQ04g4oCUIFVsdHJhIENvbXBhY3QgTmV0d29yazwvdGl0bGU+CiAgPGxpbmsgcmVsPSJwcmVjb25uZWN0IiBocmVmPSJodHRwczovL2ZvbnRzLmdvb2dsZWFwaXMuY29tIj4KICA8bGluayByZWw9InByZWNvbm5lY3QiIGhyZWY9Imh0dHBzOi8vZm9udHMuZ3N0YXRpYy5jb20iIGNyb3Nzb3JpZ2luPgogIDxsaW5rIGhyZWY9Imh0dHBzOi8vZm9udHMuZ29vZ2xlYXBpcy5jb20vY3NzMj9mYW1pbHk9SW50ZXI6d2dodEA0MDA7NTAwOzYwMDs3MDA7ODAwJmZhbWlseT1WYXppcm1hdG46d2dodEA0MDA7NTAwOzYwMDs3MDA7ODAwJmZhbWlseT1KZXRCcmFpbnMrTW9ubzp3Z2h0QDQwMDs1MDA7NjAwJmRpc3BsYXk9c3dhcCIgcmVsPSJzdHlsZXNoZWV0Ij4KPC9oZWFkPgo8Ym9keT4KICA8ZGl2IGlkPSJyb290Ij48L2Rpdj4KICA8c2NyaXB0IHR5cGU9Im1vZHVsZSIgc3JjPSIvc3JjL21haW4uanN4Ij48L3NjcmlwdD4KPC9ib2R5Pgo8L2h0bWw+Cg=="

# main.jsx
S "$src\main.jsx" "aW1wb3J0IFJlYWN0IGZyb20gJ3JlYWN0JwppbXBvcnQgUmVhY3RET00gZnJvbSAncmVhY3QtZG9tL2NsaWVudCcKaW1wb3J0IEFwcCBmcm9tICcuL0FwcC5qc3gnCmltcG9ydCAnLi90aGVtZS5jc3MnCmltcG9ydCAnLi9BcHAuY3NzJwoKUmVhY3RET00uY3JlYXRlUm9vdChkb2N1bWVudC5nZXRFbGVtZW50QnlJZCgncm9vdCcpKS5yZW5kZXIoCiAgPFJlYWN0LlN0cmljdE1vZGU+PEFwcCAvPjwvUmVhY3QuU3RyaWN0TW9kZT4KKQo="

Write-Host "`n=== Part 1/6 DONE ===" -ForegroundColor Cyan
Write-Host "Ask me for Part 2 (theme.css)" -ForegroundColor Yellow
$ErrorActionPreference = "Continue"
function Say($c,$m){ Write-Host $m -ForegroundColor $c }

Say Cyan "=== حالت کد (چه چیزی از v3 اعمال شده؟) ==="

# v3 markers
$hostHasId    = (Select-String -Path "D:\UCN\internal\p2p\host.go" -Pattern "deriveLibp2pIdentity" -Quiet -EA SilentlyContinue)
$nodeHasCap   = (Select-String -Path "D:\UCN\internal\node\node.go" -Pattern "maxBlocksPerRequest" -Quiet -EA SilentlyContinue)
$consHasTs    = (Select-String -Path "D:\UCN\internal\consensus\consensus.go" -Pattern "timestamp too far" -Quiet -EA SilentlyContinue)

# v4 markers
$verifyHasTask   = (Select-String -Path "D:\UCN\internal\verify\matmul.go" -Pattern "func VerifyTask" -Quiet -EA SilentlyContinue)
$consHasVerify   = (Select-String -Path "D:\UCN\internal\consensus\consensus.go" -Pattern "verify\.VerifyTask" -Quiet -EA SilentlyContinue)
$genHasTaskField = (Select-String -Path "D:\UCN\internal\genesis\genesis.go" -Pattern "Tasks:[ \t]*\[\]\*task\.Task" -Quiet -EA SilentlyContinue)

Say White ""
Say Cyan "v3 — PeerID:            $(if($hostHasId){'APPLIED'}else{'no'})"
Say Cyan "v3 — onGetBlk cap:      $(if($nodeHasCap){'APPLIED'}else{'no'})"
Say Cyan "v3 — timestamp check:   $(if($consHasTs){'APPLIED'}else{'no'})"
Say Cyan "v4 — VerifyTask:        $(if($verifyHasTask){'APPLIED'}else{'no'})"
Say Cyan "v4 — consensus verify:  $(if($consHasVerify){'APPLIED'}else{'no'})"
Say Cyan "v4 — genesis Tasks:     $(if($genHasTaskField){'APPLIED'}else{'no'})"

Say Cyan "`n=== وضعیت build ==="
Push-Location "D:\UCN"
$b = & go build ./... 2>&1
$bx = $LASTEXITCODE
Pop-Location
if ($bx -eq 0) {
    Say Green "BUILD OK — کد سالم است"
} else {
    Say Red "BUILD BROKEN — خطا:"
    $b | Select-Object -First 20 | ForEach-Object { Say Red "  $_" }
    Say Yellow "`nعملیات متوقف شد. اگر v3 نیمه‌کاره اعمال شده، backupها را برگردانید:"
    Say Yellow "  Get-ChildItem D:\UCN\internal -Recurse -Filter '*.bak_*' | Sort-Object LastWriteTime -Desc | Select-Object -First 20 FullName, LastWriteTime"
}

Say Cyan "`n=== نسخهٔ باینری فعلی ==="
Get-Item "D:\UCN\build\ucnd.exe" -EA SilentlyContinue | Select-Object FullName, Length, LastWriteTime | Format-Table -AutoSize
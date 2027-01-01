$ErrorActionPreference = "Stop"
$repoRoot=(Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$state=Join-Path $repoRoot "local-testnet\processes.json"
if (-not (Test-Path -LiteralPath $state)) { Write-Host "No local UCN process list found."; exit 0 }
$entries=@(Get-Content -LiteralPath $state -Raw | ConvertFrom-Json)
foreach ($entry in $entries) {
    $p=Get-Process -Id ([int]$entry.Id) -ErrorAction SilentlyContinue
    if ($null -eq $p) { continue }
    if ($p.StartTime.ToUniversalTime().ToString("o") -eq [string]$entry.StartTimeUtc) {
        Stop-Process -Id $p.Id -Force
        Write-Host "Stopped $($entry.Name) (PID $($entry.Id))."
    } else {
        Write-Warning "PID $($entry.Id) was reused; left untouched."
    }
}
Remove-Item -LiteralPath $state -Force

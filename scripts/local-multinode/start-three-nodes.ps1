param([string]$NodeExe = "build\ucnd.exe")
$ErrorActionPreference = "Stop"
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$exe = if ([IO.Path]::IsPathRooted($NodeExe)) { $NodeExe } else { Join-Path $repoRoot $NodeExe }
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) { throw "ucnd executable not found: $exe" }
$exe = (Resolve-Path -LiteralPath $exe).Path
$data = Join-Path $repoRoot "local-testnet"
New-Item -ItemType Directory -Force -Path $data | Out-Null
$nodes = @(
    @{ Name="node1"; P2P=4001; RPC=8545; Peers=@() },
    @{ Name="node2"; P2P=4002; RPC=8546; Peers=@("node1") },
    @{ Name="node3"; P2P=4003; RPC=8547; Peers=@("node1","node2") }
)
$peerIds = @{}
$started = [Collections.Generic.List[object]]::new()
function Test-FreePort([int]$Port,[string]$Protocol) {
    if ($Protocol -eq "TCP") {
        $x=[Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,$Port)
        try { $x.Start() } catch { throw "TCP port $Port is already in use." } finally { $x.Stop() }
    } else {
        $x=$null
        try { $x=[Net.Sockets.UdpClient]::new([Net.IPEndPoint]::new([Net.IPAddress]::Any,$Port)) }
        catch { throw "UDP port $Port is already in use." }
        finally { if ($null -ne $x) { $x.Dispose() } }
    }
}
function Wait-PeerId($Process,[string]$Log,[string]$Name) {
    $until=(Get-Date).AddSeconds(30)
    while ((Get-Date) -lt $until) {
        $Process.Refresh()
        if ($Process.HasExited) { throw "$Name exited. Inspect $Log" }
        if (Test-Path -LiteralPath $Log) {
            $m=Select-String -Path $Log -Pattern 'PeerID:\s*([A-Za-z0-9]+)' | Select-Object -First 1
            if ($null -ne $m -and $m.Matches.Count -gt 0) { return $m.Matches[0].Groups[1].Value }
        }
        Start-Sleep -Milliseconds 250
    }
    throw "Timed out waiting for $Name PeerID. Inspect $Log"
}
function Wait-Api([int]$Port,[string]$Name) {
    $until=(Get-Date).AddSeconds(30)
    while ((Get-Date) -lt $until) {
        try {
            $r=Invoke-WebRequest -Uri "http://127.0.0.1:$Port/api/health" -UseBasicParsing -TimeoutSec 2
            if ($r.StatusCode -eq 200) { return }
        } catch {}
        Start-Sleep -Milliseconds 300
    }
    throw "$Name API did not become ready on port $Port"
}
function Wait-PeerCount([int]$Port,[string]$Name,[int]$Expected) {
    $until=(Get-Date).AddSeconds(30)
    while ((Get-Date) -lt $until) {
        try {
            $health=Invoke-RestMethod -Uri "http://127.0.0.1:$Port/api/health" -TimeoutSec 2
            if ([int]$health.peers -ge $Expected) { return }
        } catch {}
        Start-Sleep -Milliseconds 300
    }
    throw "$Name did not reach $Expected connected peers on RPC port $Port"
}
foreach ($n in $nodes) {
    Test-FreePort $n.P2P "TCP"
    Test-FreePort $n.P2P "UDP"
    Test-FreePort $n.RPC "TCP"
}
try {
    foreach ($n in $nodes) {
        $dir=Join-Path $data $n.Name
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        $out=Join-Path $dir "stdout.log"
        $err=Join-Path $dir "stderr.log"
        $rel="local-testnet/$($n.Name)"
        $procArgs=@(
            "-chain ucn-testnet-1",
            "-db $rel/node.db",
            "-key $rel/node.key",
            "-identity $rel/node.id",
            "-port $($n.P2P)",
            "-rpc 127.0.0.1:$($n.RPC)",
            "-no-browser"
        )
        foreach ($peerName in $n.Peers) {
            $peerPort=($nodes | Where-Object Name -eq $peerName).P2P
            $procArgs += "-peer /ip4/127.0.0.1/tcp/$peerPort/p2p/$($peerIds[$peerName])"
        }
        $p=Start-Process -FilePath $exe -ArgumentList $procArgs -WorkingDirectory $repoRoot -RedirectStandardOutput $out -RedirectStandardError $err -PassThru
        $started.Add([pscustomobject]@{Name=$n.Name;Id=$p.Id;StartTimeUtc=$p.StartTime.ToUniversalTime().ToString("o");P2P=$n.P2P;RPC=$n.RPC;Log=$out})
        $peerIds[$n.Name]=Wait-PeerId $p $out $n.Name
        Wait-Api $n.RPC $n.Name
        Write-Host "$($n.Name): PeerID=$($peerIds[$n.Name]) P2P=$($n.P2P) RPC=$($n.RPC)" -ForegroundColor Green
    }
    foreach ($n in $nodes) { Wait-PeerCount $n.RPC $n.Name 2 }
    $state=Join-Path $data "processes.json"
    $started | ConvertTo-Json -Depth 4 | Set-Content -LiteralPath $state -Encoding UTF8
    Write-Host "Three nodes running. Process list: $state" -ForegroundColor Cyan
    Write-Host "UI/API: http://127.0.0.1:8545/  http://127.0.0.1:8546/  http://127.0.0.1:8547/"
} catch {
    foreach ($entry in $started) { Stop-Process -Id $entry.Id -Force -ErrorAction SilentlyContinue }
    throw
}

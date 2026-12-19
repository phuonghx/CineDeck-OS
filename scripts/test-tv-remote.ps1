# Run the embedded web UI and service on a booted Android TV x86 emulator.
param([string]$Target = "emulator-5554", [int]$Port = 18888)
$ErrorActionPreference = "Stop"
if ($Target -notmatch '^emulator-[0-9]+$') { throw "Choose an Android emulator serial." }

function Invoke-CineDeckTv {
    & adb -s $Target @args
    if ($LASTEXITCODE -ne 0) { throw "ADB failed on $Target ($($args[0]))" }
}

if ((Invoke-CineDeckTv shell getprop sys.boot_completed).Trim() -ne "1" -or
    (Invoke-CineDeckTv shell getprop ro.product.cpu.abi).Trim() -ne "x86") {
    throw "Start a 32-bit x86 Android TV emulator first."
}
$root = Split-Path -Parent $PSScriptRoot
$build = Join-Path $root "launcher/app/build"
$apk = Join-Path $build "outputs/apk/release/app-release.apk"
if (-not (Test-Path -LiteralPath $apk)) { throw "Run ./scripts/deploy-launcher.ps1 -BuildOnly first." }
$binary = Join-Path $build "cinedeck-remote-x86"
$previous = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED
Push-Location (Join-Path $root "remote")
try {
    $env:GOOS = "linux"
    $env:GOARCH = "386"
    $env:CGO_ENABLED = "0"
    & go build -trimpath -ldflags="-s -w" -o $binary .
    if ($LASTEXITCODE -ne 0) { throw "Remote build failed" }
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $previous
    Pop-Location
}

Invoke-CineDeckTv install -r $apk
Invoke-CineDeckTv shell 'for p in $(pidof cinedeck-remote); do if [ $(readlink /proc/$p/exe) = /data/local/tmp/cinedeck-remote ]; then kill $p; fi; done'
Invoke-CineDeckTv push $binary /data/local/tmp/cinedeck-remote
Invoke-CineDeckTv shell chmod 755 /data/local/tmp/cinedeck-remote
Invoke-CineDeckTv shell 'nohup /data/local/tmp/cinedeck-remote -addr 127.0.0.1:8888 -mdns= -key-dev= -mouse-dev= </dev/null >/data/local/tmp/cinedeck.log 2>&1 & sleep 1'
Invoke-CineDeckTv forward "tcp:$Port" tcp:8888
Invoke-CineDeckTv shell am start -W -n dev.cinedeck.os/.MainActivity
$url = "http://127.0.0.1:$Port"
$stats = Invoke-RestMethod "$url/api/stats" -TimeoutSec 10
Write-Host "CineDeck Remote on $($stats.model) at $url"

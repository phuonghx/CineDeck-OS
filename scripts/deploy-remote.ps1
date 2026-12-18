param(
    [string]$Target = "cinedeck.local:5555",
    [switch]$BuildOnly
)
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$remoteDir = Join-Path $root "remote"
$binary = Join-Path $remoteDir "cinedeck-remote-armv7"

function Invoke-CineDeckAdb {
    & adb -s $Target @args
    if ($LASTEXITCODE -ne 0) { throw "ADB failed on $Target ($($args[0]))" }
}

# Scope the cross-compiler environment to the build.
$previous = $env:GOOS, $env:GOARCH, $env:GOARM, $env:CGO_ENABLED
Push-Location $remoteDir
try {
    $env:GOOS = "linux"
    $env:GOARCH = "arm"
    $env:GOARM = "7"
    $env:CGO_ENABLED = "0"
    & go vet ./...
    if ($LASTEXITCODE -ne 0) { throw "Go vet failed" }
    & go build -trimpath -ldflags="-s -w" -o $binary .
    if ($LASTEXITCODE -ne 0) { throw "Remote build failed" }
} finally {
    $env:GOOS, $env:GOARCH, $env:GOARM, $env:CGO_ENABLED = $previous
    Pop-Location
}
if ($BuildOnly) { Write-Host "Built $binary"; return }

& adb connect $Target
if ((Invoke-CineDeckAdb shell getprop ro.product.cpu.abi).Trim() -ne "armeabi-v7a") {
    throw "This installer requires an ARMv7 Android userspace."
}
if ((Invoke-CineDeckAdb shell id -u).Trim() -ne "0") {
    throw "This installer requires an existing root ADB session."
}
$backup = Join-Path $root ("backup-remote-" + (Get-Date -Format "yyyyMMdd-HHmmss-fff"))
New-Item -ItemType Directory -Path $backup | Out-Null
foreach ($path in "/system/bin/cinedeck-remote", "/system/etc/init/cinedeck_remote.rc") {
    if ((Invoke-CineDeckAdb shell "if test -f $path; then echo found; else echo missing; fi").Trim() -eq "found") {
        Invoke-CineDeckAdb pull $path $backup
    }
}
Write-Host "Existing files backed up in $backup"
Invoke-CineDeckAdb push $binary /data/local/tmp/cinedeck-remote
Invoke-CineDeckAdb push (Join-Path $remoteDir "cinedeck_remote.rc") /data/local/tmp/cinedeck_remote.rc

# Stage and verify both files before replacing the installed copies.
$install = @'
set -e
bin=/system/bin/cinedeck-remote
rc=/system/etc/init/cinedeck_remote.rc
grep -q ' / ext4 ro,' /proc/mounts || exit 1
mount -o rw,remount /
trap 'mount -o ro,remount /' EXIT
cp /data/local/tmp/cinedeck-remote "$bin.new"
cp /data/local/tmp/cinedeck_remote.rc "$rc.new"
chmod 755 "$bin.new"
chmod 644 "$rc.new"
chown root:shell "$bin.new"
chown root:root "$rc.new"
chcon u:object_r:system_file:s0 "$bin.new" "$rc.new"
cmp /data/local/tmp/cinedeck-remote "$bin.new"
cmp /data/local/tmp/cinedeck_remote.rc "$rc.new"
mv "$rc.new" "$rc"
mv "$bin.new" "$bin"
sync
if [ "$(getprop init.svc.cinedeck_remote)" = running ]; then
    stop cinedeck_remote
fi
if pidof cinedeck-remote >/dev/null; then
    pkill -x cinedeck-remote
    sleep 1
fi
mount -o ro,remount /
trap - EXIT
if [ -n "$(getprop init.svc.cinedeck_remote)" ]; then
    start cinedeck_remote
    sleep 2
    pidof cinedeck-remote
else
    echo "Reboot to load the new init service."
fi
'@
Invoke-CineDeckAdb shell ($install.Replace("`r", ""))
Invoke-CineDeckAdb shell "grep ' / ext4 ro,' /proc/mounts"

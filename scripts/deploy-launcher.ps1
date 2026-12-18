param(
    [string]$Target = "cinedeck.local:5555",
    [string]$SdkRoot = $env:ANDROID_HOME,
    [string]$JavaHome = $env:JAVA_HOME,
    [switch]$BuildOnly,
    [switch]$SetHome
)
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$launcherDir = Join-Path $root "launcher"

if ($SdkRoot) {
    $env:ANDROID_HOME = $SdkRoot
    $env:ANDROID_SDK_ROOT = $SdkRoot
}
if ($JavaHome) { $env:JAVA_HOME = $JavaHome }
# Gradle reads local.properties first. Preserve any existing developer settings.

Write-Host "=== 1. Building CineDeck Release APK ==="
Push-Location $launcherDir
try {
    & .\gradlew.bat assembleRelease lintRelease --no-daemon
    if ($LASTEXITCODE -ne 0) { throw "Launcher build or lint failed" }
} finally {
    Pop-Location
}

$apk = Join-Path $launcherDir "app\build\outputs\apk\release\app-release.apk"
if ($BuildOnly) { Write-Host "Built $apk"; return }
Write-Host "Installing $apk on $Target"
& adb connect $Target
& adb -s $Target install -r $apk
if ($LASTEXITCODE -ne 0) { throw "Launcher installation failed" }
$component = "dev.cinedeck.os/dev.cinedeck.os.MainActivity"
if ($SetHome) {
    & adb -s $Target shell cmd package set-home-activity $component
    if ($LASTEXITCODE -ne 0) { throw "Cannot set Home on this firmware" }
}
& adb -s $Target shell am start -W -n $component
if ($LASTEXITCODE -ne 0) { throw "Could not launch CineDeck" }

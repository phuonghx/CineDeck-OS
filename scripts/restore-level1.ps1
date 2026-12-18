# Re-enable all Level-1 disabled packages & restore animations on Android TV / Smart Projector
param([string]$Target = "cinedeck.local:5555")
$pkgs = @(
    "com.bkdisplay.screensaver",
    "ai.zalo.kiki.tv",
    "fusion.android.tv.demo",
    "com.mstar.android.media.tests",
    "com.android.traceur",
    "com.android.dreams.basic",
    "com.google.android.partnersetup",
    "com.google.android.configupdater",
    "com.android.wallpaperbackup"
)
foreach ($p in $pkgs) {
    & adb -s $Target shell "pm enable $p"
}
& adb -s $Target shell "settings put global window_animation_scale 1; settings put global transition_animation_scale 1; settings put global animator_duration_scale 1"
Write-Host "Restored all Level-1 packages and animations."

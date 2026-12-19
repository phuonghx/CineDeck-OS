# CineDeck OS · Android TV launcher & projector web remote

[**Download v1.2.0**](https://github.com/phuonghx/CineDeck-OS/releases/tag/v1.2.0) · [Private access with Tailscale](tailscale/README.md) · [**Interactive preview**](https://phuonghx.github.io/CineDeck-OS/) · [Tiếng Việt](README.vi.md) · [Quick start](#quick-start) · [Device reports](https://github.com/phuonghx/CineDeck-OS/issues/new?template=device.md) · [License](LICENSE)

[![CineDeck Android TV launcher running on a Beecube projector alongside its mobile web remote](docs/assets/share.png)](https://phuonghx.github.io/CineDeck-OS/)

CineDeck gives a smart projector a simple home screen and a remote that runs in a phone browser. The launcher is a regular Android app. You can try it without replacing your firmware, rooting the device or installing the optional Go service.

**Start with the launcher** if you want quicker access to HDMI, streaming apps and local media. **Add the remote** if you have a compatible, rooted projector and want phone controls, a trackpad and live system readings.

| Component | What you get | Requirements |
| --- | --- | --- |
| [Launcher](launcher/) | Five-column app grid, D-pad focus, hidden apps and a quick control panel | Android 8.0+ (API 26), installable APK |
| [Web remote](remote/) | Phone controls, text input, links, screenshots and a sleep timer | Privileged Linux ARMv7 daemon, compatible input devices, trusted LAN |
| [Tailscale integration](tailscale/) | Optional userspace networking and Android init example | Separate Tailscale binaries and device-specific system setup |
| [GitHub Pages](https://phuonghx.github.io/CineDeck-OS/) | Explore launcher screenshots and remote views with sample data | Any modern browser, no hardware required |

## See it in action

[![CineDeck home screen showing inputs, entertainment and utility apps with free RAM and temperature](docs/assets/home.png)](docs/assets/home.png)

Use the arrow keys to move the gold highlight. Press **OK** to launch, or hold **OK** for app details, hide/show and uninstall actions. Use the apps icon to reveal hidden items. Select the sliders icon for quick controls. Some firmware intercepts the Menu key.

This preview shows [Remote v1.2.0 · ARMv7](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/cinedeck-remote-v1.2.0-linux-armv7) with sample data. Update both components for the new shortcuts. SmartTube Stable and TizenTube are separate apps. To open YouTube links in SmartTube by default, select it in the Android app chooser and choose **Always**. TizenTube remains available from its own shortcut.

| Remote | Trackpad | Keyboard | System |
| :---: | :---: | :---: | :---: |
| ![D-pad, playback and volume](docs/assets/remote.png) | ![Pointer and D-pad modes](docs/assets/trackpad.png) | ![Keyboard with separate Send and Enter controls](docs/assets/keyboard.png) | ![Inputs and shortcuts](docs/assets/apps.png) |
| Navigate, play and adjust volume. | Move the pointer or swipe to navigate. | Type, send links and press Enter. | Switch inputs and open apps. |

The launcher discovers installed apps. The phone uses a [curated shortcut list](remote/system.go), so some shortcuts may be unavailable on your device. The screenshots show third-party apps installed on the test projector. CineDeck does not include those apps or any media.

<details>
<summary><strong>10 languages · English by default</strong></summary>

Select **EN** in the launcher or the remote. Each stores its preference independently, on the projector or in browser storage. The remote preference is per browser origin. Third-party app labels depend on their language resources.

English · Tiếng Việt · 简体中文 · 日本語 · 한국어 · Español · Français · Deutsch · Português · ไทย

![Language picker navigated with the TV remote](docs/assets/languages.png)
</details>

## Quick start

### Install the prebuilt APK

Download [CineDeck-v1.2.0.apk](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/CineDeck-v1.2.0.apk) and [SHA256SUMS.txt](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/SHA256SUMS.txt). Compare the APK hash using `Get-FileHash CineDeck-v1.2.0.apk` or `sha256sum CineDeck-v1.2.0.apk`. This personal-use build is signed with a development certificate. Follow step 2 below, replacing the APK path with the downloaded file. The remote binary is optional.

### 1. Build the launcher

To build from source, install Git, a JDK (tested with JDK 24), Android SDK Platform 36, Build Tools 36.0.0 and Platform Tools. Set `ANDROID_HOME` to the SDK directory and put `adb` on your PATH. Gradle also reads `launcher/local.properties` if present. Run from the repository root unless a step changes folders.

```sh
git clone https://github.com/phuonghx/CineDeck-OS.git
cd CineDeck-OS
```

**PowerShell**

```powershell
./scripts/deploy-launcher.ps1 -BuildOnly
```

**Linux or macOS**

```sh
cd launcher
./gradlew assembleRelease lintRelease
cd ..
```

Find the APK at `launcher/app/build/outputs/apk/release/app-release.apk`. The [build configuration](launcher/app/build.gradle.kts) defines signing and packaging. The release variant enables R8 and resource shrinking. It uses the local debug signing key for testing. Use a private release key for distribution and keep the same key for future updates. Two developers’ builds may have different signatures.

### 2. Try it before changing Home

Enable ADB on a device you own and authorize your computer. Replace `SERIAL` with the device identifier from the first command. On firmware that already supports network ADB, use `adb connect DEVICE_IP:5555` first.

```sh
adb devices -l
adb -s SERIAL shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME
adb -s SERIAL install -r launcher/app/build/outputs/apk/release/app-release.apk
adb -s SERIAL shell am start -W -n dev.cinedeck.os/.MainActivity
```

Save the original Home component from the second command. Check D-pad navigation and app launching. To make CineDeck the default, press Home and select **CineDeck → Always** if offered. The [PowerShell installer](scripts/deploy-launcher.ps1) also accepts `-Target DEVICE_IP:5555 -SetHome`. Omit `-SetHome` to install and launch only. Android may still request a Home selection.

**Rollback:** Switch to the original Home app in Android settings, verify Home works, then remove CineDeck if desired. Uninstalling deletes its local preferences. Keep the original launcher installed.

## Optional web remote

> [!WARNING]
> The service runs with device privileges and listens on port 8888 without built-in authentication or HTTPS. Anyone with network access to it can operate the projector, capture the screen and change services. Use only on an isolated, trusted network. Never forward the remote or ADB ports to the public internet. The public demo contains static screenshots only.

### Download Remote v1.2.0

[Download the ARMv7 service](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/cinedeck-remote-v1.2.0-linux-armv7) · [Android init configuration](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/cinedeck_remote.rc) · [SHA-256](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/SHA256SUMS.txt)

The service runs on the projector as `/system/bin/cinedeck-remote`. Verify the checksum and firmware compatibility first. The init file is unchanged. Refresh the browser after updating the service. The deployment script below builds from source, so you can skip the binary download if you use the script.

### Keyboard and gestures

Select a text field on the TV first. In **Keyboard**, type with your phone or use the onscreen keys. **Send** inserts the draft. **Enter** inserts any remaining draft and submits once. The TV remote’s **OK** selects the highlighted key on a TV keyboard. To open a link, paste it in the URL field and press **Open**.

The keyboard sends printable ASCII only. For Vietnamese, tap **Remove accents** to review a plain-text version before sending. The top backspace edits the draft. The lower controls delete or insert a space on the TV. Tap **Capture** to check the TV screen, then tap the image to refresh it.

In **Trackpad**, select **D-pad** to swipe between items, tap to select or tap with two fingers for the menu. This mode activates automatically if the service cannot open the mouse device.

### Test locally on Android TV

Start a 32-bit x86 Android TV emulator (API 31) with ADB available. Run these commands from the repository root in PowerShell.

```powershell
./scripts/deploy-launcher.ps1 -BuildOnly
./scripts/test-tv-remote.ps1 -Target emulator-5554
```

Open [the local remote](http://127.0.0.1:18888/) on the host. The script installs the launcher, builds the x86 service and starts it under the Android shell on loopback with ADB forwarding. Run it again after restarting the emulator. This tests navigation, text entry and screen capture. Optical focus, HDMI and other vendor features require projector hardware.

### Build and check compatibility

Use Go 1.22 or newer. The current input writer uses the **32-bit Linux input event layout**. ARM64-only firmware needs a port. Check [input mappings](remote/input.go), vendor activity names and [service configuration](remote/cinedeck_remote.rc) before deploying.

```powershell
adb -s SERIAL shell getprop ro.product.cpu.abi
adb -s SERIAL shell getprop ro.product.model
./scripts/deploy-remote.ps1 -BuildOnly
```

The script runs Go vet and creates `remote/cinedeck-remote-armv7`. A manual cross-build is also available.

```sh
cd remote
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o cinedeck-remote-armv7 .
cd ..
```

### Install on matching firmware only

The [remote installer](scripts/deploy-remote.ps1) is specific to rooted ARMv7 firmware with a read-only ext4 root that supports remounting. It writes to `/system/bin` and `/system/etc/init`. A mismatched init policy or system layout can prevent boot. Have a firmware recovery method and a separate device backup before proceeding. Skip this step on locked or unverified devices.

With an existing root ADB session on a compatible device, run `./scripts/deploy-remote.ps1 -Target DEVICE_IP:5555`. The script saves existing remote files to a timestamped local backup, stages and compares replacements, then remounts read-only. A first install needs a reboot for Android init to load the service. The script does not reboot automatically. Keep backups private.

After Android finishes booting, verify the service and open **http://cinedeck.local:8888** or **http://DEVICE_IP:8888** on the same trusted network. If installed as a browser shortcut, refresh after updates.

```sh
adb -s SERIAL shell getprop init.svc.cinedeck_remote
adb -s SERIAL shell pidof cinedeck-remote
adb -s SERIAL shell pidof dev.cinedeck.os
```

Expected results are `running` and two process IDs. To stop the init service temporarily use `adb -s SERIAL shell stop cinedeck_remote`. To roll back a system install, restore the previous binary and init file from your device backup with their original permissions and SELinux labels, then reboot. The package restoration script in `scripts/` is unrelated to this rollback.

### Private networking

The [Tailscale wrapper](tailscale/start-tailscaled) uses userspace networking, a local socket and a 32 MiB Go memory target. The repository includes no Tailscale binaries or credentials. Review the [init file](tailscale/tailscaled.rc) and network access policy separately. Adding a private tunnel does not disable the daemon’s LAN listener.

## What we tested

| Check | Observed on Beecube X2 Max |
| --- | --- |
| Hardware | Android 9, ARMv7, 1 GB RAM, 1920 × 1080 output |
| Launcher build | 72,223 bytes (about 71 KiB) for v1.2.0 |
| Reboot | Android selected CineDeck as Home and init started the remote |
| Runtime | 13 successful stats checks over about two minutes after reconnecting |
| Phone UI | WebSocket connected, 10 language options, four remote views |
| Known behavior | Android force-stopped Home once while opening vendor settings after boot. Home returned in about three seconds. A second test did not reproduce it. |

These are single-device observations. APK size varies with signing and tools. Long-term reliability and hardware keys on other models have not been verified.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Temperature or RAM shows a dash | The launcher reads the local service at `127.0.0.1:8888`. Check service status and sensor support. |
| Remote page cannot load | Try the device IP, verify the same Wi-Fi network and check whether client isolation blocks access. |
| Page works but keys do nothing | Verify input permissions, event devices and the vendor key layout. Focus and HDMI keys are model-specific. |
| Install reports a signature mismatch | Use the original signing key. Back up preferences before considering a clean install. |
| Menu opens Android settings | Use the sliders icon in the top row to open CineDeck controls. |

## Contribute

[Share a device report](https://github.com/phuonghx/CineDeck-OS/issues/new?template=device.md) with your Android version, CPU ABI and which controls worked. Remove network addresses, account details and identifiers from logs or screenshots. For localization, keep [Android resources](launcher/app/src/main/res/) and [web translations](remote/web/languages.js) aligned. Run both build-only commands before proposing changes.

If CineDeck works on your projector, a GitHub star or a device report helps other owners find it.

[Website build and discovery](site/README.md) · [Release metadata](docs/release.json)

## License

Copyright © 2026 phuonghx. [CineDeck Non-Commercial Attribution License v1.0](LICENSE). Personal and non-commercial use requires attribution, retention of the license and marking modifications. Commercial use, resale and OEM bundling require a separate written agreement. [Contact the author](https://github.com/phuonghx).

Required attribution for derivatives: Based on CineDeck by phuonghx (https://github.com/phuonghx/CineDeck-OS)

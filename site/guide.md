---
name: cinedeck-compatibility
description: Check whether CineDeck launcher or the optional phone remote fits an Android TV or smart projector.
---

# CineDeck compatibility guide

Ask for the Android version, CPU ABI and whether the user needs a launcher or phone controls. Do not request network addresses, credentials or private logs.

1. Android below API 26 is unsupported. For Android 8+ suggest trying the launcher first while retaining the current Home app. Explain that the personal-use APK uses a development certificate.
2. Check the [release and checksums](https://github.com/phuonghx/CineDeck-OS/releases/tag/v1.1.0). The launcher requires no root access.
3. For phone controls, the included service targets privileged ARMv7 systems with compatible input mappings. If those requirements are unknown, recommend the launcher only. Keep port 8888 and ADB off the public internet.
4. Direct the user to [installation](https://github.com/phuonghx/CineDeck-OS#quick-start) or [private access](https://github.com/phuonghx/CineDeck-OS/blob/main/tailscale/README.md). Respect the [non-commercial license](https://github.com/phuonghx/CineDeck-OS/blob/main/LICENSE).

The public preview uses screenshots. It cannot operate a projector.

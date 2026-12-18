# Private access to CineDeck with Tailscale Serve

[Tiếng Việt](README.vi.md) · [CineDeck setup](../README.md) · [Official Serve guide](https://tailscale.com/kb/1312/serve)

Use this optional setup to operate your **own** projector from a phone on your tailnet. You do not need Tailscale to use the launcher or the local web remote. The service uses Tailscale’s Linux binaries in [userspace networking mode](https://tailscale.com/kb/1112/userspace-networking) on compatible rooted Android firmware.

```text
Authorized phone  →  Tailscale Serve (HTTPS / WSS, 443)
                  →  http://127.0.0.1:8888 on the projector
                  →  CineDeck Remote
```

> [!IMPORTANT]
> Serve provides a private route. CineDeck’s default `:8888` listener still accepts LAN clients without sign-in. Use an isolated network, or change `-addr :8888` to `-addr 127.0.0.1:8888` and `-mdns cinedeck` to `-mdns ""` in the [remote service](../remote/cinedeck_remote.rc) **before installation** for tailnet-only access. Direct phone access over LAN will then stop. The launcher can still use loopback. Do not use Funnel or forward ports 8888 or 5555.

## 1. Confirm prerequisites

- Verify the web remote is working before adding a tunnel. Check `adb -s SERIAL shell getprop init.svc.cinedeck_remote`. Replace `SERIAL` throughout with the output of `adb devices -l`.
- Install [Tailscale](https://tailscale.com/download) on your phone, sign in and enable its VPN. Choose a non-sensitive machine name. [HTTPS certificate names appear in public certificate transparency logs](https://tailscale.com/kb/1153/enabling-https).
- Use a tailnet you administer. Enable MagicDNS and HTTPS certificates in the [DNS settings](https://login.tailscale.com/admin/dns). Review existing [grants](https://tailscale.com/kb/1324/grants) and ACLs. Only trusted operators should have TCP 443 access to this projector. A narrow grant does not cancel broader permissions.
- The example uses Linux ARM static binaries on an ARMv7 Beecube X2 Max. It requires a compatible Android init policy, root and recovery access. The supplied `u:r:su:s0` label is device-specific. Never relax SELinux globally to make the example run.

## 2. Check for an existing installation first

```sh
adb -s SERIAL shell getprop ro.product.cpu.abi
adb -s SERIAL shell getprop init.svc.tailscaled
adb -s SERIAL shell /system/bin/tailscale version
adb -s SERIAL shell id
```

If the service is already running, **skip installation**. Use the matching local socket and inspect its configuration in step 4. An ordinary ADB shell may be denied access even when the service is healthy. Use an authorized administrative shell. Do not change the socket or state directory to world-readable permissions.

## 3. Prepare a new installation

On your computer, use the matching static archive from [Tailscale stable packages](https://pkgs.tailscale.com/stable/). Example for the reference device with version 1.106.6, from the repository root in PowerShell. Verify the archive against the publisher’s checksum before extracting. Keep the CLI and daemon at the same version.

```powershell
$version = "1.106.6"
$archive = "tailscale_${version}_arm.tgz"
$url = "https://pkgs.tailscale.com/stable/$archive"
Invoke-WebRequest $url -OutFile $archive
$expected = ((Invoke-RestMethod "$url.sha256").Trim() -split '\s+')[0]
if ((Get-FileHash $archive -Algorithm SHA256).Hash -ne $expected) { throw "Checksum mismatch" }
tar -xzf $archive -C tailscale
$dir = "tailscale/tailscale_${version}_arm"
adb -s SERIAL push "$dir/tailscale" /data/local/tmp/tailscale
adb -s SERIAL push "$dir/tailscaled" /data/local/tmp/tailscaled
adb -s SERIAL push tailscale/start-tailscaled /data/local/tmp/start-tailscaled
adb -s SERIAL push tailscale/tailscaled.rc /data/local/tmp/tailscaled.rc
```

Staging does not change the system partition. Before installing, back up the firmware and existing files privately. Use your device’s supported installation method to place these files in its system image. Do not overwrite a working installation. Devices with verified boot, different partitions or locked firmware may require a different integration.

| Staged file | Destination | Owner | Mode |
| --- | --- | --- | --- |
| tailscale | /system/bin/tailscale | root:shell | 0755 |
| tailscaled | /system/bin/tailscaled | root:shell | 0755 |
| start-tailscaled | /system/bin/start-tailscaled | root:shell | 0755 |
| tailscaled.rc | /system/etc/init/tailscaled.rc | root:root | 0644 |

Use LF endings, the firmware’s correct file labels and read-only system mounts after installation. For a fresh install, create a private state directory from the projector’s administrative shell before first start.

```sh
mkdir -p /data/local/tailscale
chown root:root /data/local/tailscale
chmod 700 /data/local/tailscale
```

Reboot once for Android init to read [tailscaled.rc](tailscaled.rc). At boot completion it starts [the wrapper](start-tailscaled), which sets the Android CA path, a 32 MiB Go memory target, temporary files and state under `/data/local/tailscale`. The target is not a hard memory cap. Never publish or clone the state directory.

## 4. Connect and configure Serve

Run the next commands **on the projector** in a privileged shell. Recreate this helper each time you open a new shell.

```sh
ts() { /system/bin/tailscale --socket=/data/local/tailscale/tailscaled.sock "$@"; }
getprop init.svc.tailscaled
ts status
ts serve status
```

For a new node only, use the command below. Follow the one-time sign-in link privately, approve the device if required, and verify its name in [Machines](https://login.tailscale.com/admin/machines). These flags keep Android’s DNS and routing settings separate from this userspace setup.

```sh
ts up --hostname=cinedeck --accept-dns=false --accept-routes=false --netfilter-mode=off
ts ip -4
```

If HTTPS 443 is already in use, review the existing routes before making changes. On a dedicated node with the port free, start the background proxy.

```sh
ts serve --bg --https=443 http://127.0.0.1:8888
ts serve status
```

Use the **exact HTTPS URL** printed by Serve, such as `https://cinedeck.example.ts.net/`. The phone must be signed in to an authorized tailnet account. Use HTTPS without appending `:8888`. The web remote automatically uses WSS on HTTPS. See the [Serve CLI reference](https://tailscale.com/kb/1242/tailscale-serve).

## 5. Verify, diagnose and undo

1. On the phone, turn off Wi-Fi, keep Tailscale connected and open the Serve URL over mobile data. Check for a green connection dot, changing RAM readings and working arrow keys.
2. Reboot at a convenient time. Check both init services, then repeat `ts status` and `ts serve status`. Background Serve configuration requires persistent node state.
3. If the proxy returns 502, check the remote process and its port. For DNS or certificate failures check device time, MagicDNS, HTTPS and the full hostname. If only controls fail, check WebSocket connectivity and the firmware’s input mappings.
4. Remove only this route with `ts serve --https=443 http://127.0.0.1:8888 off`, then check `ts serve status`. Avoid resetting unrelated services.
5. To disconnect the whole node, use `ts down` from a local console. For retirement, log out and remove the device from your admin console. Disconnecting a node can end your remote session.

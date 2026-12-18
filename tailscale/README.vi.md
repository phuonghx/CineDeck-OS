# Điều khiển CineDeck từ xa bằng Tailscale Serve

[English](README.md) · [Cài CineDeck](../README.vi.md) · [Tài liệu Serve](https://tailscale.com/kb/1312/serve)

Bạn có thể dùng điện thoại qua 4G hoặc 5G để điều khiển máy chiếu của mình. Điện thoại kết nối đến Tailscale Serve qua HTTPS và WebSocket bảo mật trên cổng 443. Serve chuyển yêu cầu đến CineDeck Remote tại `http://127.0.0.1:8888` trong máy chiếu. Không cần cài Tailscale nếu bạn chỉ dùng launcher hoặc remote nội bộ.

> [!IMPORTANT]
> Cấu hình remote mặc định vẫn cho phép truy cập không cần đăng nhập qua LAN ở cổng 8888. Nếu chỉ muốn dùng Tailscale, đổi `-addr :8888` thành `-addr 127.0.0.1:8888` và `-mdns cinedeck` thành `-mdns ""` trong [cinedeck_remote.rc](../remote/cinedeck_remote.rc) trước khi cài. Khi đó điện thoại cần Tailscale, kể cả ở nhà. Launcher vẫn đọc được dữ liệu qua loopback. Không dùng Funnel và không chuyển tiếp cổng 8888 hay 5555 ra Internet.

## 1. Kiểm tra máy chiếu

Thay `SERIAL` bằng mã trong `adb devices -l`. Kiểm tra remote nội bộ trước khi thiết lập đường hầm.

```sh
adb -s SERIAL shell getprop ro.product.cpu.abi
adb -s SERIAL shell getprop init.svc.cinedeck_remote
adb -s SERIAL shell getprop init.svc.tailscaled
adb -s SERIAL shell /system/bin/tailscale version
adb -s SERIAL shell id
```

Nếu `tailscaled` đã hiện `running`, bỏ qua phần cài binary và kiểm tra cấu hình hiện tại ở bước 4. ADB thông thường có thể báo `permission denied` khi đọc socket do thư mục chỉ cho root truy cập. Dùng phiên quản trị hợp lệ của thiết bị. Không mở quyền đọc cho người dùng khác.

## 2. Chuẩn bị tài khoản và quyền

1. [Cài Tailscale](https://tailscale.com/download) trên điện thoại, đăng nhập và cho phép kết nối VPN.
2. Trong [DNS](https://login.tailscale.com/admin/dns) của tailnet bạn quản lý, bật MagicDNS và HTTPS Certificates. Chọn tên máy không chứa thông tin riêng tư vì [tên miền chứng chỉ được ghi công khai](https://tailscale.com/kb/1153/enabling-https).
3. Xem lại [grants và ACL](https://tailscale.com/kb/1324/grants). Chỉ cho phép người cần điều khiển máy chiếu đến TCP 443. Quy tắc hẹp không loại bỏ quyền rộng đã cấp trước đó.
4. Chuẩn bị quyền root, bản sao lưu firmware và cách khôi phục nếu máy không khởi động. Ví dụ dùng Linux ARM 32 bit trên Beecube X2 Max. Chính sách init và nhãn `u:r:su:s0` phụ thuộc firmware. Không hạ bảo vệ SELinux toàn hệ thống.

## 3. Cài mới trên firmware phù hợp

Tải bản Linux tĩnh đúng CPU từ [kho Tailscale chính thức](https://pkgs.tailscale.com/stable/). Ví dụ PowerShell bên dưới dùng phiên bản 1.106.6 cho ARMv7, chạy từ thư mục gốc repo. Thay `SERIAL` trước khi chạy.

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

Các lệnh trên mới đưa tệp vào thư mục tạm. Sao lưu riêng các tệp cũ trước khi cài. Dùng phương thức tích hợp hệ thống được firmware hỗ trợ để đưa bốn tệp vào đúng vị trí. Không áp dụng cách remount của máy khác lên thiết bị khóa phân vùng hoặc dùng Verified Boot.

| Tệp | Vị trí đích | Chủ sở hữu | Quyền |
| --- | --- | --- | --- |
| tailscale | /system/bin/tailscale | root:shell | 0755 |
| tailscaled | /system/bin/tailscaled | root:shell | 0755 |
| start-tailscaled | /system/bin/start-tailscaled | root:shell | 0755 |
| tailscaled.rc | /system/etc/init/tailscaled.rc | root:root | 0644 |

Giữ định dạng LF, nhãn SELinux đúng với firmware và trả phân vùng hệ thống về chỉ đọc sau cài đặt. Trước lần chạy đầu, tạo thư mục riêng bằng shell quản trị trên máy chiếu.

```sh
mkdir -p /data/local/tailscale
chown root:root /data/local/tailscale
chmod 700 /data/local/tailscale
```

Khởi động lại để Android đọc [tailscaled.rc](tailscaled.rc). [Script khởi chạy](start-tailscaled) dùng [userspace networking](https://tailscale.com/kb/1112/userspace-networking), kho CA Android và mục tiêu bộ nhớ Go 32 MiB. Đây không phải giới hạn RAM cứng. Thư mục trạng thái chứa danh tính thiết bị, không gửi cho người khác hoặc đưa vào Git.

## 4. Đăng nhập và bật Serve

Chạy trong **shell quản trị của máy chiếu**. Khai báo lại hàm `ts` mỗi khi mở phiên shell mới.

```sh
ts() { /system/bin/tailscale --socket=/data/local/tailscale/tailscaled.sock "$@"; }
getprop init.svc.tailscaled
ts status
ts serve status
```

Nếu chưa đăng nhập, chạy lệnh sau, mở riêng liên kết xác nhận và duyệt máy trong [Machines](https://login.tailscale.com/admin/machines) nếu cần. Không công khai liên kết xác nhận. Tùy chọn này giữ DNS của Android và không nhận tuyến mạng con.

```sh
ts up --hostname=cinedeck --accept-dns=false --accept-routes=false --netfilter-mode=off
ts ip -4
```

Nếu máy đã phục vụ ứng dụng khác trên cổng 443, kiểm tra cấu hình trước khi thay đổi. Trên máy dành riêng cho CineDeck và còn trống cổng 443, chạy như sau.

```sh
ts serve --bg --https=443 http://127.0.0.1:8888
ts serve status
```

Mở **đúng URL HTTPS** mà Serve trả về, ví dụ `https://cinedeck.example.ts.net/`. Không thêm `:8888`. Trang remote tự chuyển sang WSS khi dùng HTTPS. Xem [cú pháp Serve](https://tailscale.com/kb/1242/tailscale-serve).

## 5. Xác minh và khôi phục

- **Kiểm tra từ xa** bằng cách tắt Wi-Fi điện thoại, giữ Tailscale hoạt động và mở URL bằng dữ liệu di động. Kiểm tra chấm xanh, RAM và phím điều hướng.
- **Sau reboot**, kiểm tra hai dịch vụ init, chạy lại `ts status` và `ts serve status`. Serve chạy nền cần giữ nguyên thư mục trạng thái.
- **Lỗi 502** thường cần kiểm tra tiến trình remote và cổng 8888. Nếu lỗi chứng chỉ, kiểm tra giờ máy, tên miền đầy đủ, MagicDNS và HTTPS. Nếu trang mở nhưng không điều khiển được, kiểm tra WebSocket và mã phím.
- **Tắt riêng đường dẫn CineDeck** bằng `ts serve --https=443 http://127.0.0.1:8888 off`, sau đó xem `ts serve status`. Tránh xóa toàn bộ cấu hình Serve khi có dịch vụ khác.
- **Ngắt toàn bộ máy khỏi tailnet** bằng `ts down` từ console cục bộ. Lệnh này có thể ngắt phiên điều khiển từ xa. Khi thanh lý máy, đăng xuất và xóa thiết bị trong trang quản trị.

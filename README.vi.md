# CineDeck OS · Launcher Android TV và điều khiển máy chiếu

[**Tải v1.2.0**](https://github.com/phuonghx/CineDeck-OS/releases/tag/v1.2.0) · [Hướng dẫn Tailscale](tailscale/README.vi.md) · [English](README.md) · [Xem demo](https://phuonghx.github.io/CineDeck-OS/vi/) · [Báo cáo thiết bị](https://github.com/phuonghx/CineDeck-OS/issues/new?template=device.md) · [Giấy phép](LICENSE)

[![Màn hình chính và điều khiển trên điện thoại của CineDeck](docs/assets/share.png)](https://phuonghx.github.io/CineDeck-OS/vi/)

CineDeck đưa nguồn phát, phim và ứng dụng lên cùng một màn hình. Bạn có thể cài riêng launcher như một ứng dụng Android thông thường, giữ nguyên firmware và launcher gốc. Nếu máy chiếu hỗ trợ quyền hệ thống, bạn có thể cài thêm web remote để điều khiển bằng điện thoại.

## Trải nghiệm

![Màn hình chính trên Beecube X2 Max](docs/assets/home.png)

- **Màn hình chính** chia ứng dụng thành ba nhóm. Dùng phím điều hướng để di chuyển viền vàng, bấm OK để mở ứng dụng hoặc giữ OK để ẩn, hiện, xem thông tin hay gỡ ứng dụng.
- **Thanh trạng thái** chỉ hiển thị logo, nhiệt độ và RAM trống. Hai số liệu cần dịch vụ remote chạy trên máy chiếu.
- **Bảng điều khiển** mở bằng biểu tượng thanh trượt ở góc trên. Một số firmware dùng phím Menu để mở cài đặt riêng.
- **Ngôn ngữ** mặc định là tiếng Anh. Chọn EN để chuyển giữa tiếng Anh, Việt, Trung giản thể, Nhật, Hàn, Tây Ban Nha, Pháp, Đức, Bồ Đào Nha và Thái. Launcher và trình duyệt lưu lựa chọn độc lập.

Ảnh minh họa [Remote v1.2.0 · ARMv7](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/cinedeck-remote-v1.2.0-linux-armv7) dùng dữ liệu mẫu. Cập nhật cả launcher và remote để dùng phím tắt mới. Bạn cần cài riêng SmartTube Stable và TizenTube. Để mặc định mở liên kết YouTube bằng SmartTube, chọn SmartTube rồi chọn **Luôn luôn** trong hộp chọn của Android. Bạn vẫn có thể mở TizenTube bằng phím tắt riêng.

| Điều khiển | Bàn di | Bàn phím | Hệ thống |
| :---: | :---: | :---: | :---: |
| ![Điều hướng và âm lượng](docs/assets/screens/vi-remote.webp) | ![Bàn di và D-pad](docs/assets/screens/vi-trackpad.webp) | ![Bàn phím có nút Gửi và Enter riêng](docs/assets/screens/vi-keyboard.webp) | ![Nguồn phát và ứng dụng](docs/assets/screens/vi-apps.webp) |
| Điều hướng, phát phim và chỉnh âm lượng | Di chuột hoặc vuốt để điều hướng | Nhập chữ, gửi liên kết và nhấn Enter | Chuyển nguồn phát và mở ứng dụng |

Launcher tự tìm ứng dụng đã cài. Web remote dùng [danh sách phím tắt có sẵn](remote/system.go). Các ứng dụng bên thứ ba trong ảnh thuộc máy thử nghiệm và không đi kèm CineDeck.

## Cài thử launcher

Nếu tự build từ mã nguồn, cần Git, JDK 24, Android SDK Platform 36, Build Tools 36.0.0 và Platform Tools. Đặt biến môi trường `ANDROID_HOME` đến Android SDK, thêm `adb` vào PATH. Nếu đã có `launcher/local.properties`, hãy kiểm tra đường dẫn SDK trong đó.

### Dùng bản dựng sẵn

Tải [CineDeck-v1.2.0.apk](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/CineDeck-v1.2.0.apk) và [SHA256SUMS.txt](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/SHA256SUMS.txt). Đối chiếu mã SHA-256 bằng `Get-FileHash CineDeck-v1.2.0.apk` trên PowerShell. Bản dùng cá nhân này ký bằng chứng chỉ phát triển. Chuyển thẳng đến bước 2 và thay đường dẫn APK bằng tệp vừa tải. Không bắt buộc cài remote.

### 1. Tải mã và build

```powershell
git clone https://github.com/phuonghx/CineDeck-OS.git
cd CineDeck-OS
./scripts/deploy-launcher.ps1 -BuildOnly
```

Trên Linux hoặc macOS, chạy `./gradlew assembleRelease lintRelease` trong thư mục `launcher`, sau đó quay về thư mục gốc. APK nằm ở `launcher/app/build/outputs/apk/release/app-release.apk`. Cấu hình hiện tại ký bằng khóa debug cục bộ để thử nghiệm. Khi phân phối, cần dùng khóa phát hành riêng và giữ khóa cho các bản cập nhật.

### 2. Kiểm tra thiết bị và cài đặt

Bật ADB và cho phép máy tính kết nối. Nếu firmware đã hỗ trợ ADB qua mạng, chạy `adb connect DEVICE_IP:5555`. Thay `SERIAL` bằng mã thiết bị trong kết quả lệnh đầu tiên. Ghi lại launcher gốc từ lệnh thứ hai.

```sh
adb devices -l
adb -s SERIAL shell cmd package resolve-activity --brief -a android.intent.action.MAIN -c android.intent.category.HOME
adb -s SERIAL install -r launcher/app/build/outputs/apk/release/app-release.apk
adb -s SERIAL shell am start -W -n dev.cinedeck.os/.MainActivity
```

Kiểm tra thao tác bằng remote vật lý. Khi đã hài lòng, nhấn Home và chọn **CineDeck → Luôn luôn** nếu Android hiển thị hộp thoại. Với PowerShell có thể dùng `./scripts/deploy-launcher.ps1 -Target DEVICE_IP:5555 -SetHome`. Bỏ `-SetHome` để chỉ cài và mở ứng dụng.

**Khôi phục** bằng cách chọn lại launcher ban đầu trong phần ứng dụng mặc định của Android. Kiểm tra phím Home trước khi gỡ CineDeck. Việc gỡ ứng dụng sẽ xóa tùy chọn cá nhân của launcher.

## Cài web remote tùy chọn

> [!WARNING]
> Dịch vụ chạy với quyền hệ thống, chưa có đăng nhập hay HTTPS tích hợp. Thiết bị truy cập được cổng 8888 có thể điều khiển nguồn, chụp màn hình và thay đổi dịch vụ. Chỉ dùng trên mạng riêng đáng tin cậy, có cách ly phù hợp. Không mở cổng ADB hoặc remote ra Internet.

### Tải Remote v1.2.0

[Tải remote ARMv7](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/cinedeck-remote-v1.2.0-linux-armv7) · [Cấu hình init](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/cinedeck_remote.rc) · [SHA-256](https://github.com/phuonghx/CineDeck-OS/releases/download/v1.2.0/SHA256SUMS.txt)

Dịch vụ chạy trên máy chiếu. Tên tệp khi cài là `/system/bin/cinedeck-remote`. Kiểm tra SHA-256 và khả năng tương thích trước khi cài. Cấu hình init giữ nguyên. Tải lại trang trên điện thoại sau khi cập nhật dịch vụ. Script triển khai bên dưới tự biên dịch từ mã nguồn nên không cần tải tệp thực thi riêng.

### Nhập văn bản và điều hướng

Chọn ô nhập trên TV, sau đó mở **Bàn phím** trên remote. **Gửi** chỉ chèn nội dung. **Enter** gửi phần còn lại và xác nhận một lần. Phím **OK** trên D-pad vẫn chọn ký tự đang được tô sáng. Muốn mở thẳng liên kết, dán vào ô liên kết rồi nhấn **Mở**.

Remote hỗ trợ ký tự ASCII in được. Khi gõ tiếng Việt, chọn **Bỏ dấu** để xem trước nội dung. Phím ⌫ cạnh các chữ cái sửa bản nháp. Nút xóa ở hàng bên dưới tác động lên TV. Nhấn **Chụp** để xem màn hình TV và chạm vào ảnh để cập nhật.

Trong **Bàn di**, chọn **D-pad** để vuốt điều hướng, chạm một ngón để chọn và hai ngón để mở menu. Chế độ này tự bật nếu dịch vụ không mở được thiết bị chuột.

### 1. Kiểm tra trước khi cài

Cần Go 1.22 trở lên. Trình điều khiển hiện ghi sự kiện theo cấu trúc Linux 32 bit. Không dùng trực tiếp trên firmware chỉ hỗ trợ ARM64. Hãy kiểm tra [mã phím](remote/input.go), thiết bị nhập, tên ứng dụng và [cấu hình init](remote/cinedeck_remote.rc) của máy.

```powershell
adb -s SERIAL shell getprop ro.product.cpu.abi
adb -s SERIAL shell getprop ro.product.model
./scripts/deploy-remote.ps1 -BuildOnly
```

Lệnh trên chạy Go vet và tạo `remote/cinedeck-remote-armv7`, chưa thay đổi máy chiếu.

### 2. Triển khai trên firmware tương thích

[Script remote](scripts/deploy-remote.ps1) cần phiên ADB có quyền root, Android ARMv7 và phân vùng gốc ext4 chỉ đọc cho phép remount. Script thay đổi `/system/bin` và `/system/etc/init`. Cấu hình sai có thể làm thiết bị không khởi động. Chuẩn bị bản sao lưu riêng và phương án khôi phục firmware trước khi chạy. Bỏ qua bước này nếu chưa xác minh được cấu hình.

```powershell
./scripts/deploy-remote.ps1 -Target DEVICE_IP:5555
```

Script sao lưu tệp cũ vào thư mục `backup-remote-*`, so sánh tệp mới trước khi thay thế và trả phân vùng về chế độ chỉ đọc. Lần cài đầu cần khởi động lại để Android nạp dịch vụ. Script không tự reboot.

### 3. Kiểm tra sau khởi động

```sh
adb -s SERIAL shell getprop init.svc.cinedeck_remote
adb -s SERIAL shell pidof cinedeck-remote
adb -s SERIAL shell pidof dev.cinedeck.os
```

Kết quả mong đợi là `running` và hai mã tiến trình. Trên điện thoại cùng mạng, mở **http://cinedeck.local:8888** hoặc **http://DEVICE_IP:8888**. Trang GitHub Pages chỉ trình diễn bằng ảnh, không điều khiển thiết bị.

Có thể tạm dừng bằng `adb -s SERIAL shell stop cinedeck_remote`. Để khôi phục bản cũ, phục hồi binary và tệp init từ bản sao lưu thiết bị, giữ quyền và nhãn SELinux ban đầu rồi khởi động lại. Script `restore-level1.ps1` chỉ bật lại một số gói hệ thống và hiệu ứng, không khôi phục remote.

[Tailscale](tailscale/) là phần tùy chọn, dùng chế độ userspace. Repo không kèm binary hay thông tin đăng nhập. Đường hầm riêng không tự đóng cổng remote trên mạng LAN.

## Kết quả thử nghiệm và giới hạn

| Hạng mục | Kết quả trên Beecube X2 Max |
| --- | --- |
| Thiết bị | Android 9, ARMv7, RAM 1 GB, 1920 × 1080 |
| APK v1.2.0 | 72.223 byte, khoảng 71 KiB |
| Khởi động lại | CineDeck tự mở làm Home, dịch vụ remote tự chạy |
| Web remote | WebSocket hoạt động, 13 lần đọc trạng thái thành công trong khoảng hai phút |
| Điểm cần lưu ý | Android từng buộc dừng launcher khi mở cài đặt của hãng ngay sau khởi động. CineDeck tự mở lại sau khoảng 3 giây. Lần thử thứ hai không gặp lại. |

Kết quả này từ một thiết bị. Chưa kiểm chứng độ ổn định dài hạn, phím lấy nét, HDMI hay khả năng tương thích với mọi firmware.

## Xử lý nhanh

- **Không hiện nhiệt độ hoặc RAM** — kiểm tra dịch vụ cục bộ tại `127.0.0.1:8888` và cảm biến của máy.
- **Không mở được remote** — thử địa chỉ IP thay cho tên miền nội bộ. Kiểm tra Wi-Fi và chế độ cách ly thiết bị.
- **Giao diện mở nhưng phím không chạy** — kiểm tra quyền truy cập thiết bị nhập và mã phím của firmware.
- **Không thể cài đè APK** — kiểm tra chữ ký. Ưu tiên build bằng đúng khóa cũ để giữ dữ liệu.

## Đóng góp và giấy phép

[Gửi báo cáo tương thích](https://github.com/phuonghx/CineDeck-OS/issues/new?template=device.md) kèm model, Android, CPU ABI và các chức năng đã thử. Hãy xóa thông tin cá nhân, địa chỉ mạng và mã thiết bị khỏi ảnh hoặc nhật ký trước khi đăng.

© 2026 phuonghx. [Giấy phép CineDeck Non-Commercial Attribution v1.0](LICENSE) cho phép sử dụng cá nhân và phi thương mại theo điều kiện ghi nguồn, giữ giấy phép và nêu rõ thay đổi. Kinh doanh, bán lại hoặc tích hợp OEM cần thỏa thuận bằng văn bản với [tác giả](https://github.com/phuonghx).

Dòng ghi nguồn cho bản phái sinh: Based on CineDeck by phuonghx (https://github.com/phuonghx/CineDeck-OS)

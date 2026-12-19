package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type AppEntry struct {
	ID       string `json:"id"`
	Group    string `json:"group"`
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	Package  string `json:"pkg"`
	Activity string `json:"activity,omitempty"`
}

// Default quick apps grouped to match CineDeck OS (compatible with Android TV & Smart Projectors)
var quickApps = []AppEntry{
	// Group 1: Trình chiếu & Nguồn phát
	{ID: "hdmi", Group: "proj", Name: "Live TV / HDMI", Icon: "hdmi", Color: "#06b6d4", Package: "com.mediatek.wwtv.tvcenter", Activity: "com.mediatek.wwtv.tvcenter.nav.TurnkeyUiMainActivity"},
	{ID: "files", Group: "proj", Name: "USB / Đa phương tiện", Icon: "folder", Color: "#38bdf8", Package: "com.ntech.localmedia", Activity: "com.ntech.localmedia.MainActivity"},
	{ID: "airplay", Group: "proj", Name: "AirPlay / iOS", Icon: "cast", Color: "#ec4899", Package: "com.airplay.mirror", Activity: "com.airplay.mirror.activities.MainActivity"},
	{ID: "cast", Group: "proj", Name: "Chiếu màn hình", Icon: "cast", Color: "#14b8a6", Package: "com.bk.cast", Activity: "com.bk.cast.guide.GuideCastActivity"},
	{ID: "display_settings", Group: "proj", Name: "Cài đặt Hình ảnh", Icon: "projector", Color: "#f5a524", Package: "com.bkdisplay.settings", Activity: "com.bkdisplay.settings.ui.MainPage"},
	{ID: "launcher", Group: "proj", Name: "CineDeck Home", Icon: "home", Color: "#fbbf24", Package: "dev.cinedeck.os", Activity: "dev.cinedeck.os.MainActivity"},

	// Group 2: Xem phim & Giải trí
	{ID: "youtube", Group: "media", Name: "SmartTube", Icon: "play", Color: "#ef4444", Package: "org.smarttube.stable", Activity: "com.liskovsoft.smartyoutubetv2.tv.ui.main.SplashActivity"},
	{ID: "tizentube", Group: "media", Name: "TizenTube", Icon: "play", Color: "#14b8a6", Package: "io.gh.reisxd.tizentube.cobalt", Activity: "dev.cobalt.app.MainActivity"},
	{ID: "netflix", Group: "media", Name: "Netflix", Icon: "spark", Color: "#e50914", Package: "com.netflix.mediaclient"},
	{ID: "vtvgo", Group: "media", Name: "VTVgo TV", Icon: "tv", Color: "#3b82f6", Package: "vn.vtv.vtvgotv"},
	{ID: "monstertv", Group: "media", Name: "Monster TV", Icon: "film", Color: "#22c55e", Package: "com.quang.monstertv", Activity: "com.quang.monstertv.MainActivity"},
	{ID: "moviefinder", Group: "media", Name: "HD Online", Icon: "clapper", Color: "#f59e0b", Package: "com.bda.moviefinder", Activity: "com.bda.moviefinder.SplashActivity"},

	// Group 3: Ứng dụng cài thêm & Tiện ích
	{ID: "tvbro", Group: "util", Name: "TV Bro (Gecko)", Icon: "globe", Color: "#38bdf8", Package: "com.phlox.tvwebbrowser.gecko", Activity: "com.phlox.tvwebbrowser.activity.main.MainActivity"},
	{ID: "browser", Group: "util", Name: "Trình duyệt gốc", Icon: "globe", Color: "#64748b", Package: "com.internet.tvbrowser", Activity: "com.internet.tvbrowser.MainActivity"},
	{ID: "android_settings", Group: "util", Name: "Cài đặt Android", Icon: "sliders", Color: "#94a3b8", Package: "com.android.tv.settings"},
	{ID: "playstore", Group: "util", Name: "Google Play", Icon: "bag", Color: "#22c55e", Package: "com.android.vending", Activity: "com.google.android.finsky.tvmainactivity.TvMainActivity"},
	{ID: "activity_launcher", Group: "util", Name: "Activity Launcher", Icon: "sliders", Color: "#a78bfa", Package: "de.szalkowski.activitylauncher.oss"},
}

type SystemStats struct {
	Model          string  `json:"model"`
	IP             string  `json:"ip"`
	TempC          float64 `json:"temp_c"`
	MemTotalMB     int     `json:"mem_total_mb"`
	MemAvailMB     int     `json:"mem_avail_mb"`
	UptimeSec      int64   `json:"uptime_sec"`
	Volume         int     `json:"volume"`
	VolumeMax      int     `json:"volume_max"`
	SleepLeftSec   int64   `json:"sleep_left_sec"`
	GoogleEnabled  bool    `json:"google_enabled"`
	AirplayEnabled bool    `json:"airplay_enabled"`
}

var googlePackages = []string{
	"com.google.android.gms",
	"com.google.android.gsf",
	"com.android.vending",
	"com.google.android.backuptransport",
}

var airplayPackages = []string{
	"com.airplay.mirror",
	"com.bytefly.dmr",
	"com.cw.bytefly",
}

type SystemController struct {
	ic    *InputController
	model string

	volMu      sync.Mutex
	cachedVol  int
	cachedMax  int
	volUpdated time.Time

	googleMu       sync.Mutex
	googleEnabled  bool
	googleUpdated  time.Time
	airplayEnabled bool

	timerMu   sync.Mutex
	timerEnd  time.Time
	timerStop chan struct{}

	capMu sync.Mutex
}

func NewSystemController(ic *InputController) *SystemController {
	sc := &SystemController{
		ic:             ic,
		model:          detectDeviceModel(),
		cachedVol:      30,
		cachedMax:      100,
		googleEnabled:  true,
		airplayEnabled: true,
	}
	sc.refreshIfNeeded()
	return sc
}

func (sc *SystemController) RefreshServiceStates() (bool, bool) {
	out, err := exec.Command("/system/bin/pm", "list", "packages", "-e").Output()
	s := string(out)
	gOn := err == nil && strings.Contains(s, "package:com.google.android.gms")
	aOn := err == nil && strings.Contains(s, "package:com.airplay.mirror")
	sc.googleMu.Lock()
	sc.googleEnabled = gOn
	sc.airplayEnabled = aOn
	sc.googleUpdated = time.Now()
	sc.googleMu.Unlock()
	return gOn, aOn
}

func (sc *SystemController) RefreshGoogleState() bool {
	gOn, _ := sc.RefreshServiceStates()
	return gOn
}

func (sc *SystemController) SetAirplayEnabled(enable bool) (bool, error) {
	sc.googleMu.Lock()
	defer sc.googleMu.Unlock()

	for _, pkg := range airplayPackages {
		if enable {
			if out, err := exec.Command("/system/bin/pm", "enable", pkg).CombinedOutput(); err != nil {
				return sc.airplayEnabled, fmt.Errorf("enable %s failed: %v (%s)", pkg, err, strings.TrimSpace(string(out)))
			}
		} else {
			if out, err := exec.Command("/system/bin/pm", "disable-user", "--user", "0", pkg).CombinedOutput(); err != nil {
				return sc.airplayEnabled, fmt.Errorf("disable %s failed: %v (%s)", pkg, err, strings.TrimSpace(string(out)))
			}
			_ = exec.Command("/system/bin/am", "force-stop", pkg).Run()
		}
	}
	sc.airplayEnabled = enable
	sc.googleUpdated = time.Now()
	return enable, nil
}

func (sc *SystemController) SetGoogleEnabled(enable bool) (bool, error) {
	sc.googleMu.Lock()
	defer sc.googleMu.Unlock()

	for _, pkg := range googlePackages {
		if enable {
			if out, err := exec.Command("/system/bin/pm", "enable", pkg).CombinedOutput(); err != nil {
				return sc.googleEnabled, fmt.Errorf("enable %s failed: %v (%s)", pkg, err, strings.TrimSpace(string(out)))
			}
		} else {
			if out, err := exec.Command("/system/bin/pm", "disable-user", "--user", "0", pkg).CombinedOutput(); err != nil {
				return sc.googleEnabled, fmt.Errorf("disable %s failed: %v (%s)", pkg, err, strings.TrimSpace(string(out)))
			}
			_ = exec.Command("/system/bin/am", "force-stop", pkg).Run()
		}
	}
	if !enable {
		_ = exec.Command("/system/bin/am", "kill-all").Run()
	}
	sc.googleEnabled = enable
	sc.googleUpdated = time.Now()
	return enable, nil
}

func (sc *SystemController) BoostRAM() {
	_ = exec.Command("/system/bin/am", "kill-all").Run()
}

var volRe = regexp.MustCompile(`volume is (\d+) in range \[0\.\.(\d+)\]`)

func (sc *SystemController) RefreshVolume() (int, int) {
	out, err := exec.Command("/system/bin/media", "volume", "--stream", "3", "--get").CombinedOutput()
	if err == nil {
		if m := volRe.FindStringSubmatch(string(out)); len(m) == 3 {
			v, _ := strconv.Atoi(m[1])
			mx, _ := strconv.Atoi(m[2])
			sc.volMu.Lock()
			sc.cachedVol = v
			if mx > 0 {
				sc.cachedMax = mx
			}
			sc.volUpdated = time.Now()
			sc.volMu.Unlock()
			return v, mx
		}
	}
	sc.volMu.Lock()
	defer sc.volMu.Unlock()
	return sc.cachedVol, sc.cachedMax
}

func (sc *SystemController) SetVolume(level int) (int, error) {
	sc.volMu.Lock()
	mx := sc.cachedMax
	if mx <= 0 {
		mx = 100
	}
	sc.volMu.Unlock()

	if level < 0 {
		level = 0
	}
	if level > mx {
		level = mx
	}
	cmd := exec.Command("/system/bin/media", "volume", "--stream", "3", "--set", strconv.Itoa(level))
	if out, err := cmd.CombinedOutput(); err != nil {
		return level, fmt.Errorf("set volume failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	sc.volMu.Lock()
	sc.cachedVol = level
	sc.volUpdated = time.Now()
	sc.volMu.Unlock()
	return level, nil
}

// Reserve the refresh window before spawning expensive Android commands.
// A second client polling at the same time can read the cached values.
func (sc *SystemController) refreshIfNeeded() {
	sc.volMu.Lock()
	if time.Since(sc.volUpdated) > 10*time.Second {
		sc.volUpdated = time.Now()
		go sc.RefreshVolume()
	}
	sc.volMu.Unlock()
	sc.googleMu.Lock()
	if time.Since(sc.googleUpdated) > 15*time.Second {
		sc.googleUpdated = time.Now()
		go sc.RefreshServiceStates()
	}
	sc.googleMu.Unlock()
}

func (sc *SystemController) GetStats() SystemStats {
	st := SystemStats{
		Model:     sc.model,
		IP:        detectLocalIP(),
		VolumeMax: 100,
	}

	// SoC temperature (/sys/class/thermal/thermal_zone0/temp is millidegrees C)
	if b, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		if raw, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
			if raw > 1000 {
				st.TempC = float64(raw) / 1000.0
			} else {
				st.TempC = float64(raw)
			}
		}
	}

	// RAM (/proc/meminfo)
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			kb, _ := strconv.Atoi(fields[1])
			switch fields[0] {
			case "MemTotal:":
				st.MemTotalMB = kb / 1024
			case "MemAvailable:":
				st.MemAvailMB = kb / 1024
			}
		}
	}

	// Uptime
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		fields := strings.Fields(string(b))
		if len(fields) > 0 {
			if f, err := strconv.ParseFloat(fields[0], 64); err == nil {
				st.UptimeSec = int64(f)
			}
		}
	}

	// Volume (use cached if fresh <10s, refresh asynchronously otherwise)
	sc.volMu.Lock()
	st.Volume = sc.cachedVol
	st.VolumeMax = sc.cachedMax
	sc.volMu.Unlock()

	// Sleep timer
	sc.timerMu.Lock()
	if !sc.timerEnd.IsZero() {
		left := int64(time.Until(sc.timerEnd).Seconds())
		if left > 0 {
			st.SleepLeftSec = left
		}
	}
	sc.timerMu.Unlock()

	// Google & AirPlay service states (cached, refreshed every 15s)
	sc.googleMu.Lock()
	st.GoogleEnabled = sc.googleEnabled
	st.AirplayEnabled = sc.airplayEnabled
	sc.googleMu.Unlock()
	sc.refreshIfNeeded()

	return st
}

func (sc *SystemController) SetSleepTimer(minutes int) int64 {
	sc.timerMu.Lock()
	defer sc.timerMu.Unlock()

	if sc.timerStop != nil {
		close(sc.timerStop)
		sc.timerStop = nil
	}
	if minutes <= 0 {
		sc.timerEnd = time.Time{}
		return 0
	}

	dur := time.Duration(minutes) * time.Minute
	sc.timerEnd = time.Now().Add(dur)
	stopCh := make(chan struct{})
	sc.timerStop = stopCh

	go func() {
		t := time.NewTimer(dur)
		defer t.Stop()
		select {
		case <-t.C:
			sc.timerMu.Lock()
			sc.timerEnd = time.Time{}
			sc.timerStop = nil
			sc.timerMu.Unlock()
			_ = sc.ic.PressKey(116) // KEY_POWER -> Sleep/Power off projector
		case <-stopCh:
		}
	}()

	return int64(dur.Seconds())
}

func (sc *SystemController) LaunchApp(pkg, activity string) error {
	if pkg == "" {
		return fmt.Errorf("missing package")
	}
	if activity != "" {
		cmd := exec.Command("/system/bin/am", "start", "-n", pkg+"/"+activity)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	// Fallback via monkey launcher
	cmd := exec.Command("/system/bin/monkey", "-p", pkg, "-c", "android.intent.category.LAUNCHER", "1")
	if out, err := cmd.CombinedOutput(); err != nil {
		// Try Leanback launcher category too
		cmd2 := exec.Command("/system/bin/monkey", "-p", pkg, "-c", "android.intent.category.LEANBACK_LAUNCHER", "1")
		if out2, err2 := cmd2.CombinedOutput(); err2 != nil {
			return fmt.Errorf("launch %s failed: %s / %s", pkg, strings.TrimSpace(string(out)), strings.TrimSpace(string(out2)))
		}
	}
	return nil
}

func (sc *SystemController) OpenURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return fmt.Errorf("empty url")
	}
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}
	cmd := exec.Command("/system/bin/am", "start", "-a", "android.intent.action.VIEW", "-d", rawURL)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("open url failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (sc *SystemController) PowerAction(action string) error {
	switch action {
	case "sleep", "power":
		return sc.ic.PressKey(116)
	case "bt_speaker":
		return sc.ic.PressKey(198)
	case "reboot":
		go func() {
			time.Sleep(300 * time.Millisecond)
			_ = exec.Command("/system/bin/reboot").Run()
		}()
		return nil
	case "shutdown":
		go func() {
			time.Sleep(300 * time.Millisecond)
			_ = exec.Command("/system/bin/reboot", "-p").Run()
		}()
		return nil
	default:
		return fmt.Errorf("unknown power action: %s", action)
	}
}

// CaptureScreenJPEG captures projector framebuffer via screencap and downscales 3x (1920x1080 -> 640x360) JPEG for fast Wi-Fi preview.
func (sc *SystemController) CaptureScreenJPEG() ([]byte, error) {
	sc.capMu.Lock()
	defer sc.capMu.Unlock()

	rawPNG, err := exec.Command("/system/bin/screencap", "-p").Output()
	if err != nil {
		return nil, fmt.Errorf("screencap failed: %v", err)
	}
	// Some projector builds print a diagnostic line before the image.
	if i := bytes.Index(rawPNG, []byte("\x89PNG\r\n\x1a\n")); i > 0 {
		rawPNG = rawPNG[i:]
	}
	src, err := png.Decode(bytes.NewReader(rawPNG))
	if err != nil {
		return nil, fmt.Errorf("png decode failed: %v", err)
	}

	b := src.Bounds()
	scale := 3
	if b.Dx() < 1280 {
		scale = 2
	}
	dw := b.Dx() / scale
	dh := b.Dy() / scale
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := b.Min.Y + y*scale
		for x := 0; x < dw; x++ {
			dst.Set(x, y, src.At(b.Min.X+x*scale, sy))
		}
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 72}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func detectDeviceModel() string {
	out, err := exec.Command("/system/bin/getprop", "ro.product.model").Output()
	if err == nil {
		m := strings.TrimSpace(string(out))
		if m != "" {
			return m
		}
	}
	return "Android TV"
}

func detectLocalIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "0.0.0.0"
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "0.0.0.0"
}

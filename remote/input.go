package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	evSyn = 0x00
	evKey = 0x01
	evRel = 0x02

	synReport = 0

	relX     = 0x00
	relY     = 0x01
	relWheel = 0x08

	btnLeft  = 0x110
	btnRight = 0x111
)

// Linux 32-bit ARM (armv7l) struct input_event is 16 bytes:
// int32 tv_sec, int32 tv_usec, uint16 type, uint16 code, int32 value.
type inputEvent32 struct {
	Sec   int32
	Usec  int32
	Type  uint16
	Code  uint16
	Value int32
}

// Verified keycodes from /vendor/usr/keylayout/Vendor_3697_Product_0001.kl
var keyMap = map[string]uint16{
	"power":          116,
	"tv_power":       356,
	"up":             103,
	"down":           108,
	"left":           105,
	"right":          106,
	"ok":             28,
	"enter":          28,
	"back":           158,
	"home":           102,
	"menu":           139,
	"settings":       87,
	"vol_up":         115,
	"vol_down":       114,
	"mute":           113,
	"source":         79,
	"hdmi1":          753,
	"hdmi2":          751,
	"av":             754,
	"play_pause":     164,
	"play":           207,
	"pause":          119,
	"stop":           128,
	"rewind":         168,
	"fast_forward":   159,
	"prev":           165,
	"next":           163,
	"focus_left":     195,
	"focus_right":    196,
	"focus_menu":     752,
	"auto_focus":     757,
	"zoom":           84,
	"color":          199,
	"bt_speaker":     198,
	"all_apps":       68,
	"del":            88,
	"ios_mirror":     755,
	"android_mirror": 756,
	"info":           358,
	"0":              11,
	"1":              2,
	"2":              3,
	"3":              4,
	"4":              5,
	"5":              6,
	"6":              7,
	"7":              8,
	"8":              9,
	"9":              10,
}

type InputController struct {
	keyDev   string
	mouseDev string
	keyMu    sync.Mutex
	mouseMu  sync.Mutex
	keyFd    *os.File
	mouseFd  *os.File
}

func NewInputController(keyDev, mouseDev string) *InputController {
	ic := &InputController{
		keyDev:   keyDev,
		mouseDev: mouseDev,
	}
	ic.openDevices()
	return ic
}

func (ic *InputController) openDevices() {
	if f, err := os.OpenFile(ic.keyDev, os.O_WRONLY, 0); err == nil {
		ic.keyFd = f
	}
	if f, err := os.OpenFile(ic.mouseDev, os.O_WRONLY, 0); err == nil {
		ic.mouseFd = f
	}
}

func (ic *InputController) Close() {
	ic.keyMu.Lock()
	if ic.keyFd != nil {
		ic.keyFd.Close()
		ic.keyFd = nil
	}
	ic.keyMu.Unlock()

	ic.mouseMu.Lock()
	if ic.mouseFd != nil {
		ic.mouseFd.Close()
		ic.mouseFd = nil
	}
	ic.mouseMu.Unlock()
}

func writeEvents(f *os.File, events []inputEvent32) error {
	now := time.Now()
	sec := int32(now.Unix())
	usec := int32(now.Nanosecond() / 1000)

	buf := make([]byte, len(events)*16)
	for i, ev := range events {
		off := i * 16
		binary.LittleEndian.PutUint32(buf[off+0:off+4], uint32(sec))
		binary.LittleEndian.PutUint32(buf[off+4:off+8], uint32(usec))
		binary.LittleEndian.PutUint16(buf[off+8:off+10], ev.Type)
		binary.LittleEndian.PutUint16(buf[off+10:off+12], ev.Code)
		binary.LittleEndian.PutUint32(buf[off+12:off+16], uint32(ev.Value))
	}
	_, err := f.Write(buf)
	return err
}

func (ic *InputController) ensureKeyFd() (*os.File, error) {
	if ic.keyFd != nil {
		return ic.keyFd, nil
	}
	f, err := os.OpenFile(ic.keyDev, os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	ic.keyFd = f
	return f, nil
}

func (ic *InputController) ensureMouseFd() (*os.File, error) {
	if ic.mouseFd != nil {
		return ic.mouseFd, nil
	}
	f, err := os.OpenFile(ic.mouseDev, os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	ic.mouseFd = f
	return f, nil
}

func (ic *InputController) LookupKey(name string) (uint16, bool) {
	code, ok := keyMap[strings.ToLower(strings.TrimSpace(name))]
	return code, ok
}

// PressKey sends a complete key down + up press.
func (ic *InputController) PressKey(code uint16) error {
	ic.keyMu.Lock()
	defer ic.keyMu.Unlock()

	f, err := ic.ensureKeyFd()
	if err != nil {
		return err
	}
	if err := writeEvents(f, []inputEvent32{
		{Type: evKey, Code: code, Value: 1},
		{Type: evSyn, Code: synReport, Value: 0},
	}); err != nil {
		ic.keyFd.Close()
		ic.keyFd = nil
		return err
	}
	time.Sleep(18 * time.Millisecond)
	return writeEvents(f, []inputEvent32{
		{Type: evKey, Code: code, Value: 0},
		{Type: evSyn, Code: synReport, Value: 0},
	})
}

// KeyState sends key down (state=1), repeat (state=2), or up (state=0) for hold buttons like Focus/Volume/DPad.
func (ic *InputController) KeyState(code uint16, state int32) error {
	ic.keyMu.Lock()
	defer ic.keyMu.Unlock()

	f, err := ic.ensureKeyFd()
	if err != nil {
		return err
	}
	if err := writeEvents(f, []inputEvent32{
		{Type: evKey, Code: code, Value: state},
		{Type: evSyn, Code: synReport, Value: 0},
	}); err != nil {
		ic.keyFd.Close()
		ic.keyFd = nil
		return err
	}
	return nil
}

// MouseMove injects relative cursor delta directly into /dev/input/event4.
func (ic *InputController) MouseMove(dx, dy int32) error {
	if dx == 0 && dy == 0 {
		return nil
	}
	ic.mouseMu.Lock()
	defer ic.mouseMu.Unlock()

	f, err := ic.ensureMouseFd()
	if err != nil {
		return err
	}
	var evs []inputEvent32
	if dx != 0 {
		evs = append(evs, inputEvent32{Type: evRel, Code: relX, Value: dx})
	}
	if dy != 0 {
		evs = append(evs, inputEvent32{Type: evRel, Code: relY, Value: dy})
	}
	evs = append(evs, inputEvent32{Type: evSyn, Code: synReport, Value: 0})
	if err := writeEvents(f, evs); err != nil {
		ic.mouseFd.Close()
		ic.mouseFd = nil
		return err
	}
	return nil
}

func (ic *InputController) MouseClick(right bool) error {
	btn := uint16(btnLeft)
	if right {
		btn = btnRight
	}
	ic.mouseMu.Lock()
	defer ic.mouseMu.Unlock()

	f, err := ic.ensureMouseFd()
	if err != nil {
		return err
	}
	if err := writeEvents(f, []inputEvent32{
		{Type: evKey, Code: btn, Value: 1},
		{Type: evSyn, Code: synReport, Value: 0},
	}); err != nil {
		ic.mouseFd.Close()
		ic.mouseFd = nil
		return err
	}
	time.Sleep(25 * time.Millisecond)
	return writeEvents(f, []inputEvent32{
		{Type: evKey, Code: btn, Value: 0},
		{Type: evSyn, Code: synReport, Value: 0},
	})
}

func (ic *InputController) MouseScroll(delta int32) error {
	if delta == 0 {
		return nil
	}
	ic.mouseMu.Lock()
	defer ic.mouseMu.Unlock()

	f, err := ic.ensureMouseFd()
	if err != nil {
		return err
	}
	return writeEvents(f, []inputEvent32{
		{Type: evRel, Code: relWheel, Value: delta},
		{Type: evSyn, Code: synReport, Value: 0},
	})
}

// TypeText sends text via Android input text (ASCII safe escaping) and optional Enter key.
func (ic *InputController) TypeText(text string, submit bool) error {
	if text != "" {
		// Replace spaces with %s for Android's `input text`, escape shell metacharacters.
		var sb strings.Builder
		for _, r := range text {
			switch r {
			case ' ':
				sb.WriteString("%s")
			case '\'', '"', '\\', '&', '|', ';', '(', ')', '<', '>', '$', '`', '*', '?', '[', ']', '#', '~', '!':
				sb.WriteByte('\\')
				sb.WriteRune(r)
			default:
				if r >= 32 && r <= 126 {
					sb.WriteRune(r)
				}
			}
		}
		escaped := sb.String()
		if escaped != "" {
			cmd := exec.Command("/system/bin/sh", "-c", "input text "+escaped)
			cmd.SysProcAttr = &syscall.SysProcAttr{}
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("input text failed: %v (%s)", err, strings.TrimSpace(string(out)))
			}
		}
	}
	if submit {
		time.Sleep(80 * time.Millisecond)
		_ = ic.PressKey(28)
	}
	return nil
}

func (ic *InputController) SendAndroidKeycode(keycode int) error {
	cmd := exec.Command("/system/bin/input", "keyevent", fmt.Sprintf("%d", keycode))
	return cmd.Run()
}

package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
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
	readIME  func() (imeState, error)
	keyDev   string
	mouseDev string
	editMu   sync.Mutex
	keyboard func(string, string) error
	keyMu    sync.Mutex
	mouseMu  sync.Mutex
	keyFd    *os.File
	mouseFd  *os.File
}

func NewInputController(keyDev, mouseDev string) *InputController {
	ic := &InputController{
		readIME: readInputMethod,
		keyboard: func(action, value string) error {
			return exec.Command("/system/bin/input", "keyboard", action, value).Run()
		},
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

// Android TV emulator and shell-only installs cannot write evdev. Only
// translate standard keys when opening the device fails, never after a write.
var androidKeys = map[uint16]int{
	103: 19, 108: 20, 105: 21, 106: 22, 28: 23, 158: 4, 102: 3, 139: 82,
	115: 24, 114: 25, 113: 164, 164: 85, 207: 126, 119: 127, 128: 86,
	168: 89, 159: 90, 165: 88, 163: 87, 87: 176,
}

func (ic *InputController) fallbackKey(code uint16, state int32, openErr error) error {
	key, ok := androidKeys[code]
	if !ok {
		return openErr
	}
	if state == 0 {
		return nil
	}
	return ic.keyboard("keyevent", fmt.Sprint(key))
}

// PressKey sends a complete key down + up press.
func (ic *InputController) PressKey(code uint16) error {
	ic.keyMu.Lock()
	defer ic.keyMu.Unlock()

	f, err := ic.ensureKeyFd()
	if err != nil {
		return ic.fallbackKey(code, 1, err)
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
		return ic.fallbackKey(code, state, err)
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

// Keep Android editing keys separate from vendor scan codes. On a TV IME
// the remote's OK selects the highlighted letter instead of submitting.
var editKeys = map[string]uint16{"enter": 66, "del": 67, "space": 62}

func (ic *InputController) Tap(name string) (uint16, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if code, ok := editKeys[name]; ok {
		ic.editMu.Lock()
		defer ic.editMu.Unlock()
		if name == "enter" {
			return code, ic.enter()
		}
		return code, ic.keyboard("keyevent", fmt.Sprint(code))
	}
	code, ok := ic.LookupKey(name)
	if !ok {
		return 0, fmt.Errorf("unknown key: %s", name)
	}
	return code, ic.PressKey(code)
}

func validText(text string) bool {
	if len(text) > 2048 || strings.Count(text, "%s") > 16 {
		return false
	}
	for _, r := range text {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}

func (ic *InputController) TypeText(text string, submit bool) error {
	if !validText(text) {
		return fmt.Errorf("invalid keyboard text")
	}
	ic.editMu.Lock()
	defer ic.editMu.Unlock()
	// Pass one literal argv value, without a shell. Android interprets %s
	// as a space, so break that sequence across two invocations.
	for text != "" {
		end := len(text)
		if i := strings.Index(text, "%s"); i >= 0 {
			end = i + 1
		}
		if err := ic.keyboard("text", text[:end]); err != nil {
			return err
		}
		text = text[end:]
	}
	if submit {
		return ic.enter()
	}
	return nil
}

type imeState struct {
	latin, visible, shown bool
	window                string
}

func readInputMethod() (imeState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/system/bin/dumpsys", "input_method", "-s").Output()
	if err != nil {
		return imeState{}, err
	}
	return parseIME(string(data)), nil
}

func parseIME(dump string) imeState {
	var state imeState
	for _, field := range strings.Fields(dump) {
		switch field {
		case "mCurId=com.android.inputmethod.latin/.LatinIME":
			state.latin = true
		case "mImeWindowVis=Active|Visible":
			state.visible = true
		case "mInputShown=true":
			state.shown = true
		default:
			if strings.HasPrefix(field, "mCurFocusedWindow=") {
				state.window = strings.TrimPrefix(field, "mCurFocusedWindow=")
			}
		}
	}
	return state
}

// Beecube LatinIME consumes even KEYCODE_ENTER as a selection of the
// highlighted letter. Dismiss only a confirmed visible IME, never blindly
// send Back. Do not submit if the editor lost focus in the meantime.
func (ic *InputController) enter() error {
	if ic.readIME != nil {
		before, err := ic.readIME()
		if err != nil {
			return err
		}
		if before.latin && (before.visible || before.shown) {
			if !before.visible || !before.shown || before.window == "" || before.window == "null" {
				return fmt.Errorf("keyboard is transitioning")
			}
			if err := ic.keyboard("keyevent", "4"); err != nil {
				return err
			}
			for i := 0; i < 4; i++ {
				time.Sleep(80 * time.Millisecond)
				after, err := ic.readIME()
				if err != nil {
					return err
				}
				if after.window != before.window {
					return fmt.Errorf("editor focus changed")
				}
				if !after.visible && !after.shown {
					break
				}
				if i == 3 {
					return fmt.Errorf("keyboard still visible")
				}
			}
		}
	}
	return ic.keyboard("keyevent", fmt.Sprint(editKeys["enter"]))
}

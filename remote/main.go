package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"time"
)

//go:embed web/*
var webFiles embed.FS

type wsMessage struct {
	Type  string `json:"t"`
	Key   string `json:"k,omitempty"`
	State int32  `json:"s,omitempty"`
	DX    int32  `json:"dx,omitempty"`
	DY    int32  `json:"dy,omitempty"`
	Btn   string `json:"btn,omitempty"`
	Val   int    `json:"v,omitempty"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	addr := flag.String("addr", ":8888", "HTTP listen address")
	mdnsHost := flag.String("mdns", "cinedeck", "mDNS hostname (<name>.local)")
	keyDev := flag.String("key-dev", "/dev/input/event0", "IR/Keyboard input event device")
	mouseDev := flag.String("mouse-dev", "/dev/input/event4", "Virtual mouse input event device")
	flag.Parse()

	if *mdnsHost != "" {
		StartMDNS(*mdnsHost)
	}

	ic := NewInputController(*keyDev, *mouseDev)
	defer ic.Close()
	sc := NewSystemController(ic)

	mux := http.NewServeMux()

	// WebSocket for ultra-low-latency D-Pad, Focus Hold, and 60fps Touchpad
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws, err := UpgradeWebSocket(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer ws.Close()
		ic.mouseMu.Lock()
		_, mouseErr := ic.ensureMouseFd()
		ic.mouseMu.Unlock()
		if mouseErr != nil {
			_ = ws.WriteText([]byte(`{"t":"navigation","dpad":true}`))
		}
		// A dropped connection must not leave focus, volume or direction keys held.
		held := make(map[uint16]bool)
		defer func() {
			for code := range held {
				_ = ic.KeyState(code, 0)
			}
		}()

		for {
			raw, err := ws.ReadText()
			if err != nil {
				return
			}
			var m wsMessage
			if err := json.Unmarshal(raw, &m); err != nil {
				continue
			}
			switch m.Type {
			case "k": // single key press
				_, _ = ic.Tap(m.Key)
			case "kh": // key hold state (1=down, 2=repeat, 0=up)
				if code, ok := ic.LookupKey(m.Key); ok {
					switch m.State {
					case 1:
						if ic.KeyState(code, 1) == nil {
							held[code] = true
						}
					case 2:
						if held[code] {
							_ = ic.KeyState(code, 2)
						}
					case 0:
						if held[code] && ic.KeyState(code, 0) == nil {
							delete(held, code)
						}
					}
				}
			case "m": // mouse relative move
				_ = ic.MouseMove(m.DX, m.DY)
			case "mc": // mouse click
				_ = ic.MouseClick(m.Btn == "right")
			case "ms": // mouse scroll
				_ = ic.MouseScroll(m.DY)
			case "vol":
				go func(v int) { _, _ = sc.SetVolume(v) }(m.Val)
			case "ping":
				_ = ws.WriteText([]byte(`{"t":"pong"}`))
			}
		}
	})

	// REST API
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, sc.GetStats())
	})

	mux.HandleFunc("/api/apps", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, quickApps)
	})

	mux.HandleFunc("/api/key", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("k")
		if key == "" {
			var body struct {
				Key string `json:"key"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			key = body.Key
		}
		code, err := ic.Tap(key)
		if code == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unknown key: " + key})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": key, "code": code})
	})

	mux.HandleFunc("/api/volume", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			v, mx := sc.RefreshVolume()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "volume": v, "max": mx})
			return
		}
		var body struct {
			Volume int `json:"volume"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			if q := r.URL.Query().Get("v"); q != "" {
				body.Volume, _ = strconv.Atoi(q)
			}
		}
		v, err := sc.SetVolume(body.Volume)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "volume": v})
	})

	mux.HandleFunc("/api/text", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Text   string `json:"text"`
			Submit bool   `json:"submit"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&body); err != nil || !validText(body.Text) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid keyboard request"})
			return
		}
		if err := ic.TypeText(body.Text, body.Submit); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/url", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		if err := sc.OpenURL(body.URL); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/app", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ID       string `json:"id"`
			Package  string `json:"pkg"`
			Activity string `json:"activity"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		if body.ID != "" && body.Package == "" {
			for _, a := range quickApps {
				if a.ID == body.ID {
					body.Package = a.Package
					body.Activity = a.Activity
					break
				}
			}
		}
		if err := sc.LaunchApp(body.Package, body.Activity); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pkg": body.Package})
	})

	mux.HandleFunc("/api/timer", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Minutes int `json:"minutes"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		left := sc.SetSleepTimer(body.Minutes)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sleep_left_sec": left})
	})

	mux.HandleFunc("/api/power", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Action string `json:"action"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		if err := sc.PowerAction(body.Action); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": body.Action})
	})

	mux.HandleFunc("/api/google", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			en := sc.RefreshGoogleState()
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "google_enabled": en})
			return
		}
		var body struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		en, err := sc.SetGoogleEnabled(body.Enabled)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		st := sc.GetStats()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":             true,
			"google_enabled": en,
			"mem_avail_mb":   st.MemAvailMB,
		})
	})

	mux.HandleFunc("/api/airplay", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
			return
		}
		en, err := sc.SetAirplayEnabled(body.Enabled)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		st := sc.GetStats()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"airplay_enabled": en,
			"mem_avail_mb":    st.MemAvailMB,
		})
	})

	mux.HandleFunc("/api/boost", func(w http.ResponseWriter, r *http.Request) {
		sc.BoostRAM()
		time.Sleep(300 * time.Millisecond)
		st := sc.GetStats()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":           true,
			"mem_avail_mb": st.MemAvailMB,
		})
	})

	mux.HandleFunc("/api/screen.jpg", func(w http.ResponseWriter, r *http.Request) {
		jpg, err := sc.CaptureScreenJPEG()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(jpg)
	})

	// Embedded PWA Frontend
	subFS, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(subFS))
	mux.Handle("/", fileServer)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("CineDeck Remote listening on %s", *addr)
	log.Fatal(srv.ListenAndServe())
}

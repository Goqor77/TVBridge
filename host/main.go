package main

import (
	"bufio"
	"crypto/subtle"
	"embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed client.html dashboard.html
var assets embed.FS
var token string
var ffmpeg string
var controlMu sync.Mutex
var streams = make(chan struct{}, 1)
var audioStreams = make(chan struct{}, 1)
var width, height = 1280, 720

func auth(w http.ResponseWriter, r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		ip := net.ParseIP(host)
		if ip == nil || !privateIP(ip) {
			http.Error(w, "Private network only", 403)
			return false
		}
	}
	if token == "" || (subtle.ConstantTimeCompare([]byte(r.Header.Get("X-TVBridge-Key")), []byte(token)) != 1 && subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("key")), []byte(token)) != 1) {
		http.Error(w, "Pairing key incorrect", 401)
		return false
	}
	return true
}
func localIPs() []string {
	var a []string
	addrs, _ := net.InterfaceAddrs()
	for _, x := range addrs {
		ip, _, e := net.ParseCIDR(x.String())
		if e == nil && ip.To4() != nil && privateIP(ip) {
			a = append(a, ip.String())
		}
	}
	return a
}
func runHost() error {
	identity, e := loadIdentity()
	if e != nil {
		return e
	}
	token = identity.Key
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	if _, e := os.Stat(filepath.Join(dir, "ffmpeg.exe")); e == nil {
		ffmpeg = filepath.Join(dir, "ffmpeg.exe")
	} else {
		ffmpeg, _ = exec.LookPath("ffmpeg.exe")
	}
	if ffmpeg == "" {
		log.Println("FFmpeg not found. Run Setup-Dependencies.ps1 or put ffmpeg.exe beside TVBridge.exe, then restart.")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		p, _ := assets.ReadFile("client.html")
		w.Write(p)
	})
	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		if !auth(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"name": hostName(), "version": version, "encoder": ffmpeg != "", "mac": macFor(r), "remote": remoteConnectionAddress(), "ultra_graphics": true, "remote_power": powerEnabled.Load()})
	})
	mux.HandleFunc("/dashboard", dashboard)
	mux.HandleFunc("/host-status", hostStatus)
	mux.HandleFunc("/pair-start", pairStart)
	mux.HandleFunc("/pair", pairHandler)
	mux.HandleFunc("/ping", pingHandler)
	mux.HandleFunc("/route-proof", routeProofHandler)
	mux.HandleFunc("/games", gamesHandler)
	mux.HandleFunc("/displays", displaysHandler)
	mux.HandleFunc("/cover", gameHandler)
	mux.HandleFunc("/launch", gameHandler)
	mux.HandleFunc("/rumble", rumbleHandler)
	mux.HandleFunc("/video", video)
	mux.HandleFunc("/video-udp", videoUDP)
	mux.HandleFunc("/preview", video)
	mux.HandleFunc("/audio", audio)
	mux.HandleFunc("/control", control)
	mux.HandleFunc("/input-fast", instantHandler)
	mux.HandleFunc("/power", powerHandler)
	for _, p := range candidatePorts {
		if existingHost(p) {
			setPort(p)
			return alreadyRunning()
		}
	}
	l, p, e := bindHost(candidatePorts)
	if e != nil {
		return e
	}
	setPort(p)
	defer l.Close()
	startIntegrated(dir, mux)
	startDirect(dir, mux)
	go discovery()
	log.Printf("TVBridge %s started on TCP %d", version, port)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 8192}
	return serveWithUI(srv, l)
}
func params(r *http.Request) (int, int, int, int, string) {
	w, h := 1280, 720
	switch r.URL.Query().Get("res") {
	case "2160":
		w, h = 3840, 2160
	case "1440":
		w, h = 2560, 1440
	case "1080":
		w, h = 1920, 1080
	case "540":
		w, h = 960, 540
	}
	fps := 30
	switch r.URL.Query().Get("fps") {
	case "60":
		fps = 60
	case "90":
		fps = 90
	case "120":
		fps = 120
	}
	rate, _ := strconv.Atoi(r.URL.Query().Get("mbps"))
	if rate < 2 || rate > 100 {
		rate = 12
	}
	enc := "libx264"
	if r.URL.Query().Get("enc") == "nvenc" {
		enc = "h264_nvenc"
		switch r.URL.Query().Get("codec") {
		case "hevc":
			enc = "hevc_nvenc"
		case "av1":
			enc = "av1_nvenc"
		}
	}
	return w, h, fps, rate, enc
}
func ffargs(w, h, fps, rate int, enc string, preview bool) []string {
	a := []string{"-hide_banner", "-loglevel", "error", "-f", "gdigrab", "-framerate", strconv.Itoa(fps), "-draw_mouse", "1", "-i", "desktop", "-an", "-vf", fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease:flags=fast_bilinear,pad=%d:%d:(ow-iw)/2:(oh-ih)/2", w, h, w, h)}
	if preview {
		return append(a, "-c:v", "mjpeg", "-q:v", "6", "-threads", "2", "-f", "image2pipe", "pipe:1")
	}
	a = append(a, "-pix_fmt", "yuv420p", "-c:v", enc, "-g", strconv.Itoa(fps/2), "-bf", "0", "-b:v", fmt.Sprintf("%dM", rate), "-maxrate", fmt.Sprintf("%dM", rate), "-bufsize", fmt.Sprintf("%dK", rate*100))
	if strings.HasSuffix(enc, "_nvenc") {
		a = append(a, "-preset", "p2", "-tune", "ull", "-zerolatency", "1", "-delay", "0", "-rc-lookahead", "0", "-profile:v", "main")
	} else {
		a = append(a, "-preset", "ultrafast", "-tune", "zerolatency", "-profile:v", "baseline", "-x264-params", "repeat-headers=1:scenecut=0")
	}
	switch enc {
	case "hevc_nvenc":
		return append(a, "-bsf:v", "hevc_metadata=aud=insert", "-flush_packets", "1", "-f", "hevc", "pipe:1")
	case "av1_nvenc":
		return append(a, "-flush_packets", "1", "-f", "ivf", "pipe:1")
	}
	return append(a, "-bsf:v", "h264_metadata=aud=insert", "-flush_packets", "1", "-f", "h264", "pipe:1")
}
func video(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	if ffmpeg == "" {
		http.Error(w, "FFmpeg missing", 503)
		return
	}
	select {
	case streams <- struct{}{}:
		defer func() { <-streams }()
	default:
		http.Error(w, "Another video session is active", 409)
		return
	}
	display, err := requestedDisplay(r)
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	ww, hh, fps, rate, enc := params(r)
	preview := r.URL.Path == "/preview"
	if preview && fps > 60 {
		fps = 60
	}
	var e error
	started := false
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	fl := w.(http.Flusher)
	if preview {
		w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=tvbframe")
		e = captureDisplayFrames(r.Context(), ww, hh, fps, rate, enc, true, true, display, jpegFrames, func(frame []byte) error {
			started = true
			if _, e := fmt.Fprintf(w, "--tvbframe\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(frame)); e != nil {
				return e
			}
			if _, e := w.Write(frame); e != nil {
				return e
			}
			if _, e := w.Write([]byte("\r\n")); e != nil {
				return e
			}
			fl.Flush()
			return nil
		})
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
		parser := h264Frames
		if enc == "hevc_nvenc" {
			parser = hevcFrames
		}
		if enc == "av1_nvenc" {
			parser = ivfFrames
		}
		e = captureDisplayFrames(r.Context(), ww, hh, fps, rate, enc, false, r.URL.Query().Get("capture") == "gdi", display, parser, func(frame []byte) error {
			started = true
			if e := binary.Write(w, binary.BigEndian, uint32(len(frame))); e != nil {
				return e
			}
			if _, e := w.Write(frame); e != nil {
				return e
			}
			fl.Flush()
			return nil
		})
	}
	if !started && r.Context().Err() == nil {
		http.Error(w, "Capture failed; see Host.log", 503)
	}
	if e != nil && e != io.EOF && r.Context().Err() == nil {
		log.Println("Video:", e)
	}
}

// Delimit Annex B access units at AUD NALs. Keep SPS/PPS with the following frame.
func h264Frames(r io.Reader, emit func([]byte) error) error {
	return annexFrames(r, emit, func(n []byte) bool { return n[0]&31 == 9 })
}
func hevcFrames(r io.Reader, emit func([]byte) error) error {
	return annexFrames(r, emit, func(n []byte) bool { return (n[0]>>1)&63 == 35 })
}
func annexFrames(r io.Reader, emit func([]byte) error, isAUD func([]byte) bool) error {
	br := bufio.NewReaderSize(r, 65536)
	var nal, au []byte
	zeros := 0
	started := false
	hasAUD := false
	push := func(n []byte) error {
		if len(n) == 0 {
			return nil
		}
		if isAUD(n) {
			if hasAUD && len(au) > 0 {
				if e := emit(au); e != nil {
					return e
				}
				au = nil
			}
			hasAUD = true
		}
		au = append(au, 0, 0, 0, 1)
		au = append(au, n...)
		if len(au) > 8<<20 {
			return fmt.Errorf("access unit too large")
		}
		return nil
	}
	for {
		c, e := br.ReadByte()
		if e != nil {
			if started {
				if x := push(nal); x != nil {
					return x
				}
			}
			if hasAUD && len(au) > 0 {
				if x := emit(au); x != nil {
					return x
				}
			}
			return e
		}
		if c == 0 {
			zeros++
			if zeros > 8<<20 {
				return fmt.Errorf("invalid zero run")
			}
			continue
		}
		if c == 1 && zeros >= 2 {
			if started {
				if e := push(nal); e != nil {
					return e
				}
			}
			started = true
			nal = nil
			zeros = 0
			continue
		}
		if started {
			for i := 0; i < zeros; i++ {
				nal = append(nal, 0)
			}
			nal = append(nal, c)
			if len(nal) > 8<<20 {
				return fmt.Errorf("NAL too large")
			}
		}
		zeros = 0
	}
}
func jpegFrames(r io.Reader, emit func([]byte) error) error {
	br := bufio.NewReaderSize(r, 65536)
	var f []byte
	var prev byte
	for {
		b, e := br.ReadByte()
		if e != nil {
			return e
		}
		if len(f) == 0 {
			if prev == 0xff && b == 0xd8 {
				f = append(f, prev, b)
			}
		} else {
			f = append(f, b)
			if prev == 0xff && b == 0xd9 {
				if e := emit(f); e != nil {
					return e
				}
				f = nil
			}
			if len(f) > 8<<20 {
				return fmt.Errorf("JPEG too large")
			}
		}
		prev = b
	}
}

type Event struct {
	Type    string `json:"type"`
	Player  int    `json:"player"`
	PadType string `json:"padType,omitempty"`
	Key     int    `json:"key"`
	Down    bool   `json:"down"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Buttons uint16 `json:"buttons"`
	LX      int16  `json:"lx"`
	LY      int16  `json:"ly"`
	RX      int16  `json:"rx"`
	RY      int16  `json:"ry"`
	LT      uint8  `json:"lt"`
	RT      uint8  `json:"rt"`
}

func control(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	if r.Method != "POST" {
		http.Error(w, "POST required", 405)
		return
	}
	var ev Event
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&ev); e != nil {
		http.Error(w, "Invalid event", 400)
		return
	}
	controlMu.Lock()
	defer controlMu.Unlock()
	if instantActive {
		http.Error(w, "Input channel busy", 409)
		return
	}
	if e := applyInput(ev); e != nil {
		http.Error(w, e.Error(), 503)
		return
	}
	w.WriteHeader(204)
}
func audio(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	select {
	case audioStreams <- struct{}{}:
		defer func() { <-audioStreams }()
	default:
		http.Error(w, "Audio already active", 409)
		return
	}
	if r.URL.Query().Get("codec") == "opus" {
		if ffmpeg == "" {
			http.Error(w, "FFmpeg unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/x-tvbridge-opus")
		w.Header().Set("Cache-Control", "no-store")
		f := w.(http.Flusher)
		started := false
		err := streamOpus(r.Context(), ffmpeg, captureAudio, func(p []byte) error {
			var b [4]byte
			binary.BigEndian.PutUint32(b[:], uint32(len(p)))
			started = true
			if _, e := w.Write(b[:]); e != nil {
				return e
			}
			if _, e := w.Write(p); e != nil {
				return e
			}
			f.Flush()
			return nil
		})
		if err != nil && r.Context().Err() == nil {
			log.Println("Opus audio:", err)
			if !started {
				w.Header().Set("Content-Type", "text/plain")
				http.Error(w, "Opus unavailable", 503)
			}
		}
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	f := w.(http.Flusher)
	err := captureAudio(r.Context(), func(rate, channels int) error {
		var b [8]byte
		binary.BigEndian.PutUint32(b[:4], uint32(rate))
		binary.BigEndian.PutUint32(b[4:], uint32(channels))
		_, e := w.Write(b[:])
		f.Flush()
		return e
	}, func(p []byte) error { _, e := w.Write(p); f.Flush(); return e })
	if err != nil && r.Context().Err() == nil {
		log.Println("Audio:", err)
	}
}

var _ = strings.TrimSpace

func ivfFrames(r io.Reader, emit func([]byte) error) error {
	var h [32]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return e
	}
	if string(h[:4]) != "DKIF" || string(h[8:12]) != "AV01" || binary.LittleEndian.Uint16(h[6:8]) != 32 {
		return fmt.Errorf("invalid AV1 IVF")
	}
	for {
		var f [12]byte
		if _, e := io.ReadFull(r, f[:]); e != nil {
			return e
		}
		n := binary.LittleEndian.Uint32(f[:4])
		if n == 0 || n > 8<<20 {
			return fmt.Errorf("invalid frame length")
		}
		p := make([]byte, n)
		if _, e := io.ReadFull(r, p); e != nil {
			return e
		}
		if e := emit(p); e != nil {
			return e
		}
	}
}

package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
)

func TestH264(t *testing.T) {
	src := []byte{0, 0, 0, 1, 9, 240, 0, 0, 1, 103, 2, 0, 0, 1, 101, 3, 0, 0, 0, 1, 9, 240, 0, 0, 1, 65, 4}
	var frames [][]byte
	err := h264Frames(bytes.NewReader(src), func(f []byte) error { frames = append(frames, append([]byte{}, f...)); return nil })
	if err != io.EOF || len(frames) != 2 || !bytes.Contains(frames[0], []byte{103, 2}) || !bytes.Contains(frames[1], []byte{65, 4}) {
		t.Fatalf("%v %x", err, frames)
	}
}
func TestJPEG(t *testing.T) {
	src := []byte{1, 255, 216, 4, 255, 217, 255, 216, 7, 255, 217}
	n := 0
	err := jpegFrames(bytes.NewReader(src), func(f []byte) error {
		n++
		if len(f) != 5 {
			t.Fatal(f)
		}
		return nil
	})
	if err != io.EOF || n != 2 {
		t.Fatal(err, n)
	}
}
func TestAuth(t *testing.T) {
	token = "demo"
	r := httptest.NewRequest(http.MethodGet, "/info", nil)
	r.RemoteAddr = "192.168.1.5:12345"
	w := httptest.NewRecorder()
	if auth(w, r) || w.Code != 401 {
		t.Fatal(w.Code)
	}
	r.Header.Set("X-TVBridge-Key", "demo")
	if !auth(httptest.NewRecorder(), r) {
		t.Fatal("valid key rejected")
	}
}
func TestFFmpegAnnexB(t *testing.T) {
	p, e := exec.LookPath("ffmpeg")
	if e != nil {
		t.Skip("ffmpeg missing")
	}
	out, e := exec.Command(p, "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=30", "-frames:v", "30", "-c:v", "libx264", "-preset", "ultrafast", "-tune", "zerolatency", "-bsf:v", "h264_metadata=aud=insert", "-f", "h264", "pipe:1").Output()
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	e = h264Frames(bytes.NewReader(out), func(f []byte) error { n++; return nil })
	if e != io.EOF || n != 30 {
		t.Fatal(e, n)
	}
}

func TestNewFormats(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/video?res=2160&fps=60&mbps=90&enc=nvenc&codec=av1", nil)
	w, h, f, b, c := params(r)
	if w != 3840 || h != 2160 || f != 60 || b != 90 || c != "av1_nvenc" {
		t.Fatal(w, h, f, b, c)
	}
	p, e := exec.LookPath("ffmpeg")
	if e != nil {
		t.Skip("ffmpeg missing")
	}
	for _, v := range []struct {
		enc, format string
		args        []string
		parse       func(io.Reader, func([]byte) error) error
	}{
		{"libx265", "hevc", []string{"-preset", "ultrafast", "-x265-params", "pools=1:frame-threads=1:aud=1:bframes=0", "-bsf:v", "hevc_metadata=aud=insert"}, hevcFrames},
		{"libaom-av1", "ivf", []string{"-cpu-used", "8", "-lag-in-frames", "0", "-threads", "2"}, ivfFrames},
	} {
		t.Run(v.format, func(t *testing.T) {
			args := []string{"-v", "error", "-f", "lavfi", "-i", "testsrc2=size=160x96:rate=30", "-frames:v", "8", "-c:v", v.enc}
			args = append(args, v.args...)
			args = append(args, "-f", v.format, "pipe:1")
			out, e := exec.Command(p, args...).Output()
			if e != nil {
				t.Fatal(e)
			}
			n := 0
			e = v.parse(bytes.NewReader(out), func(f []byte) error { n++; return nil })
			if e != io.EOF || n != 8 {
				t.Fatal(e, n)
			}
		})
	}
}
func TestLocalDashboard(t *testing.T) {
	r := httptest.NewRequest("GET", "http://evil.example/host-status", nil)
	r.RemoteAddr = "127.0.0.1:5555"
	w := httptest.NewRecorder()
	hostStatus(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r.Host = "127.0.0.1:47990"
	w = httptest.NewRecorder()
	hostStatus(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestRemotePing(t *testing.T) {
	token = "remote-test"
	for _, tc := range []struct {
		addr, key string
		code      int
		kind      string
	}{
		{"100.100.20.5:40000", "remote-test", 200, "vpn"},
		{"192.168.1.2:40000", "remote-test", 200, "lan"},
		{"100.100.20.5:40000", "wrong", 401, ""},
		{"8.8.8.8:40000", "remote-test", 403, ""},
		{"100.128.0.1:40000", "remote-test", 403, ""},
	} {
		r := httptest.NewRequest("GET", "/ping", nil)
		r.RemoteAddr = tc.addr
		r.Header.Set("X-TVBridge-Key", tc.key)
		w := httptest.NewRecorder()
		pingHandler(w, r)
		if w.Code != tc.code || (tc.kind != "" && !bytes.Contains(w.Body.Bytes(), []byte(`"connection":"`+tc.kind+`"`))) {
			t.Fatalf("%v %d %s", tc, w.Code, w.Body.String())
		}
	}
}

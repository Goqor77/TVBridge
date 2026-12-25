package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDXGIArgs(t *testing.T) {
	a := dxgiArgs(ffargs(1280, 720, 60, 10, "h264_nvenc", false), 60)
	s := strings.Join(a, " ")
	if !strings.Contains(s, "-f lavfi -i ddagrab=output_idx=0:framerate=60:draw_mouse=1,hwdownload,format=bgra -an -vf scale=") || strings.Contains(s, "gdigrab") {
		t.Fatal(s)
	}
}
func TestUDPPacket(t *testing.T) {
	a, e := udpCipher(strings.Repeat("a", 32), make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	p := udpPacket(a, 1, 0, 1, 3, []byte{1, 2, 3})
	nonce := make([]byte, 12)
	copy(nonce[4:], p[4:10])
	f, e := a.Open(nil, nonce, p[16:], p[:16])
	if e != nil || !bytes.Equal(f, []byte{1, 2, 3}) {
		t.Fatal(e, f)
	}
	p[12] ^= 1
	if _, e = a.Open(nil, nonce, p[16:], p[:16]); e == nil {
		t.Fatal("tampering accepted")
	}
	p = udpPacket(a, 2, 1, 2, 2*udpChunk, make([]byte, udpChunk))
	if len(p) != 1200 || binary.BigEndian.Uint16(p[8:]) != 1 {
		t.Fatal(len(p))
	}
}
func TestUDPReject(t *testing.T) {
	old := token
	defer func() { token = old }()
	token = "demo"
	for _, c := range []struct {
		addr, path, key string
		status          int
	}{{"192.168.1.3:9876", "/video-udp?codec=h264&udpport=5555", "wrong", 401}, {"100.64.0.1:1", "/video-udp?codec=h264&udpport=5555", "demo", 400}, {"192.168.1.3:9876", "/video-udp?codec=h264&udpport=9", "demo", 400}} {
		r := httptest.NewRequest(http.MethodGet, c.path, nil)
		r.RemoteAddr = c.addr
		r.Header.Set("X-TVBridge-Key", c.key)
		w := httptest.NewRecorder()
		videoUDP(w, r)
		if w.Code != c.status {
			t.Fatalf("%d != %d", w.Code, c.status)
		}
	}
}
func TestNALInfo(t *testing.T) {
	f := []byte{0, 0, 0, 1, 0x67, 1, 0, 0, 0, 1, 0x68, 2, 0, 0, 0, 1, 0x65, 3}
	s, p, idr := nalInfo(f)
	if !idr || len(s) != 6 || len(p) != 6 {
		t.Fatal(s, p, idr)
	}
}
func TestUDPInteropVector(t *testing.T) {
	path := os.Getenv("TVB_VECTOR")
	if path == "" {
		t.Skip("interop export optional")
	}
	a, _ := udpCipher(strings.Repeat("a", 32), make([]byte, 32))
	idr := append([]byte{0, 0, 0, 1, 0x67, 1, 0, 0, 0, 1, 0x68, 2, 0, 0, 0, 1, 0x65, 3}, bytes.Repeat([]byte{0x99}, 1200)...)
	delta := []byte{0, 0, 0, 1, 0x41, 8}
	var lines []string
	add := func(seq uint32, f []byte) {
		n := (len(f) + udpChunk - 1) / udpChunk
		for j := 0; j < n; j++ {
			lines = append(lines, hex.EncodeToString(udpPacket(a, seq, uint16(j), uint16(n), len(f), f[j*udpChunk:min(len(f), (j+1)*udpChunk)])))
		}
	}
	add(1, idr)
	add(2, delta)
	add(4, delta)
	add(5, idr)
	if e := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); e != nil {
		t.Fatal(fmt.Sprint(e))
	}
}

func TestGPUArgs(t *testing.T) {
	s := strings.Join(gpuArgs(ffargs(1920, 1080, 60, 20, "h264_nvenc", false), 60), " ")
	if strings.Contains(s, "hwdownload") || strings.Contains(s, "scale=") || strings.Contains(s, "-pix_fmt") || !strings.Contains(s, "-an -c:v h264_nvenc") {
		t.Fatal(s)
	}
}
func TestFECVector(t *testing.T) {
	path := os.Getenv("TVB_FEC_VECTOR")
	if path == "" {
		t.Skip("optional")
	}
	a, _ := udpCipher(strings.Repeat("a", 32), make([]byte, 32))
	f := append([]byte{0, 0, 0, 1, 0x67, 1, 0, 0, 0, 1, 0x68, 2, 0, 0, 0, 1, 0x65, 3}, bytes.Repeat([]byte{0x99}, 1200)...)
	n := (len(f) + udpChunk - 1) / udpChunk
	// Lose first data packet; parity and final data recover it. Also test parity arrives first.
	lines := []string{hex.EncodeToString(udpPacket(a, 1, uint16(fecFlag), uint16(n), len(f), fecParity(f, 0, n))), hex.EncodeToString(udpPacket(a, 1, 1, uint16(n), len(f), f[udpChunk:])), hex.EncodeToString(f)}
	if e := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); e != nil {
		t.Fatal(e)
	}
}

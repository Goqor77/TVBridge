package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCaptureFallbackAndUDP(t *testing.T) {
	oldFF, oldToken := ffmpeg, token
	defer func() { ffmpeg = oldFF; token = oldToken }()
	p := filepath.Join(t.TempDir(), "fake-ffmpeg")
	script := "#!/bin/sh\ncase \"$*\" in *ddagrab*) exit 1;; esac\nprintf '\\000\\000\\000\\001\\011\\360\\000\\000\\000\\001\\147\\002\\000\\000\\000\\001\\150\\003\\000\\000\\000\\001\\145\\004'\n"
	if e := os.WriteFile(p, []byte(script), 0700); e != nil {
		t.Fatal(e)
	}
	ffmpeg = p
	token = strings.Repeat("a", 32)
	var frames int
	err := captureFrames(context.Background(), 1280, 720, 60, 10, "h264_nvenc", false, false, h264Frames, func(f []byte) error { frames++; return nil })
	if err != io.EOF || frames != 1 {
		t.Fatal(err, frames)
	}
	c, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	server := httptest.NewServer(http.HandlerFunc(videoUDP))
	defer server.Close()
	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/video-udp?codec=h264&udpport=%d", server.URL, c.LocalAddr().(*net.UDPAddr).Port), nil)
	req.Header.Set("X-TVBridge-Key", token)
	resp, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.Status)
	}
	salt, e := hex.DecodeString(resp.Header.Get("X-TVBridge-UDP-Salt"))
	if e != nil {
		t.Fatal(e)
	}
	a, e := udpCipher(token, salt)
	if e != nil {
		t.Fatal(e)
	}
	c.SetReadDeadline(time.Now().Add(time.Second))
	b := make([]byte, 1200)
	n, _, e := c.ReadFromUDP(b)
	if e != nil {
		t.Fatal(e)
	}
	nonce := make([]byte, 12)
	copy(nonce[4:], b[4:10])
	f, e := a.Open(nil, nonce, b[16:n], b[:16])
	if e != nil || !bytes.Contains(f, []byte{0, 0, 0, 1, 0x65, 4}) {
		t.Fatal(e, f)
	}
}

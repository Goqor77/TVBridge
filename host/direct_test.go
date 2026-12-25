package main

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDirectConfig(t *testing.T) {
	for _, s := range []string{"example.com:48100", "192.168.1.4:48100"} {
		if _, e := directBase(s); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"https://example.com:48100", "a:0", "a:65536", "a:001", "a/b:48100", "a..b:48100", "a@b:48100"} {
		if _, e := directBase(s); e == nil {
			t.Fatal(s)
		}
	}
	p := filepath.Join(t.TempDir(), "cert.pem")
	_, a, e := directCertificate(p)
	if e != nil {
		t.Fatal(e)
	}
	_, b, e := directCertificate(p)
	if e != nil || a != b || len(a) != 64 {
		t.Fatal(a, b, e)
	}
}
func TestDirectRejects(t *testing.T) {
	old := token
	token = "00112233445566778899aabbccddeeff"
	defer func() { token = old }()
	h := directHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RemoteAddr != directPeer {
			t.Error(r.RemoteAddr)
		}
		w.WriteHeader(204)
	}))
	for _, v := range []struct {
		path, key string
		secure    bool
		code      int
	}{{"/ping", token, false, 403}, {"/dashboard", token, true, 404}, {"/pair", token, true, 404}, {"/video-udp", token, true, 404}, {"/ping?key=" + token, token, true, 404}, {"/ping", "bad", true, 401}, {"/ping", token, true, 204}} {
		r := httptest.NewRequest("GET", "http://example.com"+v.path, nil)
		r.RemoteAddr = "8.8.8.8:4000"
		if v.secure {
			r.TLS = &tls.ConnectionState{}
		}
		r.Header.Set("X-TVBridge-Key", v.key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != v.code {
			t.Fatalf("%s %d want %d", v.path, w.Code, v.code)
		}
	}
}
func TestDirectJava(t *testing.T) {
	if _, e := exec.LookPath("javac"); e != nil {
		t.Skip("JDK unavailable")
	}
	d := t.TempDir()
	src := filepath.Join("..", "android", "app", "src", "main", "java", "com", "tvbridge", "client")
	if b, e := exec.Command("javac", "-d", d, filepath.Join(src, "SmartConnect.java"), filepath.Join(src, "DirectTLS.java"), filepath.Join(src, "InstantInput.java"), "../tests/DirectTLSCheck.java").CombinedOutput(); e != nil {
		t.Fatalf("javac: %v %s", e, b)
	}
	cert, pin, e := directCertificate(filepath.Join(d, "cert.pem"))
	if e != nil {
		t.Fatal(e)
	}
	old := token
	token = "00112233445566778899aabbccddeeff"
	defer func() { token = old }()
	var requests, events atomic.Int32
	m := http.NewServeMux()
	m.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) { requests.Add(1); w.Write([]byte("ok")) })
	m.HandleFunc("/input-fast", func(w http.ResponseWriter, r *http.Request) {
		serveInstant(w, r, func(e Event) error { events.Add(1); return nil }, func() {})
	})
	srv := httptest.NewUnstartedServer(directHandler(m))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	srv.StartTLS()
	defer srv.Close()
	if b, e := exec.Command("java", "-cp", d, "com.tvbridge.client.DirectTLSCheck", srv.URL, pin, token).CombinedOutput(); e != nil {
		t.Fatalf("java: %v %s", e, b)
	} else if !strings.Contains(string(b), "OK") {
		t.Fatal(string(b))
	}
	if requests.Load() != 1 || events.Load() != 2 {
		t.Fatal(requests.Load(), events.Load())
	}
}

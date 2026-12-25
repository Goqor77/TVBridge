package tunnel

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRelay(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	const key = "0123456789abcdef0123456789abcdef"
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-TVBridge-Key") != key {
			t.Error("key lost")
		}
		switch r.URL.Path {
		case "/ping":
			io.WriteString(w, "pong")
		case "/control":
			b, _ := io.ReadAll(r.Body)
			w.Write(b)
		case "/video":
			w.Write([]byte("frame1"))
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
			w.Write([]byte("frame2"))
		default:
			t.Error("unexpected path")
		}
	}))
	defer local.Close()
	rel := httptest.NewTLSServer(NewRelay())
	defer rel.Close()
	roots := x509.NewCertPool()
	roots.AddCert(rel.Certificate())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan bool, 16)
	for i := 0; i < 4; i++ {
		go func() {
			_ = Connect(ctx, strings.TrimPrefix(rel.URL, "https://"), secret, key, strings.TrimPrefix(local.URL, "http://"), &tls.Config{RootCAs: roots}, func(b bool) { ready <- b })
		}()
	}
	for i := 0; i < 4; i++ {
		select {
		case <-ready:
		case <-time.After(3 * time.Second):
			t.Fatal("registration timeout")
		}
	}
	time.Sleep(40 * time.Millisecond)
	run := func(method, path, k, body string, code int, want string) {
		t.Helper()
		req, _ := http.NewRequest(method, rel.URL+"/r/"+ID(secret)+path, strings.NewReader(body))
		req.Header.Set("X-TVBridge-Key", k)
		res, e := rel.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		b, e := io.ReadAll(res.Body)
		if e != nil || res.StatusCode != code || !strings.Contains(string(b), want) {
			t.Fatalf("%s: %d %q %v", path, res.StatusCode, b, e)
		}
	}
	run("GET", "/host-status", key, "", 404, "")
	run("GET", "/ping", strings.Repeat("0", 32), "", 401, "")
	run("GET", "/ping", key, "", 200, "pong")
	run("POST", "/control", key, "hello", 200, "hello")
	run("GET", "/video", key, "", 200, "frame1frame2")
	run("GET", "/ping?key="+key, key, "", 400, "")
	run("GET", "/ping", key, "", 200, "pong")
	run("GET", "/ping", key, "", 503, "")
}

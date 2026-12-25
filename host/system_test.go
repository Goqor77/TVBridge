package main

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"tvbridge/tunnel"
)

func TestRemotePower(t *testing.T) {
	old := token
	token = "0123456789abcdef0123456789abcdef"
	defer func() { token = old; powerEnabled.Store(false); powerBusy.Store(false) }()
	calls := 0
	execute := func(a string) error {
		calls++
		if a != "restart" {
			t.Fatalf("unexpected action %s", a)
		}
		return nil
	}
	good := `{"action":"restart","confirm":true}`
	for _, v := range []struct {
		method, path, key, addr, content, body string
		enabled                                bool
		want                                   int
	}{
		{"GET", "/power", token, "192.168.1.2:1", "application/json", good, true, 405},
		{"POST", "/power", "wrong", "192.168.1.2:1", "application/json", good, true, 401},
		{"POST", "/power?key=" + token, token, "192.168.1.2:1", "application/json", good, true, 401},
		{"POST", "/power", token, "8.8.8.8:1", "application/json", good, true, 403},
		{"POST", "/power", token, "192.168.1.2:1", "text/plain", good, true, 415},
		{"POST", "/power", token, "192.168.1.2:1", "application/json", good, false, 403},
		{"POST", "/power", token, "192.168.1.2:1", "application/json", `{"action":"restart","confirm":false}`, true, 400},
		{"POST", "/power", token, "192.168.1.2:1", "application/json", `{"action":"other","confirm":true}`, true, 400},
		{"POST", "/power", token, "192.168.1.2:1", "application/json", good + ` {}`, true, 400},
		{"POST", "/power", token, "192.168.1.2:1", "application/json", good, true, 204},
	} {
		powerEnabled.Store(v.enabled)
		r := httptest.NewRequest(v.method, "http://pc"+v.path, strings.NewReader(v.body))
		r.RemoteAddr = v.addr
		r.Header.Set("X-TVBridge-Key", v.key)
		r.Header.Set("Content-Type", v.content)
		w := httptest.NewRecorder()
		handlePower(w, r, execute)
		if w.Code != v.want {
			t.Fatal(v, w.Code, w.Body.String())
		}
	}
	if calls != 1 || powerEnabled.Load() {
		t.Fatal(calls, powerEnabled.Load())
	}
	if tunnel.Allowed("/power", "POST") {
		t.Fatal("relay must not allow power")
	}
	powerEnabled.Store(true)
	r := httptest.NewRequest("POST", "https://pc/power", strings.NewReader(good))
	r.TLS = &tls.ConnectionState{}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-TVBridge-Key", token)
	w := httptest.NewRecorder()
	directHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlePower(w, r, func(string) error { return fmt.Errorf("simulated OS failure") })
	})).ServeHTTP(w, r)
	if w.Code != 500 || powerBusy.Load() || !powerEnabled.Load() {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestSessionActive(t *testing.T) {
	if sessionActive() {
		t.Fatal("unexpected active session")
	}
	streams <- struct{}{}
	if !sessionActive() {
		t.Fatal("video not active")
	}
	<-streams
	audioStreams <- struct{}{}
	if !sessionActive() {
		t.Fatal("audio not active")
	}
	<-audioStreams
	if sessionActive() {
		t.Fatal("not idle")
	}
}

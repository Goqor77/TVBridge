package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"tvbridge/tunnel"
)

func createTestCode(t *testing.T) string {
	t.Helper()
	r := httptest.NewRequest("POST", "http://127.0.0.1:47990/pair-start", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-TVBridge-Local", "pair")
	w := httptest.NewRecorder()
	pairStart(w, r)
	var data map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil {
		t.Fatal(w.Code, w.Body.String())
	}
	return data["code"].(string)
}
func attemptPair(code, addr string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://192.168.1.5:47990/pair", strings.NewReader(`{"code":"`+code+`"}`))
	r.RemoteAddr = addr
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	pairHandler(w, r)
	return w
}
func TestPairOnce(t *testing.T) {
	token = "12345678901234567890123456789012"
	pin := createTestCode(t)
	if len(pin) != 6 {
		t.Fatal(pin)
	}
	if w := attemptPair(pin, "8.8.8.8:99"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := attemptPair(pin, "192.168.1.2:99"); w.Code != 200 || !strings.Contains(w.Body.String(), token) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := attemptPair(pin, "192.168.1.2:99"); w.Code != 410 {
		t.Fatal(w.Code)
	}
	if tunnel.Allowed("/pair", "POST") || tunnel.Allowed("/pair-start", "POST") {
		t.Fatal("relay allows pairing")
	}
}
func TestPairLimits(t *testing.T) {
	pin := createTestCode(t)
	bad := "000000"
	if pin == bad {
		bad = "111111"
	}
	for i := 0; i < 5; i++ {
		if w := attemptPair(bad, "192.168.1.2:99"); w.Code != 401 {
			t.Fatal(w.Code)
		}
	}
	if w := attemptPair(pin, "192.168.1.2:99"); w.Code != 410 {
		t.Fatal(w.Code)
	}
	pin = createTestCode(t)
	pairing.Lock()
	pairing.expires = time.Now().Add(-time.Second)
	pairing.Unlock()
	if w := attemptPair(pin, "192.168.1.2:99"); w.Code != 410 {
		t.Fatal(w.Code)
	}
}
func TestPairStartLocalOnly(t *testing.T) {
	for _, addr := range []string{"192.168.1.2:99", "127.0.0.1:99"} {
		r := httptest.NewRequest("POST", "http://127.0.0.1:47990/pair-start", nil)
		r.RemoteAddr = addr
		r.Header.Set("X-TVBridge-Local", "pair")
		r.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		pairStart(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}
func TestIdentityPersists(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("APPDATA", root)
	a, e := loadIdentity()
	if e != nil {
		t.Fatal(e)
	}
	b, e := loadIdentity()
	if e != nil || a != b || len(a.Key) != 32 {
		t.Fatal(e)
	}
}
func TestDiscoveryProof(t *testing.T) {
	key, nonce, ip := "12345678901234567890123456789012", "00000000000000000000000000000000", "192.168.1.1"
	a := discoveryProof(key, nonce, ip, 48080)
	if len(a) != 64 || a != discoveryProof(key, nonce, ip, 48080) || a == discoveryProof(key, nonce, ip, 47990) || a == discoveryProof(key, nonce, "192.168.1.2", 48080) {
		t.Fatal(a)
	}
}

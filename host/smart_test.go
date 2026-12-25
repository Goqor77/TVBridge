package main

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"testing"
	"tvbridge/tunnel"
)

func TestRouteProof(t *testing.T) {
	old := token
	defer func() { token = old }()
	token = "0123456789abcdef0123456789abcdef"
	nonce := "fedcba9876543210fedcba9876543210"
	for _, v := range []struct {
		addr, method, n string
		code            int
	}{{"192.168.1.5:22", "GET", nonce, 200}, {"100.64.1.2:22", "GET", nonce, 200}, {"8.8.8.8:22", "GET", nonce, 403}, {"192.168.1.5:22", "POST", nonce, 403}, {"192.168.1.5:22", "GET", "wrong", 400}} {
		r := httptest.NewRequest(v.method, "/route-proof?nonce="+v.n, nil)
		r.RemoteAddr = v.addr
		w := httptest.NewRecorder()
		routeProofHandler(w, r)
		if w.Code != v.code {
			t.Fatalf("%+v: %d", v, w.Code)
		}
		if w.Code == 200 && (!tunnel.Hex(w.Body.String(), 64) || w.Body.String() != routeProof(token, nonce) || w.Body.String() == routeProof(token, "00000000000000000000000000000000")) {
			t.Fatal("bad proof")
		}
	}
	if tunnel.Allowed("/route-proof", "GET") {
		t.Fatal("proof exposed through relay")
	}
}

func TestSmartConnectJava(t *testing.T) {
	if _, e := exec.LookPath("javac"); e != nil {
		t.Skip("JDK unavailable")
	}
	if _, e := exec.LookPath("java"); e != nil {
		t.Skip("JDK unavailable")
	}
	d := t.TempDir()
	src := filepath.Join("..", "android", "app", "src", "main", "java", "com", "tvbridge", "client", "SmartConnect.java")
	if b, e := exec.Command("javac", "-d", d, src, "../tests/SmartConnectCheck.java").CombinedOutput(); e != nil {
		t.Fatalf("javac: %v %s", e, b)
	}
	old := token
	token = "0123456789abcdef0123456789abcdef"
	defer func() { token = old }()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-TVBridge-Key") != "" {
			t.Error("client sent secret before proof")
		}
		routeProofHandler(w, r)
	}))
	defer server.Close()
	if b, e := exec.Command("java", "-cp", d, "com.tvbridge.client.SmartConnectCheck", routeProof(token, "fedcba9876543210fedcba9876543210"), server.URL).CombinedOutput(); e != nil {
		t.Fatalf("java: %v %s", e, b)
	} else {
		t.Log(string(b))
	}
}

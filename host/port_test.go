package main

import (
	"net"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestOccupiedPortFallback(t *testing.T) {
	busy, e := net.Listen("tcp4", ":0")
	if e != nil {
		t.Fatal(e)
	}
	defer busy.Close()
	p := busy.Addr().(*net.TCPAddr).Port
	l, actual, e := bindHost([]int{p, 0})
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	if actual != 0 || l.Addr().(*net.TCPAddr).Port == p {
		t.Fatal("did not use alternate listener")
	}
}
func TestAlternatePortDashboard(t *testing.T) {
	setPort(48080)
	defer setPort(defaultPort)
	for _, h := range []string{"127.0.0.1:48080", "localhost:48080", "127.0.0.1:47990", "evil.example:48080"} {
		r := httptest.NewRequest("GET", "http://"+h+"/host-status", nil)
		r.RemoteAddr = "127.0.0.1:50000"
		w := httptest.NewRecorder()
		hostStatus(w, r)
		want := 403
		if h == "127.0.0.1:"+strconv.Itoa(port) || h == "localhost:"+strconv.Itoa(port) {
			want = 200
		}
		if w.Code != want {
			t.Fatal(h, w.Code, want)
		}
	}
}

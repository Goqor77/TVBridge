package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestInstantJava(t *testing.T) {
	if _, e := exec.LookPath("javac"); e != nil {
		t.Skip("JDK unavailable")
	}
	if _, e := exec.LookPath("java"); e != nil {
		t.Skip("JDK unavailable")
	}
	d := t.TempDir()
	src := filepath.Join("..", "android", "app", "src", "main", "java", "com", "tvbridge", "client", "InstantInput.java")
	if b, e := exec.Command("javac", "-d", d, src, filepath.Join(filepath.Dir(src), "DirectTLS.java"), filepath.Join(filepath.Dir(src), "SmartConnect.java"), "../tests/InstantCheck.java").CombinedOutput(); e != nil {
		t.Fatalf("javac: %v %s", e, b)
	}
	old := token
	token = "00112233445566778899aabbccddeeff"
	defer func() { token = old }()
	events := make(chan Event, 10)
	released := make(chan bool, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serveInstant(w, r, func(e Event) error {
			events <- e
			if e.Type == "pad" {
				return fmt.Errorf("mock pad failure")
			}
			return nil
		}, func() { released <- true })
	}))
	defer srv.Close()
	if b, e := exec.Command("java", "-cp", d, "com.tvbridge.client.InstantCheck", srv.URL, token).CombinedOutput(); e != nil {
		t.Fatalf("java: %v %s", e, b)
	} else {
		t.Log(string(b))
	}
	for _, want := range []Event{{Type: "click", Key: 1, Down: true}, {Type: "click", Key: 1}, {Type: "pad", Buttons: 4096}, {Type: "release"}} {
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("got %+v want %+v", got, want)
			}
		case <-time.After(time.Second):
			t.Fatal("missing event")
		}
	}
	for i := 0; i < 2; i++ {
		select {
		case <-released:
		case <-time.After(time.Second):
			t.Fatal("release missing")
		}
	}
}

package main

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInstantInput(t *testing.T) {
	old := token
	token = "00112233445566778899aabbccddeeff"
	defer func() { token = old }()
	events := make(chan Event, 20)
	released := make(chan bool, 10)
	mux := http.NewServeMux()
	mux.HandleFunc("/input-fast", func(w http.ResponseWriter, r *http.Request) {
		serveInstant(w, r, func(e Event) error {
			events <- e
			if e.Type == "pad" {
				return fmt.Errorf("pad error")
			}
			return nil
		}, func() { released <- true })
	})
	mux.HandleFunc("/control", control)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dial := func(key string) (net.Conn, *bufio.Reader, string) {
		t.Helper()
		c, e := net.Dial("tcp", strings.TrimPrefix(srv.URL, "http://"))
		if e != nil {
			t.Fatal(e)
		}
		c.SetDeadline(time.Now().Add(4 * time.Second))
		fmt.Fprintf(c, "GET /input-fast HTTP/1.1\r\nHost: localhost\r\nConnection: Upgrade\r\nUpgrade: tvbridge-input-v1\r\nX-TVBridge-Key: %s\r\n\r\n", key)
		r := bufio.NewReader(c)
		line, e := r.ReadString('\n')
		if e != nil {
			t.Fatal(e)
		}
		for {
			l, e := r.ReadString('\n')
			if e != nil {
				t.Fatal(e)
			}
			if l == "\r\n" {
				break
			}
		}
		return c, r, line
	}
	c, _, line := dial("bad")
	c.Close()
	if !strings.Contains(line, "401") {
		t.Fatal(line)
	}
	c, r, line := dial(token)
	defer c.Close()
	if !strings.Contains(line, "101") {
		t.Fatal(line)
	}
	c2, _, line := dial(token)
	c2.Close()
	if !strings.Contains(line, "409") {
		t.Fatal(line)
	}
	req, _ := http.NewRequest("POST", srv.URL+"/control", strings.NewReader(`{"type":"ping"}`))
	req.Header.Set("X-TVBridge-Key", token)
	resp, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 409 {
		t.Fatal(resp.StatusCode)
	}
	for _, ev := range []Event{{Type: "click", Key: 1, Down: true}, {Type: "click", Key: 1}, {Type: "click", Key: 2, Down: true}, {Type: "pad", Buttons: 4096}, {Type: "neutral"}, {Type: "ping"}} {
		b, _ := json.Marshal(ev)
		binary.Write(c, binary.BigEndian, uint16(len(b)))
		c.Write(b)
	}
	acks := make([]byte, 6)
	if _, e := io.ReadFull(r, acks); e != nil || string(acks) != string([]byte{0, 0, 0, 1, 0, 0}) {
		t.Fatal(acks, e)
	}
	for i, want := range []Event{{Type: "click", Key: 1, Down: true}, {Type: "click", Key: 1}, {Type: "click", Key: 2, Down: true}, {Type: "pad", Buttons: 4096}, {Type: "neutral"}, {Type: "ping"}} {
		select {
		case got := <-events:
			if got != want {
				t.Fatal(i, got, want)
			}
		case <-time.After(time.Second):
			t.Fatal("event timeout")
		}
	}
	c.Close()
	for i := 0; i < 2; i++ {
		select {
		case <-released:
		case <-time.After(time.Second):
			t.Fatal("release missing")
		}
	}
	// Check that the server accepts a new session after the previous socket closes.
	c3, _, line := dial(token)
	c3.Close()
	if !strings.Contains(line, "101") {
		t.Fatal(line)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-released:
		case <-time.After(time.Second):
			t.Fatal("release missing")
		}
	}
	controlMu.Lock()
	active := instantActive
	controlMu.Unlock()
	if active {
		t.Fatal("stuck active session")
	}
}

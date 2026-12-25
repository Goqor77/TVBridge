package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Owned under controlMu. Legacy HTTP cannot interleave with a live channel.
var instantActive bool

const instantProtocol = "tvbridge-input-v1"

func instantHandler(w http.ResponseWriter, r *http.Request) {
	serveInstant(w, r, applyInput, releaseInput)
}

func serveInstant(w http.ResponseWriter, r *http.Request, apply func(Event) error, release func()) {
	if r.Method != http.MethodGet || !strings.EqualFold(r.Header.Get("Upgrade"), instantProtocol) || !strings.EqualFold(r.Header.Get("Connection"), "Upgrade") {
		http.Error(w, "Upgrade required", 400)
		return
	}
	if r.Header.Get("X-TVBridge-Key") == "" || r.URL.RawQuery != "" {
		http.Error(w, "Header key required", 401)
		return
	}
	if !auth(w, r) {
		return
	}
	h, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Upgrade unavailable", 501)
		return
	}
	controlMu.Lock()
	if instantActive {
		controlMu.Unlock()
		http.Error(w, "Input channel busy", 409)
		return
	}
	c, b, e := h.Hijack()
	if e != nil {
		controlMu.Unlock()
		return
	}
	instantActive = true
	// Clear only previously injected inputs; never release physical mouse buttons.
	release()
	controlMu.Unlock()
	defer func() { c.Close(); controlMu.Lock(); release(); instantActive = false; controlMu.Unlock() }()
	if t, ok := c.(*net.TCPConn); ok {
		t.SetNoDelay(true)
	}
	c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, e = fmt.Fprintf(b, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: %s\r\n\r\n", instantProtocol); e != nil {
		return
	}
	if b.Flush() != nil {
		return
	}
	for {
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		var header [2]byte
		if _, e = io.ReadFull(b, header[:]); e != nil {
			return
		}
		n := int(binary.BigEndian.Uint16(header[:]))
		if n < 1 || n > 2048 {
			return
		}
		data := make([]byte, n)
		if _, e = io.ReadFull(b, data); e != nil {
			return
		}
		var ev Event
		if json.Unmarshal(data, &ev) != nil {
			return
		}
		controlMu.Lock()
		err := apply(ev)
		controlMu.Unlock()
		ack := byte(0)
		if err != nil {
			ack = 2
			if ev.Type == "pad" {
				ack = 1
			}
		}
		c.SetWriteDeadline(time.Now().Add(2 * time.Second))
		if _, e = c.Write([]byte{ack}); e != nil {
			return
		}
		if ev.Type == "release" {
			return
		}
	}
}

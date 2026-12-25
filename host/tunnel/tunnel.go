// Package tunnel implements a TLS reverse HTTP relay. The relay is trusted with plaintext.
package tunnel

import (
	"bufio"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
)

const Workers = 8
const maxSlots = 256

func Hash(s string) string    { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func ID(secret string) string { return Hash(secret)[:24] }
func Hex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func Allowed(path, method string) bool {
	switch path {
	case "/ping", "/info", "/games", "/displays", "/cover", "/video", "/preview", "/audio", "/rumble":
		return method == "GET"
	case "/launch", "/control":
		return method == "POST"
	}
	return false
}

// Validate the public hostname, with optional HTTPS port. No path, credentials or query.
func Address(s string) (string, error) {
	u, e := url.Parse("https://" + s)
	if e != nil || u.Host != s || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(s, "/\\?#@ \t\r\n") {
		return "", fmt.Errorf("relay must be hostname[:port]")
	}
	return u.Host, nil
}

type slot struct {
	c     net.Conn
	hash  string
	taken chan struct{}
}
type Relay struct {
	mu    sync.Mutex
	idle  map[string]map[*slot]bool
	total int
	live  chan struct{}
}

func NewRelay() *Relay {
	return &Relay{idle: make(map[string]map[*slot]bool), live: make(chan struct{}, maxSlots)}
}
func (r *Relay) remove(id string, s *slot) bool { // locked
	m := r.idle[id]
	if !m[s] {
		return false
	}
	delete(m, s)
	r.total--
	if len(m) == 0 {
		delete(r.idle, id)
	}
	return true
}
func (r *Relay) register(w http.ResponseWriter, q *http.Request) {
	secret, k := q.Header.Get("X-TVBridge-Register"), q.Header.Get("X-TVBridge-Verifier")
	if q.Method != "POST" || q.ProtoMajor != 1 || q.Header.Get("Upgrade") != "tvbridge" || !Hex(secret, 64) || !Hex(k, 64) || q.ContentLength != 0 || len(q.TransferEncoding) > 0 {
		http.Error(w, "invalid registration", 400)
		return
	}
	select {
	case r.live <- struct{}{}:
	default:
		http.Error(w, "relay busy", 503)
		return
	}
	owned := true
	defer func() {
		if owned {
			<-r.live
		}
	}()
	id := ID(secret)
	r.mu.Lock()
	if len(r.idle[id]) >= Workers || r.total >= maxSlots {
		r.mu.Unlock()
		http.Error(w, "relay busy", 503)
		return
	}
	r.mu.Unlock()
	h, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "HTTP/1.1 required", 400)
		return
	}
	c, b, e := h.Hijack()
	if e != nil {
		return
	}
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, e = b.WriteString("HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: tvbridge\r\n\r\n"); e == nil {
		e = b.Flush()
	}
	if e != nil {
		c.Close()
		return
	}
	c.SetDeadline(time.Time{})
	s := &slot{c: c, hash: k, taken: make(chan struct{})}
	r.mu.Lock()
	if r.idle[id] == nil {
		r.idle[id] = make(map[*slot]bool)
	}
	if len(r.idle[id]) >= Workers || r.total >= maxSlots {
		r.mu.Unlock()
		c.Close()
		return
	}
	r.idle[id][s] = true
	r.total++
	r.mu.Unlock()
	timer := time.NewTimer(75 * time.Second)
	defer timer.Stop()
	select {
	case <-s.taken:
		owned = false
	case <-timer.C:
		r.mu.Lock()
		removed := r.remove(id, s)
		r.mu.Unlock()
		if removed {
			c.Close()
		} else {
			owned = false
		}
	}
}
func (r *Relay) ServeHTTP(w http.ResponseWriter, q *http.Request) {
	if q.URL.Path == "/register" {
		r.register(w, q)
		return
	}
	if q.URL.Path == "/health" && q.Method == "GET" {
		w.Write([]byte("TVBridge relay 0.4\n"))
		return
	}
	p := strings.SplitN(strings.TrimPrefix(q.URL.Path, "/r/"), "/", 2)
	if !strings.HasPrefix(q.URL.Path, "/r/") || len(p) != 2 || !Hex(p[0], 24) || !Allowed("/"+p[1], q.Method) {
		http.NotFound(w, q)
		return
	}
	if q.Header.Get("Upgrade") != "" || q.URL.Query().Has("key") || q.ContentLength > 8192 {
		http.Error(w, "invalid request", 400)
		return
	}
	q.Body = http.MaxBytesReader(w, q.Body, 8192)
	key := q.Header.Get("X-TVBridge-Key")
	if !Hex(key, 32) {
		http.Error(w, "pairing key required", 401)
		return
	}
	hash := Hash(key)
	var s *slot
	r.mu.Lock()
	m := r.idle[p[0]]
	for candidate := range m {
		if subtle.ConstantTimeCompare([]byte(candidate.hash), []byte(hash)) == 1 {
			s = candidate
			r.remove(p[0], s)
			close(s.taken)
			break
		}
	}
	had := len(m) > 0
	r.mu.Unlock()
	if s == nil {
		if had {
			http.Error(w, "wrong pairing key", 401)
		} else {
			http.Error(w, "PC offline or busy", 503)
		}
		return
	}
	defer func() { s.c.Close(); <-r.live }()
	s.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, e := s.c.Write([]byte{1}); e != nil {
		http.Error(w, "PC reconnecting", 503)
		return
	}
	s.c.SetWriteDeadline(time.Time{})
	var once sync.Once
	tr := &http.Transport{DisableKeepAlives: true, DisableCompression: true, ResponseHeaderTimeout: 15 * time.Second, DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		var c net.Conn
		once.Do(func() { c = s.c })
		if c == nil {
			return nil, fmt.Errorf("tunnel consumed")
		}
		return c, nil
	}}
	defer tr.CloseIdleConnections()
	proxy := &httputil.ReverseProxy{Transport: tr, FlushInterval: -1, Rewrite: func(pr *httputil.ProxyRequest) {
		pr.Out.URL.Scheme = "http"
		pr.Out.URL.Host = "host.internal"
		pr.Out.URL.Path = "/" + p[1]
		pr.Out.URL.RawPath = ""
		pr.Out.Host = "host.internal"
		pr.Out.Header = make(http.Header)
		pr.Out.Header.Set("X-TVBridge-Key", key)
		if ct := q.Header.Get("Content-Type"); ct != "" {
			pr.Out.Header.Set("Content-Type", ct)
		}
		pr.Out.Close = true
	}, ErrorHandler: func(w http.ResponseWriter, r *http.Request, e error) { http.Error(w, "PC connection interrupted", 502) }}
	proxy.ServeHTTP(w, q)
}

// Connect opens one outbound TLS slot. It forwards only to the dedicated local endpoint.
func Connect(ctx context.Context, address, secret, key, local string, config *tls.Config, ready func(bool)) error {
	host, _, e := net.SplitHostPort(address)
	if e != nil {
		host = address
		address = net.JoinHostPort(host, "443")
	}
	cfg := config.Clone()
	cfg.ServerName = host
	cfg.NextProtos = []string{"http/1.1"}
	cfg.MinVersion = tls.VersionTLS12
	d := tls.Dialer{NetDialer: &net.Dialer{Timeout: 8 * time.Second}, Config: cfg}
	c, e := d.DialContext(ctx, "tcp", address)
	if e != nil {
		return e
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, e = fmt.Fprintf(c, "POST /register HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: tvbridge\r\nContent-Length: 0\r\nX-TVBridge-Register: %s\r\nX-TVBridge-Verifier: %s\r\n\r\n", address, secret, Hash(key)); e != nil {
		return e
	}
	br := bufio.NewReader(c)
	resp, e := http.ReadResponse(br, &http.Request{Method: "POST"})
	if e != nil {
		return e
	}
	if resp.StatusCode != 101 {
		return fmt.Errorf("relay registration HTTP %d", resp.StatusCode)
	}
	c.SetDeadline(time.Now().Add(95 * time.Second))
	ready(true)
	defer ready(false)
	b, e := br.ReadByte()
	if e != nil {
		return e
	}
	if b != 1 {
		return fmt.Errorf("invalid relay signal")
	}
	c.SetDeadline(time.Time{})
	localConn, e := net.DialTimeout("tcp", local, 3*time.Second)
	if e != nil {
		return e
	}
	defer localConn.Close()
	done := make(chan struct{})
	go func() { io.Copy(localConn, br); localConn.Close(); close(done) }()
	io.Copy(c, localConn)
	c.Close()
	<-done
	return nil
}

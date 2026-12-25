package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
	"tvbridge/tunnel"
)

type remoteIdentity struct {
	Secret string `json:"secret"`
	Key    string `json:"key"`
}

var remoteAddr, remoteID string
var remoteSlots atomic.Int32

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}
func loadIdentity() (remoteIdentity, error) {
	var v remoteIdentity
	root, e := os.UserConfigDir()
	if e != nil {
		return v, e
	}
	dir := filepath.Join(root, "TVBridge")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return v, e
	}
	p := filepath.Join(dir, "identity.json")
	b, e := os.ReadFile(p)
	if e == nil {
		e = json.Unmarshal(b, &v)
		if e != nil || !tunnel.Hex(v.Secret, 64) || !tunnel.Hex(v.Key, 32) {
			return v, fmt.Errorf("invalid identity file: %s", p)
		}
		return v, nil
	}
	if !os.IsNotExist(e) {
		return v, e
	}
	secret, e := randomHex(32)
	if e != nil {
		return v, e
	}
	key, e := randomHex(16)
	if e != nil {
		return v, e
	}
	v = remoteIdentity{secret, key}
	b, _ = json.Marshal(v)
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return v, e
	}
	_, e = f.Write(b)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	return v, e
}
func remoteHandler(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !tunnel.Allowed(r.URL.Path, r.Method) || r.URL.Query().Has("key") {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-TVBridge-Key") == "" {
			http.Error(w, "pairing key required", 401)
			return
		}
		if !auth(w, r) {
			return
		}
		r.RemoteAddr = "100.64.0.1:1"
		mux.ServeHTTP(w, r)
	})
}
func startIntegrated(dir string, mux http.Handler) {
	b, e := os.ReadFile(filepath.Join(dir, "remote.json"))
	if e != nil {
		if !os.IsNotExist(e) {
			log.Println("Remote config:", e)
		}
		return
	}
	var c struct {
		Relay string `json:"relay"`
	}
	if e = json.Unmarshal(b, &c); e != nil {
		log.Println(e)
		return
	}
	a, e := tunnel.Address(c.Relay)
	if e != nil {
		log.Println(e)
		return
	}
	v, e := loadIdentity()
	if e != nil {
		log.Println(e)
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		log.Println(e)
		return
	}
	remoteAddr = a
	remoteID = tunnel.ID(v.Secret)
	token = v.Key
	go (&http.Server{Handler: remoteHandler(mux), ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 8192}).Serve(l)
	for i := 0; i < tunnel.Workers; i++ {
		go func() {
			for {
				e := tunnel.Connect(context.Background(), a, v.Secret, v.Key, l.Addr().String(), &tls.Config{}, func(ready bool) {
					if ready {
						remoteSlots.Add(1)
					} else {
						remoteSlots.Add(-1)
					}
				})
				if e != nil {
					time.Sleep(2 * time.Second)
				} else {
					time.Sleep(50 * time.Millisecond)
				}
			}
		}()
	}
	log.Printf("Remote ID: %s / %s", a, remoteID)
}

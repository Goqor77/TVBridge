package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const pairLifetime = 2 * time.Minute

var pairing struct {
	sync.Mutex
	code     string
	expires  time.Time
	attempts int
}

func localDashboardRequest(r *http.Request) bool {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	return net.ParseIP(h).IsLoopback() && (r.Host == "127.0.0.1:"+strconv.Itoa(port) || r.Host == "localhost:"+strconv.Itoa(port))
}
func pairStart(w http.ResponseWriter, r *http.Request) {
	if !localDashboardRequest(r) || r.Method != "POST" || r.Header.Get("X-TVBridge-Local") != "pair" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host) {
		http.Error(w, "Local dashboard only", 403)
		return
	}
	n, e := rand.Int(rand.Reader, big.NewInt(1000000))
	if e != nil {
		http.Error(w, "Random unavailable", 500)
		return
	}
	pairing.Lock()
	defer pairing.Unlock()
	pairing.code = fmt.Sprintf("%06d", n.Int64())
	pairing.expires = time.Now().Add(pairLifetime)
	pairing.attempts = 0
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"code": pairing.code, "seconds": int(pairLifetime.Seconds())})
}
func pairHandler(w http.ResponseWriter, r *http.Request) {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	// Pairing is deliberately LAN-only; never reachable through the relay.
	if ip == nil || !ip.IsPrivate() || r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Trusted LAN POST only", 403)
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 128)).Decode(&body) != nil || len(body.Code) != 6 {
		http.Error(w, "Invalid code", 400)
		return
	}
	pairing.Lock()
	defer pairing.Unlock()
	if pairing.code == "" || time.Now().After(pairing.expires) || pairing.attempts >= 5 {
		http.Error(w, "Generate a new code on PC", 410)
		return
	}
	if subtle.ConstantTimeCompare([]byte(body.Code), []byte(pairing.code)) != 1 {
		pairing.attempts++
		http.Error(w, "Incorrect code", 401)
		return
	}
	pairing.code = ""
	pairing.expires = time.Time{}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	remote := remoteConnectionAddress()
	json.NewEncoder(w).Encode(map[string]string{"key": token, "name": hostName(), "remote": remote, "direct": directAddress, "direct_pin": directPin})
}
func discoveryProof(key, nonce, addresses string, p int) string {
	mac := hmac.New(sha256.New, []byte(key))
	fmt.Fprintf(mac, "TVBRIDGE_V3|%s|%d|%s", nonce, p, addresses)
	return hex.EncodeToString(mac.Sum(nil))
}

func remoteConnectionAddress() string {
	if remoteID != "" {
		return remoteAddr + "/" + remoteID
	}
	return ""
}

func pairActive() bool {
	pairing.Lock()
	defer pairing.Unlock()
	return pairing.code != "" && time.Now().Before(pairing.expires) && pairing.attempts < 5
}

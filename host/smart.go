package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"tvbridge/tunnel"
)

// A fresh challenge proves possession of the pairing key without sending the key
// to an unverified address. This is not encryption or protection from an active LAN MITM.
func routeProof(key, nonce string) string {
	m := hmac.New(sha256.New, []byte(key))
	fmt.Fprint(m, "TVBRIDGE_ROUTE_V1|"+nonce)
	return hex.EncodeToString(m.Sum(nil))
}
func routeProofHandler(w http.ResponseWriter, r *http.Request) {
	h, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil || !privateIP(net.ParseIP(h)) || r.Method != http.MethodGet {
		http.Error(w, "Private GET only", 403)
		return
	}
	nonce := r.URL.Query().Get("nonce")
	if !tunnel.Hex(nonce, 32) || !tunnel.Hex(token, 32) {
		http.Error(w, "Invalid nonce", 400)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, routeProof(token, nonce))
}

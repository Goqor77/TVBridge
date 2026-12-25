package main

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync/atomic"
)

var powerEnabled atomic.Bool
var powerBusy atomic.Bool

// Video and audio handlers hold their slots only while the stream is active.
func sessionActive() bool { return len(streams) > 0 || len(audioStreams) > 0 }

// Remote power is off on each host start. Only the user at the Windows host
// can enable it. The public relay deliberately does not expose this endpoint.
func handlePower(w http.ResponseWriter, r *http.Request, execute func(string) error) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "POST required", 405)
		return
	}
	if r.URL.Query().Has("key") || token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-TVBridge-Key")), []byte(token)) != 1 {
		http.Error(w, "Invalid credentials", 401)
		return
	}
	if !auth(w, r) {
		return
	}
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "JSON required", 415)
		return
	}
	if !powerEnabled.Load() {
		http.Error(w, "Remote power disabled on PC", 403)
		return
	}
	var body struct {
		Action  string `json:"action"`
		Confirm bool   `json:"confirm"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil || d.Decode(new(any)) != io.EOF || !body.Confirm || (body.Action != "shutdown" && body.Action != "restart") {
		http.Error(w, "Invalid action or confirmation", 400)
		return
	}
	if !powerBusy.CompareAndSwap(false, true) {
		http.Error(w, "Power request already submitted", 409)
		return
	}
	if !powerEnabled.Load() {
		powerBusy.Store(false)
		http.Error(w, "Remote power disabled on PC", 403)
		return
	}
	if err := execute(body.Action); err != nil {
		powerBusy.Store(false)
		log.Printf("Power request failed: %v", err)
		http.Error(w, "Windows rejected power request", 500)
		return
	}
	log.Printf("Authorized remote power request: %s", body.Action)
	// No automatic retry. Disable until the user explicitly enables again.
	powerEnabled.Store(false)
	powerBusy.Store(false)
	w.WriteHeader(204)
}
func powerHandler(w http.ResponseWriter, r *http.Request) { handlePower(w, r, platformPower) }

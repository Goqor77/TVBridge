package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// ID changes if the Windows display name or its desktop rectangle changes.
// An explicit selection is never silently replaced by another screen.
type Display struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Primary  bool   `json:"primary"`
	Label    string `json:"label,omitempty"`
	Adapter  string `json:"adapter,omitempty"`
	Refresh  int    `json:"refresh,omitempty"`
	identity string // monitor interface identity, never exported to clients
}

func displayID(d Display) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d|%d|%t", d.Name, d.X, d.Y, d.Width, d.Height, d.Primary) + d.identity))
	return fmt.Sprintf("%x", sum[:16])
}
func findDisplay(id string, displays []Display) (*Display, error) {
	if id == "" {
		return nil, nil
	}
	for _, d := range displays {
		if d.ID == id && d.Width > 0 && d.Height > 0 {
			return &d, nil
		}
	}
	return nil, fmt.Errorf("Selected display unavailable or changed; select it again")
}
func requestedDisplay(r *http.Request) (*Display, error) {
	id := r.URL.Query().Get("display")
	if id == "" {
		return nil, nil
	}
	ds, e := listDisplays()
	if e != nil {
		return nil, e
	}
	return findDisplay(id, ds)
}
func displaysHandler(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	if r.Method != "GET" {
		http.Error(w, "GET only", 405)
		return
	}
	ds, e := listDisplays()
	if e != nil {
		http.Error(w, e.Error(), 503)
		return
	}
	if ds == nil {
		ds = []Display{}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(ds)
}
func regionArgs(base []string, d Display) []string {
	a := append([]string{}, base[:9]...)
	a = append(a, "-offset_x", strconv.Itoa(d.X), "-offset_y", strconv.Itoa(d.Y), "-video_size", fmt.Sprintf("%dx%d", d.Width, d.Height))
	return append(a, base[9:]...)
}

// Cancel on a layout change; never intentionally switch to a different monitor.
func monitorGuard(ctx context.Context, d *Display) (context.Context, context.CancelFunc) {
	c, cancel := context.WithCancel(ctx)
	if d != nil {
		go func() {
			t := time.NewTicker(500 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-c.Done():
					return
				case <-t.C:
					ds, e := listDisplays()
					if e == nil {
						_, e = findDisplay(d.ID, ds)
					}
					if e != nil {
						log.Println("Display changed; stopping selected screen capture:", e)
						cancel()
						return
					}
				}
			}
		}()
	}
	return c, cancel
}

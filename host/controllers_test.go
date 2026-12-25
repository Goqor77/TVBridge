package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestControllerSlotsAndRumble(t *testing.T) {
	old := token
	token = "controller-test"
	defer func() {
		token = old
		for i := range rumble {
			rumble[i].Store(0)
			rumbleReady[i].Store(false)
		}
	}()
	for i := 0; i < 4; i++ {
		rumble[i].Store(uint32((i+1)*256 + i))
		rumbleReady[i].Store(true)
	}
	for _, tc := range []struct {
		q                  string
		code, large, small int
	}{{"", 200, 1, 0}, {"?player=0", 200, 1, 0}, {"?player=1", 200, 2, 1}, {"?player=2", 200, 3, 2}, {"?player=3", 200, 4, 3}, {"?player=-1", 400, 0, 0}, {"?player=4", 400, 0, 0}, {"?player=no", 400, 0, 0}} {
		r := httptest.NewRequest("GET", "/rumble"+tc.q, nil)
		r.RemoteAddr = "192.168.1.2:1234"
		r.Header.Set("X-TVBridge-Key", token)
		w := httptest.NewRecorder()
		rumbleHandler(w, r)
		if w.Code != tc.code {
			t.Fatalf("%s: %d", tc.q, w.Code)
		}
		if tc.code == 200 {
			var got struct {
				Large, Small int
				Available    bool
			}
			if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Large != tc.large || got.Small != tc.small || !got.Available {
				t.Fatal(tc, got)
			}
		}
	}
	var e Event
	if json.Unmarshal([]byte(`{"type":"pad","buttons":4096}`), &e) != nil || e.Player != 0 || !validPlayer(e.Player) {
		t.Fatal("legacy pad")
	}
	if validPlayer(-1) || validPlayer(4) {
		t.Fatal("invalid slot")
	}
}

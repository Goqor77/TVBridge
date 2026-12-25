package main

import (
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestDisplaySelection(t *testing.T) {
	d := Display{Name: `\\.\DISPLAY2`, X: -1920, Y: 0, Width: 1920, Height: 1080}
	d.ID = displayID(d)
	got, e := findDisplay(d.ID, []Display{d})
	if e != nil || !reflect.DeepEqual(*got, d) {
		t.Fatal(got, e)
	}
	moved := d
	moved.X = 0
	moved.ID = displayID(moved)
	if _, e = findDisplay(d.ID, []Display{moved}); e == nil {
		t.Fatal("accepted changed rectangle")
	}
	if v, e := findDisplay("", nil); e != nil || v != nil {
		t.Fatal(v, e)
	}
	a := regionArgs(ffargs(1280, 720, 60, 10, "h264_nvenc", false), d)
	want := []string{"-offset_x", "-1920", "-offset_y", "0", "-video_size", "1920x1080", "-i", "desktop"}
	if !reflect.DeepEqual(a[9:17], want) {
		t.Fatal(a)
	}
}
func TestDisplayListRequiresAuth(t *testing.T) {
	r := httptest.NewRequest("GET", "/displays", nil)
	r.RemoteAddr = "127.0.0.1:8888"
	w := httptest.NewRecorder()
	displaysHandler(w, r)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}

func TestDisplayPhysicalIdentity(t *testing.T) {
	a := Display{Name: "DISPLAY2", Width: 1920, Height: 1080, identity: "monitor-A"}
	b := a
	b.identity = "monitor-B"
	if displayID(a) == displayID(b) {
		t.Fatal("different monitor identity")
	}
	b = a
	b.Refresh = 120
	b.Label = "Friendly name"
	if displayID(a) != displayID(b) {
		t.Fatal("metadata should not invalidate selection")
	}
}

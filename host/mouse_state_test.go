package main

import "testing"

func TestMouseState(t *testing.T) {
	var s mouseState
	if f := s.release(); f != 0 {
		t.Fatalf("idle release %x", f)
	}
	for _, c := range []struct {
		b int
		d bool
		f uintptr
	}{{1, true, 2}, {1, true, 0}, {2, false, 0}, {1, false, 4}, {1, false, 0}, {2, true, 8}, {2, false, 16}, {3, true, 32}, {3, false, 64}} {
		f, e := s.click(c.b, c.d)
		if e != nil || f != c.f {
			t.Fatalf("%+v -> %x %v", c, f, e)
		}
	}
	s.click(1, true)
	if f := s.release(); f != 4 {
		t.Fatalf("left release %x", f)
	}
	if f := s.release(); f != 0 {
		t.Fatalf("repeat release %x", f)
	}
	s.click(2, true)
	s.click(3, true)
	if f := s.release(); f != 16|64 {
		t.Fatalf("right/middle release %x", f)
	}
	if _, e := s.click(0, true); e == nil {
		t.Fatal("invalid button accepted")
	}
}

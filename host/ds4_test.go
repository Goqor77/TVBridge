package main

import (
	"testing"
	"unsafe"
)

func TestDS4Report(t *testing.T) {
	if unsafe.Sizeof(ds4Report{}) != 10 {
		t.Fatal("ABI size")
	}
	n := makeDS4(Event{})
	if n.LX != 128 || n.LY != 128 || n.RX != 128 || n.RY != 128 || n.Buttons != 8 {
		t.Fatal(n)
	}
	n = makeDS4(Event{Buttons: 0x1000 | 0x4000 | 1 | 8 | 0x10 | 0x400, LX: -32768, LY: 32767, RX: 32767, RY: -32768, LT: 255, RT: 1})
	if n.LX != 0 || n.LY != 0 || n.RX != 255 || n.RY != 255 || n.Buttons != 0x2c31 || n.Special != 1 || n.LT != 255 || n.RT != 1 {
		t.Fatal(n)
	}
	for _, v := range []struct {
		b uint16
		h uint16
	}{{0, 8}, {1, 0}, {9, 1}, {8, 2}, {10, 3}, {2, 4}, {6, 5}, {4, 6}, {5, 7}, {3, 8}, {12, 8}} {
		if makeDS4(Event{Buttons: v.b}).Buttons != v.h {
			t.Fatal(v)
		}
	}
	if k, ok := padKind(""); !ok || k != "x360" {
		t.Fatal(k)
	}
	if _, ok := padKind("ds5"); ok {
		t.Fatal("invalid accepted")
	}
}

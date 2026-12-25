package main

// DS4 basic report, Windows x64 ViGEm ABI: 9 data bytes and 1 padding byte.
// Button and hat codes follow the public ViGEm Common.h interface.
type ds4Report struct {
	LX, LY, RX, RY  uint8
	Buttons         uint16
	Special, LT, RT uint8
	_               uint8
}

func ds4Axis(v int16, invert bool) uint8 {
	n := int(v)
	if invert {
		n = -n
		if n > 32767 {
			n = 32767
		}
	}
	return uint8((n + 32768) >> 8)
}
func makeDS4(e Event) ds4Report {
	b := e.Buttons
	x, y := 0, 0
	if b&4 != 0 {
		x--
	}
	if b&8 != 0 {
		x++
	}
	if b&1 != 0 {
		y--
	}
	if b&2 != 0 {
		y++
	}
	hats := [3][3]uint16{{7, 0, 1}, {6, 8, 2}, {5, 4, 3}}
	out := ds4Report{LX: ds4Axis(e.LX, false), LY: ds4Axis(e.LY, true), RX: ds4Axis(e.RX, false), RY: ds4Axis(e.RY, true), Buttons: hats[y+1][x+1], LT: e.LT, RT: e.RT}
	for _, pair := range [][2]uint16{{0x1000, 0x20}, {0x2000, 0x40}, {0x4000, 0x10}, {0x8000, 0x80}, {0x100, 0x100}, {0x200, 0x200}, {0x20, 0x1000}, {0x10, 0x2000}, {0x40, 0x4000}, {0x80, 0x8000}} {
		if b&pair[0] != 0 {
			out.Buttons |= pair[1]
		}
	}
	if e.LT > 0 {
		out.Buttons |= 0x400
	}
	if e.RT > 0 {
		out.Buttons |= 0x800
	}
	if b&0x400 != 0 {
		out.Special = 1
	}
	return out
}
func padKind(s string) (string, bool) {
	switch s {
	case "", "x360":
		return "x360", true
	case "ds4":
		return "ds4", true
	}
	return "", false
}

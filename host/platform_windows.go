package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var keybd = user32.NewProc("keybd_event")
var mouse = user32.NewProc("mouse_event")
var pressed = map[int]bool{}
var padClient uintptr
var padTargets [4]uintptr
var padTypes [4]string
var padDLL *syscall.LazyDLL
var lastInput = time.Now()
var remoteMouse mouseState
var remotePadActive [4]bool
var lastPadInput [4]time.Time

func init() {
	go func() {
		for range time.Tick(250 * time.Millisecond) {
			controlMu.Lock()
			if (remoteMouse != 0 || len(pressed) != 0) && time.Since(lastInput) > 2*time.Second {
				releaseKeyboardMouse()
			}
			for player := range remotePadActive {
				if remotePadActive[player] && time.Since(lastPadInput[player]) > 2*time.Second {
					neutralPad(player)
				}
			}
			controlMu.Unlock()
		}
	}()
}
func hideWindow(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func neutralPad(player int) {
	rumble[player].Store(0)
	if padTargets[player] != 0 && updatePad(Event{Player: player, PadType: padTypes[player]}) == nil {
		remotePadActive[player] = false
	}
}
func releaseInput() {
	releaseKeyboardMouse()
	for player := range padTargets {
		neutralPad(player)
	}
}
func releaseKeyboardMouse() {
	for k := range pressed {
		keybd.Call(uintptr(k), 0, 2, 0)
		delete(pressed, k)
	}
	if flags := remoteMouse.release(); flags != 0 {
		mouse.Call(flags, 0, 0, 0, 0)
	}
}
func applyInput(e Event) error {
	lastInput = time.Now()
	switch e.Type {
	case "key":
		if e.Key < 1 || e.Key > 254 {
			return fmt.Errorf("invalid key")
		}
		flag := uintptr(0)
		if !e.Down {
			if !pressed[e.Key] {
				return nil
			}
			flag = 2
			delete(pressed, e.Key)
		} else {
			pressed[e.Key] = true
		}
		keybd.Call(uintptr(e.Key), 0, flag, 0)
	case "mouse":
		if e.X < -1000 || e.X > 1000 || e.Y < -1000 || e.Y > 1000 {
			return fmt.Errorf("invalid movement")
		}
		mouse.Call(1, uintptr(int32(e.X)), uintptr(int32(e.Y)), 0, 0)
	case "click":
		flag, err := remoteMouse.click(e.Key, e.Down)
		if err != nil {
			return err
		}
		if flag != 0 {
			mouse.Call(flag, 0, 0, 0, 0)
		}
	case "pad":
		if !validPlayer(e.Player) {
			return fmt.Errorf("invalid player")
		}
		if err := updatePad(e); err != nil {
			return err
		}
		lastPadInput[e.Player] = time.Now()
		remotePadActive[e.Player] = e.Buttons != 0 || e.LT != 0 || e.RT != 0 || e.LX != 0 || e.LY != 0 || e.RX != 0 || e.RY != 0
	case "neutral", "release":
		releaseInput()
	case "ping":
	default:
		return fmt.Errorf("unknown event")
	}
	return nil
}

type report struct {
	Buttons        uint16
	LT, RT         uint8
	LX, LY, RX, RY int16
}

func updatePad(e Event) error {
	player := e.Player
	if !validPlayer(player) {
		return fmt.Errorf("invalid player")
	}
	kind, ok := padKind(e.PadType)
	if !ok {
		return fmt.Errorf("invalid controller type")
	}
	if padTargets[player] != 0 && padTypes[player] != kind {
		return fmt.Errorf("controller type changed; restart TVBridge on PC")
	}
	if padClient == 0 {
		exe, _ := os.Executable()
		d := syscall.NewLazyDLL(filepath.Join(filepath.Dir(exe), "ViGEmClient.dll"))
		if err := d.Load(); err != nil {
			return fmt.Errorf("ViGEmClient.dll missing; install optional controller dependency")
		}
		for _, n := range []string{"vigem_alloc", "vigem_connect", "vigem_target_x360_alloc", "vigem_target_add", "vigem_target_x360_update", "vigem_free", "vigem_target_free", "vigem_disconnect"} {
			if err := d.NewProc(n).Find(); err != nil {
				return err
			}
		}
		c, _, _ := d.NewProc("vigem_alloc").Call()
		if c == 0 {
			return fmt.Errorf("ViGEm alloc failed")
		}
		r, _, _ := d.NewProc("vigem_connect").Call(c)
		if uint32(r) != 0x20000000 {
			d.NewProc("vigem_free").Call(c)
			return fmt.Errorf("ViGEmBus connection failed: %x", r)
		}
		padClient, padDLL = c, d
	}
	if padTargets[player] == 0 {
		if kind == "ds4" {
			for _, name := range []string{"vigem_target_ds4_alloc", "vigem_target_ds4_update"} {
				if err := padDLL.NewProc(name).Find(); err != nil {
					return fmt.Errorf("DS4 unavailable: %w", err)
				}
			}
		}
		t, _, _ := padDLL.NewProc("vigem_target_" + kind + "_alloc").Call()
		if t == 0 {
			return fmt.Errorf("ViGEm target failed")
		}
		r, _, _ := padDLL.NewProc("vigem_target_add").Call(padClient, t)
		if uint32(r) != 0x20000000 {
			padDLL.NewProc("vigem_target_free").Call(t)
			return fmt.Errorf("ViGEm target failed: %x", r)
		}
		padTargets[player] = t
		padTypes[player] = kind
		// Legacy DS4 output callback is optional; basic input remains usable without it.
		if proc := padDLL.NewProc("vigem_target_" + kind + "_register_notification"); proc.Find() == nil {
			cb := syscall.NewCallback(func(client, target, large, small, led, user uintptr) uintptr {
				rumble[player].Store(uint32(large&255)<<8 | uint32(small&255))
				return 0
			})
			v, _, _ := proc.Call(padClient, t, cb, 0)
			rumbleReady[player].Store(uint32(v) == 0x20000000)
		}
	}
	if kind == "ds4" {
		p := makeDS4(e)
		r, _, _ := padDLL.NewProc("vigem_target_ds4_update").Call(padClient, padTargets[player], uintptr(unsafe.Pointer(&p)))
		runtime.KeepAlive(&p)
		if uint32(r) != 0x20000000 {
			return fmt.Errorf("ViGEm DS4 update: %x", r)
		}
		return nil
	}
	p := report{e.Buttons, e.LT, e.RT, e.LX, e.LY, e.RX, e.RY}
	r, _, _ := padDLL.NewProc("vigem_target_x360_update").Call(padClient, padTargets[player], uintptr(unsafe.Pointer(&p)))
	runtime.KeepAlive(p)
	if uint32(r) != 0x20000000 {
		return fmt.Errorf("ViGEm update: %x", r)
	}
	return nil
}

// WASAPI shared loopback capture: default multimedia render endpoint.
type guid struct {
	D1     uint32
	D2, D3 uint16
	D4     [8]byte
}

var clsid = guid{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
var iidEnum = guid{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
var iidAudio = guid{0x1cb9ad4c, 0xdbfa, 0x4c32, [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
var iidCapture = guid{0xc8adbd64, 0xe71e, 0x48a0, [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}
var ole = syscall.NewLazyDLL("ole32.dll")

func ptr(p unsafe.Pointer) uintptr { return uintptr(p) }
func method(obj uintptr, idx int, args ...uintptr) uintptr {
	vt := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}
func fail(r uintptr) bool { return int32(r) < 0 }
func check(r uintptr, what string) error {
	if fail(r) {
		return fmt.Errorf("%s HRESULT %08x", what, uint32(r))
	}
	return nil
}
func captureAudio(ctx context.Context, header func(int, int) error, write func([]byte) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if fail(r) {
		return check(r, "CoInitializeEx")
	}
	defer ole.NewProc("CoUninitialize").Call()
	var en, dev, ac, cap, fmtptr uintptr
	r, _, _ = ole.NewProc("CoCreateInstance").Call(ptr(unsafe.Pointer(&clsid)), 0, 23, ptr(unsafe.Pointer(&iidEnum)), ptr(unsafe.Pointer(&en)))
	if e := check(r, "MMDeviceEnumerator"); e != nil {
		return e
	}
	defer method(en, 2)
	if e := check(method(en, 4, 0, 1, ptr(unsafe.Pointer(&dev))), "default audio endpoint"); e != nil {
		return e
	}
	defer method(dev, 2)
	if e := check(method(dev, 3, ptr(unsafe.Pointer(&iidAudio)), 23, 0, ptr(unsafe.Pointer(&ac))), "activate audio"); e != nil {
		return e
	}
	defer method(ac, 2)
	if e := check(method(ac, 8, ptr(unsafe.Pointer(&fmtptr))), "mix format"); e != nil {
		return e
	}
	defer ole.NewProc("CoTaskMemFree").Call(fmtptr)
	rd16 := func(off uintptr) uint16 { return *(*uint16)(unsafe.Pointer(fmtptr + off)) }
	rd32 := func(off uintptr) uint32 { return *(*uint32)(unsafe.Pointer(fmtptr + off)) }
	tag, ch, rate, align, bits := rd16(0), int(rd16(2)), int(rd32(4)), int(rd16(12)), int(rd16(14))
	if tag == 0xfffe {
		tag = uint16(rd32(24))
	}
	if ch < 1 || ch > 8 || rate < 8000 || rate > 192000 || !((tag == 3 && bits == 32) || (tag == 1 && (bits == 16 || bits == 24 || bits == 32))) {
		return fmt.Errorf("unsupported mix format %d/%d/%d", tag, ch, bits)
	}
	if e := check(method(ac, 3, 0, 0x20000, 1000000, 0, fmtptr, 0), "loopback initialize"); e != nil {
		return e
	}
	if e := check(method(ac, 14, ptr(unsafe.Pointer(&iidCapture)), ptr(unsafe.Pointer(&cap))), "capture service"); e != nil {
		return e
	}
	defer method(cap, 2)
	if e := check(method(ac, 10), "audio start"); e != nil {
		return e
	}
	defer method(ac, 11)
	outCh := ch
	if outCh > 2 {
		outCh = 2
	}
	if e := header(rate, outCh); e != nil {
		return e
	}
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			for {
				var n uint32
				if e := check(method(cap, 5, ptr(unsafe.Pointer(&n))), "audio packet"); e != nil {
					return e
				}
				if n == 0 {
					break
				}
				var data uintptr
				var frames, flags uint32
				if e := check(method(cap, 3, ptr(unsafe.Pointer(&data)), ptr(unsafe.Pointer(&frames)), ptr(unsafe.Pointer(&flags)), 0, 0), "audio buffer"); e != nil {
					return e
				}
				if frames > uint32(rate) {
					method(cap, 4, uintptr(frames))
					return fmt.Errorf("invalid audio buffer")
				}
				out := make([]byte, int(frames)*outCh*2)
				if flags&2 == 0 && data != 0 {
					for i := 0; i < int(frames); i++ {
						for c := 0; c < outCh; c++ {
							p := data + uintptr(i*align+c*(bits/8))
							var v int16
							switch {
							case tag == 3:
								f := float64(*(*float32)(unsafe.Pointer(p)))
								if math.IsNaN(f) {
									f = 0
								}
								v = int16(math.Max(-32768, math.Min(32767, f*32768)))
							case bits == 16:
								v = *(*int16)(unsafe.Pointer(p))
							case bits == 24:
								v = int16(uint16(*(*byte)(unsafe.Pointer(p + 1))) | uint16(*(*byte)(unsafe.Pointer(p + 2)))<<8)
							case bits == 32:
								v = int16(*(*int32)(unsafe.Pointer(p)) >> 16)
							}
							off := (i*outCh + c) * 2
							out[off] = byte(v)
							out[off+1] = byte(uint16(v) >> 8)
						}
					}
				}
				method(cap, 4, uintptr(frames))
				if e := write(out); e != nil {
					return e
				}
			}
		}
	}
}

// GetDeviceCaps reports physical desktop resolution even for a DPI-virtualized process.
func desktopSize() (int, int) {
	n, _, _ := user32.NewProc("GetSystemMetrics").Call(80) // SM_CMONITORS
	if n != 1 {
		return 0, 0
	}
	dc, _, _ := user32.NewProc("GetDC").Call(0)
	if dc == 0 {
		return 0, 0
	}
	defer user32.NewProc("ReleaseDC").Call(0, dc)
	caps := syscall.NewLazyDLL("gdi32.dll").NewProc("GetDeviceCaps")
	x, _, _ := caps.Call(dc, 118)
	y, _, _ := caps.Call(dc, 117)
	return int(x), int(y)
}

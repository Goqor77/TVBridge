package main

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

type displayRect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size          uint32
	Monitor, Work displayRect
	Flags         uint32
	Device        [32]uint16
}

var getMonitorInfo = user32.NewProc("GetMonitorInfoW")
var enumMonitors = user32.NewProc("EnumDisplayMonitors")
var dpiThread = user32.NewProc("SetThreadDpiAwarenessContext")

// DISPLAY_DEVICEW: see wingdi.h. DeviceID contains the monitor interface
// path when EDD_GET_DEVICE_INTERFACE_NAME is used.
type displayDevice struct {
	Size    uint32
	Name    [32]uint16
	String  [128]uint16
	Flags   uint32
	ID, Key [128]uint16
}

var enumDevices = user32.NewProc("EnumDisplayDevicesW")
var enumSettings = user32.NewProc("EnumDisplaySettingsW")

func displayDetails(d *Display) {
	name, e := syscall.UTF16PtrFromString(d.Name)
	if e != nil {
		return
	}
	if enumDevices.Find() == nil {
		// Gather all active monitor paths (clone mode can have more than one).
		var ids []string
		var labels []string
		for i := uintptr(0); i < 32; i++ {
			item := displayDevice{Size: uint32(unsafe.Sizeof(displayDevice{}))}
			ok, _, _ := enumDevices.Call(uintptr(unsafe.Pointer(name)), i, uintptr(unsafe.Pointer(&item)), 1)
			if ok == 0 {
				break
			}
			if item.Flags&1 == 0 {
				continue
			}
			if id := syscall.UTF16ToString(item.ID[:]); id != "" {
				ids = append(ids, id)
			}
			if label := syscall.UTF16ToString(item.String[:]); label != "" {
				labels = append(labels, label)
			}
		}
		sort.Strings(ids)
		d.identity = strings.Join(ids, "|")
		d.Label = strings.Join(labels, " / ")
		for i := uintptr(0); i < 64; i++ {
			item := displayDevice{Size: uint32(unsafe.Sizeof(displayDevice{}))}
			ok, _, _ := enumDevices.Call(0, i, uintptr(unsafe.Pointer(&item)), 0)
			if ok == 0 {
				break
			}
			if syscall.UTF16ToString(item.Name[:]) == d.Name {
				d.Adapter = syscall.UTF16ToString(item.String[:])
				break
			}
		}
	}
	// DEVMODEW (220 bytes): dmSize=68, dmFields=72, dmDisplayFrequency=184.
	// Use only the current setting, never call a display-changing API.
	if enumSettings.Find() == nil {
		var mode [220]byte
		binary.LittleEndian.PutUint16(mode[68:70], uint16(len(mode)))
		ok, _, _ := enumSettings.Call(uintptr(unsafe.Pointer(name)), uintptr(0xffffffff), uintptr(unsafe.Pointer(&mode[0])))
		if ok != 0 && binary.LittleEndian.Uint32(mode[72:76])&0x400000 != 0 {
			hz := binary.LittleEndian.Uint32(mode[184:188])
			if hz > 1 && hz <= 1000 {
				d.Refresh = int(hz)
			}
		}
	}
	runtime.KeepAlive(name)
}

type monitorEnumeration struct {
	displays []Display
	failed   bool
}

var monitorCallback = syscall.NewCallback(func(h, dc, rect, data uintptr) uintptr {
	out := (*monitorEnumeration)(unsafe.Pointer(data))
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ := getMonitorInfo.Call(h, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		out.failed = true
		return 0
	}
	r := mi.Monitor
	d := Display{Name: syscall.UTF16ToString(mi.Device[:]), X: int(r.Left), Y: int(r.Top), Width: int(r.Right - r.Left), Height: int(r.Bottom - r.Top), Primary: mi.Flags&1 != 0}
	if d.Width > 0 && d.Height > 0 {
		displayDetails(&d)
		d.ID = displayID(d)
		out.displays = append(out.displays, d)
	}
	return 1
})

func listDisplays() ([]Display, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if e := dpiThread.Find(); e != nil {
		return nil, fmt.Errorf("Physical monitor coordinates unavailable: %w", e)
	}
	// Per-monitor aware V2. Older Windows 10 builds may only support V1.
	old, _, _ := dpiThread.Call(^uintptr(3))
	if old == 0 {
		old, _, _ = dpiThread.Call(^uintptr(2))
	}
	if old == 0 {
		return nil, fmt.Errorf("Cannot enable physical monitor coordinates")
	}
	defer dpiThread.Call(old)
	out := monitorEnumeration{}
	ok, _, e := enumMonitors.Call(0, 0, monitorCallback, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(&out)
	if ok == 0 || out.failed {
		return nil, fmt.Errorf("Display enumeration failed: %v", e)
	}
	sort.Slice(out.displays, func(i, j int) bool {
		a, b := out.displays[i], out.displays[j]
		if a.Primary != b.Primary {
			return a.Primary
		}
		return a.Name < b.Name
	})
	return out.displays, nil
}

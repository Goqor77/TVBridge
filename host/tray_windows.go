package main

import (
	"log"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

const trayMessage = 0x8001
const serverStopped = 0x8002
const trayTimer = 901

var trayAdded bool
var trayIcon uintptr
var taskbarCreated uint32
var statusLabel uintptr
var lastActive bool
var awake bool
var powerWarning bool
var trayData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

func text16(dst []uint16, s string) {
	for i := range dst {
		dst[i] = 0
	}
	v, _ := syscall.UTF16FromString(s)
	if len(v) > len(dst) {
		v = v[:len(dst)-1]
	}
	copy(dst, v)
}
func notifyTray(op uintptr) bool {
	r, _, _ := shell32.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(&trayData)))
	return r != 0
}
func addTray(hwnd uintptr) bool {
	trayData.Size = uint32(unsafe.Sizeof(trayData))
	trayData.Hwnd = hwnd
	trayData.ID = 1
	trayData.Flags = 1 | 2 | 4
	trayData.Callback = trayMessage
	trayData.Icon = trayIcon
	text16(trayData.Tip[:], "TVBridge 0.9.5 — Ready")
	trayAdded = notifyTray(0)
	if !trayAdded {
		log.Println("Tray icon unavailable; window will remain accessible")
	}
	return trayAdded
}
func removeTray() {
	if trayAdded {
		notifyTray(2)
		trayAdded = false
	}
}
func showHost(h uintptr) {
	user32.NewProc("ShowWindow").Call(h, 9)
	user32.NewProc("SetForegroundWindow").Call(h)
}
func backgroundStart() bool {
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, "--background") {
			return true
		}
	}
	return false
}
func updateSystem(h uintptr) {
	active := sessionActive()
	if active != awake || powerWarning {
		flags := uintptr(0x80000000)
		if active {
			flags |= 1
		} // ES_CONTINUOUS | ES_SYSTEM_REQUIRED; don't keep physical display lit.
		r, _, e := kernel32.NewProc("SetThreadExecutionState").Call(flags)
		if r == 0 {
			if !powerWarning {
				log.Printf("SetThreadExecutionState: %v", e)
			}
			powerWarning = true
		} else {
			awake = active
			powerWarning = false
		}
	}
	state := "Ready / Готов"
	if active {
		state = "Streaming / Трансляция"
	}
	if statusLabel != 0 {
		extra := "; Remote power OFF"
		if powerEnabled.Load() {
			extra = "; Remote power ON"
		}
		user32.NewProc("SetWindowTextW").Call(statusLabel, uintptr(unsafe.Pointer(wide(state+extra))))
	}
	if active != lastActive && trayAdded {
		trayData.Flags = 4
		text16(trayData.Tip[:], "TVBridge — "+state)
		notifyTray(1)
		if active {
			trayData.Flags = 16
			text16(trayData.InfoTitle[:], "TVBridge")
			text16(trayData.Info[:], "Началась трансляция / Streaming started")
			trayData.InfoFlags = 1
			notifyTray(1)
		}
	}
	lastActive = active
}
func trayMenu(h uintptr) {
	m, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if m == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(m)
	appendItem := func(id, flags uintptr, s string) {
		user32.NewProc("AppendMenuW").Call(m, flags, id, uintptr(unsafe.Pointer(wide(s))))
	}
	appendItem(201, 0, "Открыть окно / Open window")
	appendItem(101, 0, "Панель / Dashboard")
	appendItem(103, 0, "Журнал / Log")
	appendItem(0, 0x800, "")
	f := uintptr(0)
	if powerEnabled.Load() {
		f = 8
	}
	appendItem(204, f, "Разрешить удалённое питание / Allow remote power")
	appendItem(102, 0, "Выход / Exit")
	var p point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	user32.NewProc("SetForegroundWindow").Call(h)
	cmd, _, _ := user32.NewProc("TrackPopupMenu").Call(m, 0x100|2, uintptr(p.X), uintptr(p.Y), 0, h, 0)
	user32.NewProc("PostMessageW").Call(h, 0, 0, 0)
	if cmd != 0 {
		user32.NewProc("PostMessageW").Call(h, 0x111, cmd, 0)
	}
}
func togglePower() {
	if powerEnabled.Load() {
		powerEnabled.Store(false)
		return
	}
	if message("Разрешить сопряжённым клиентам выключать и перезагружать этот ПК до перезапуска TVBridge?\n\nAllow paired clients to shut down or restart this PC until TVBridge restarts?", 4|0x30|0x100) == 6 {
		powerEnabled.Store(true)
	}
}

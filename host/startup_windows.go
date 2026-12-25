package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var shell32 = syscall.NewLazyDLL("shell32.dll")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func message(s string, flags uintptr) uintptr {
	r, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("TVBridge 0.9.5"))), flags|0x10000|0x40000)
	return r
}
func showStartupError(s string) {
	message("Не удалось запустить TVBridge / Cannot start TVBridge.\n\n"+s+"\n\nЖурнал / Log: "+logPath, 16)
}
func openDashboard() error {
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(dashboardURL))), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW error %d; open %s manually", r, dashboardURL)
	}
	return nil
}
func alreadyRunning() error {
	if backgroundStart() {
		return nil
	}
	if e := openDashboard(); e != nil {
		return e
	}
	message("TVBridge уже запущен / Already running.\n\n"+dashboardURL, 64)
	return nil
}

type wndclass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	SmallIcon                          uintptr
}
type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}

var defWindow = user32.NewProc("DefWindowProcW")

func hostWndProc(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	if taskbarCreated != 0 && m == taskbarCreated {
		if !addTray(hwnd) {
			showHost(hwnd)
		}
		return 0
	}
	switch m {
	case trayMessage:
		switch uint32(l) & 0xffff {
		case 0x203:
			showHost(hwnd)
		case 0x205, 0x7b:
			trayMenu(hwnd)
		}
		return 0
	case 0x113:
		if w == trayTimer {
			updateSystem(hwnd)
			return 0
		}
	case serverStopped:
		user32.NewProc("DestroyWindow").Call(hwnd)
		return 0
	case 0x111:
		switch w & 0xffff {
		case 201:
			showHost(hwnd)
			return 0
		case 205:
			windowsUpdate(hwnd, false)
			return 0
		case 204:
			togglePower()
			updateSystem(hwnd)
			return 0
		case 101:
			if e := openDashboard(); e != nil {
				log.Print(e)
				message(e.Error(), 48)
			}
			return 0
		case 102:
			user32.NewProc("DestroyWindow").Call(hwnd)
			return 0
		case 103:
			r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(logPath))), 0, 0, 1)
			if r <= 32 {
				message(logPath, 64)
			}
			return 0
		}
	case 0x10:
		if trayAdded {
			user32.NewProc("ShowWindow").Call(hwnd, 0)
			return 0
		}
		user32.NewProc("DestroyWindow").Call(hwnd)
		return 0
	case 2:
		removeTray()
		user32.NewProc("KillTimer").Call(hwnd, trayTimer)
		kernel32.NewProc("SetThreadExecutionState").Call(0x80000000)
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := defWindow.Call(hwnd, uintptr(m), w, l)
	return r
}
func nativeWindow() (uintptr, error) {
	inst, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	trayIcon, _, _ = user32.NewProc("LoadIconW").Call(0, 32512)
	taskbar, _, _ := user32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	taskbarCreated = uint32(taskbar)
	name := wide("TVBridgeHost095")
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: syscall.NewCallback(hostWndProc), Instance: inst, Cursor: cursor, Icon: trayIcon, SmallIcon: trayIcon, Background: 6, Class: name}
	a, _, e := user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if a == 0 {
		return 0, fmt.Errorf("RegisterClassEx: %v", e)
	}
	create := user32.NewProc("CreateWindowExW")
	h, _, e := create.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide("TVBridge 0.9.5 | Remote Connect"))), 0x00ca0000, 0x80000000, 0x80000000, 610, 370, 0, 0, inst, 0)
	if h == 0 {
		return 0, fmt.Errorf("CreateWindowEx: %v", e)
	}
	font, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("GetStockObject").Call(17)
	add := func(class, text string, x, y, w, ht, id, style uintptr) uintptr {
		c, _, e := create.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(text))), 0x50000000|style, x, y, w, ht, h, id, inst, 0)
		if c == 0 {
			log.Printf("Cannot create %s: %v", class, e)
			return 0
		}
		user32.NewProc("SendMessageW").Call(c, 0x30, font, 1)
		return c
	}
	add("STATIC", "TVBridge — сервер запущен / Host is running", 22, 18, 550, 28, 0, 0)
	add("STATIC", "Панель управления / Dashboard: "+dashboardURL, 22, 52, 550, 25, 0, 0)
	var addresses []string
	for _, ip := range localIPs() {
		addresses = append(addresses, fmt.Sprintf("%s:%d", ip, port))
	}
	ips := strings.Join(addresses, ", ")
	if ips == "" {
		ips = "—"
	}
	add("STATIC", "LAN IP: "+ips, 22, 86, 550, 30, 0, 0)
	status := "FFmpeg: OK"
	if ffmpeg == "" {
		status = "FFmpeg не найден / Missing — video unavailable"
	}
	add("STATIC", status, 22, 120, 550, 25, 0, 0)
	statusLabel = add("STATIC", "Ready / Готов; Remote power OFF", 22, 155, 550, 30, 0, 0)
	add("STATIC", "Закрыть окно = в трей; Exit = выход. / Close to tray.", 22, 180, 550, 25, 0, 0)
	add("BUTTON", "Открыть панель / Dashboard", 22, 220, 240, 38, 101, 0x10000)
	add("BUTTON", "Журнал / Log", 272, 220, 142, 38, 103, 0x10000)
	add("BUTTON", "Выход / Exit", 424, 220, 145, 38, 102, 0x10000)
	add("BUTTON", "Удалённое питание / Remote power", 22, 265, 392, 32, 204, 0x10000)
	add("BUTTON", "Обновления / Updates", 424, 265, 145, 32, 205, 0x10000)
	addTray(h)
	user32.NewProc("SetTimer").Call(h, trayTimer, 1000, 0)
	updateSystem(h)
	if !backgroundStart() || !trayAdded {
		user32.NewProc("ShowWindow").Call(h, 5)
	}
	user32.NewProc("UpdateWindow").Call(h)
	return h, nil
}
func serveWithUI(s *http.Server, l net.Listener) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h, e := nativeWindow()
	if e != nil {
		return e
	}
	done := make(chan error, 1)
	go func() { err := s.Serve(l); done <- err; user32.NewProc("PostMessageW").Call(h, serverStopped, 0, 0) }()
	if !backgroundStart() {
		windowsUpdate(h, true)
		if e := openDashboard(); e != nil {
			log.Print(e)
			message("Не удалось открыть браузер / Browser could not open.\n"+dashboardURL, 48)
		}
	}
	var m msg
	for {
		r, _, e := user32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) == -1 {
			_ = s.Close()
			return fmt.Errorf("GetMessage: %v", e)
		}
		if r == 0 {
			break
		}
		user32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		user32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = s.Shutdown(ctx)
	_ = s.Close()
	err := <-done
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

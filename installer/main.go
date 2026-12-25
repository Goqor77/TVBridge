package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed payload/* setup.ps1 Launch-Setup.ps1
var content embed.FS
var user32 = syscall.NewLazyDLL("user32.dll")

func dialog(s string, flags uintptr) uintptr {
	p := user32.NewProc("MessageBoxW")
	a, _ := syscall.UTF16PtrFromString(s)
	b, _ := syscall.UTF16PtrFromString("TVBridge 0.9.5 Setup")
	r, _, _ := p.Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), flags|0x00010000|0x00040000)
	return r
}
func run(logf *os.File) error {
	fmt.Fprintln(logf, "Starting setup", time.Now().Format(time.RFC3339))
	dir, e := os.MkdirTemp("", "TVBridgeSetup-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	fmt.Fprintln(logf, "Extracting installer payload to", dir)
	if e = os.Mkdir(filepath.Join(dir, "payload"), 0700); e != nil {
		return e
	}
	entries, e := content.ReadDir("payload")
	if e != nil {
		return e
	}
	for _, v := range entries {
		if v.IsDir() {
			return fmt.Errorf("unexpected directory")
		}
		name := "payload/" + v.Name()
		b, e := content.ReadFile(name)
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), b, 0600); e != nil {
			return e
		}
	}
	for _, name := range []string{"setup.ps1", "Launch-Setup.ps1"} {
		b, e := content.ReadFile(name)
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			return e
		}
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	ps := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, e = os.Stat(ps); e != nil {
		return fmt.Errorf("Windows PowerShell not found: %w", e)
	}
	// Native CreateProcess without STARTF_USESTDHANDLES gives PowerShell its own console.
	args := []string{ps, "-NoLogo", "-NoProfile", "-STA", "-ExecutionPolicy", "Bypass", "-File", filepath.Join(dir, "Launch-Setup.ps1")}
	for i := range args {
		args[i] = syscall.EscapeArg(args[i])
	}
	app, e := syscall.UTF16PtrFromString(ps)
	if e != nil {
		return e
	}
	cmd, e := syscall.UTF16FromString(strings.Join(args, " "))
	if e != nil {
		return e
	}
	cwd, e := syscall.UTF16PtrFromString(dir)
	if e != nil {
		return e
	}
	si := syscall.StartupInfo{Cb: uint32(unsafe.Sizeof(syscall.StartupInfo{}))}
	var pi syscall.ProcessInformation
	fmt.Fprintln(logf, "Starting Windows PowerShell in a visible console")
	if e = syscall.CreateProcess(app, &cmd[0], nil, nil, false, 0x10, nil, cwd, &si, &pi); e != nil {
		return fmt.Errorf("Cannot start PowerShell: %w", e)
	}
	defer syscall.CloseHandle(pi.Process)
	syscall.CloseHandle(pi.Thread)
	fmt.Fprintln(logf, "PowerShell PID", pi.ProcessId)
	if _, e = syscall.WaitForSingleObject(pi.Process, 0xffffffff); e != nil {
		return e
	}
	var code uint32
	if e = syscall.GetExitCodeProcess(pi.Process, &code); e != nil {
		return e
	}
	fmt.Fprintln(logf, "PowerShell exit code:", code)
	if code != 0 {
		return fmt.Errorf("PowerShell exit code: %d", code)
	}
	return nil
}
func main() {
	// Native Windows dialog is independent of PowerShell/WinForms.
	if dialog("TVBridge 0.9.5\n\nОткрыть мастер установки? / Open installation wizard?\n\nВо время запуска будет видно окно диагностики.\nA diagnostic console will be visible during setup.", 0x00000001|0x00000040) != 1 {
		return
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "TVBridge", "Logs")
	if e := os.MkdirAll(dir, 0700); e != nil {
		dialog(e.Error(), 16)
		return
	}
	name := filepath.Join(dir, "Setup-launcher.log")
	f, e := os.Create(name)
	if e != nil {
		dialog(e.Error(), 16)
		return
	}
	defer f.Close()
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(f, "Panic:", r)
			dialog(fmt.Sprintf("Setup error: %v\n\nLog: %s", r, name), 16)
		}
	}()
	if e = run(f); e != nil {
		fmt.Fprintln(f, e)
		dialog(fmt.Sprintf("Ошибка запуска / Setup error:\n%v\n\nLogs: %s", e, dir), 16)
	}
}

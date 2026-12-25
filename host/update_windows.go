package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
)

var updateBusy atomic.Bool

func windowsUpdate(hwnd uintptr, automatic bool) {
	if !updateBusy.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer updateBusy.Store(false)
		fail := func(e error) {
			log.Printf("Update: %v", e)
			if !automatic {
				message(e.Error(), 48)
			}
		}
		c, e := readUpdateConfig()
		if e != nil {
			if !automatic {
				fail(e)
			}
			return
		}
		if automatic && !c.AutoCheck {
			return
		}
		if sessionActive() {
			if !automatic {
				message("Сначала отключите трансляцию / Disconnect stream first.", 48)
			}
			return
		}
		m, e := checkUpdate(c)
		if e != nil {
			fail(e)
			return
		}
		if !newerUpdate(m.Version, version) {
			if !automatic {
				message("Установлена актуальная версия / No newer release: "+version, 64)
			}
			return
		}
		notes := []rune(m.Notes)
		if len(notes) > 1500 {
			notes = notes[:1500]
		}
		if message(fmt.Sprintf("TVBridge %s → %s\n\n%s\n\nСкачать проверенное обновление? / Download verified update?", version, m.Version, string(notes)), 4|32) != 6 {
			return
		}
		path, e := downloadUpdate(m.Windows)
		if e != nil {
			fail(e)
			return
		}
		if sessionActive() {
			os.RemoveAll(filepath.Dir(path))
			fail(fmt.Errorf("Disconnect stream before installing"))
			return
		}
		if message("Подпись релиза и SHA-256 проверены. Закрыть TVBridge и запустить Setup? / Verified. Close TVBridge and run Setup?", 4|32) != 6 {
			os.RemoveAll(filepath.Dir(path))
			return
		}
		if sessionActive() {
			os.RemoveAll(filepath.Dir(path))
			fail(fmt.Errorf("Disconnect stream before installing"))
			return
		}
		if e = exec.Command(path).Start(); e != nil {
			os.RemoveAll(filepath.Dir(path))
			fail(e)
			return
		}
		user32.NewProc("PostMessageW").Call(hwnd, serverStopped, 0, 0)
	}()
}

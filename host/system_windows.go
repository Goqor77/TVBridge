package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func platformPower(action string) error {
	flag := "/s"
	if action == "restart" {
		flag = "/r"
	} else if action != "shutdown" {
		return fmt.Errorf("invalid action")
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		return fmt.Errorf("SystemRoot missing")
	}
	// /t 0 avoids implicit /f (force-close apps). Windows can block on unsaved work.
	c := exec.Command(filepath.Join(root, "System32", "shutdown.exe"), flag, "/t", "0")
	hideWindow(c)
	out, e := c.CombinedOutput()
	if e != nil {
		return fmt.Errorf("shutdown.exe: %w: %s", e, strings.TrimSpace(string(out)))
	}
	return nil
}

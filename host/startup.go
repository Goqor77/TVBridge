package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"
)

const defaultPort = 47990

var port = defaultPort
var dashboardURL = "http://127.0.0.1:47990/dashboard"
var candidatePorts = []int{47990, 48080, 48081, 48082, 48083, 48084, 48085, 48086, 48087, 48088, 48089}

func bindHost(ports []int) (net.Listener, int, error) {
	var last error
	for _, p := range ports {
		l, e := net.Listen("tcp4", fmt.Sprintf(":%d", p))
		if e == nil {
			return l, p, nil
		}
		last = e
		log.Printf("TCP %d unavailable: %v", p, e)
	}
	return nil, 0, fmt.Errorf("No free TVBridge TCP port: %w", last)
}
func setPort(p int) { port = p; dashboardURL = fmt.Sprintf("http://127.0.0.1:%d/dashboard", p) }

var logPath string

func existingHost(p int) bool {
	c := &http.Client{Timeout: time.Second, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := c.Get(fmt.Sprintf("http://127.0.0.1:%d/host-status", p))
	if e != nil {
		return false
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return false
	}
	var v struct {
		Version string
		Key     string
		Name    string
	}
	e = json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&v)
	return e == nil && (strings.HasPrefix(v.Version, "0.") || strings.HasPrefix(v.Version, "1.")) && len(v.Key) == 32 && v.Name != ""
}
func initLogging() (*os.File, error) {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		var e error
		root, e = os.UserConfigDir()
		if e != nil {
			return nil, e
		}
	}
	dir := filepath.Join(root, "TVBridge", "Logs")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	logPath = filepath.Join(dir, "Host.log")
	f, e := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		return nil, e
	}
	log.SetOutput(f)
	os.Stderr = f
	_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	log.Printf("--- Starting TVBridge %s (PID %d) ---", version, os.Getpid())
	return f, nil
}
func main() {
	f, e := initLogging()
	if e != nil {
		showStartupError(fmt.Sprintf("Cannot create diagnostic log: %v", e))
		os.Exit(1)
	}
	defer f.Close()
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Startup panic: %v\n%s", r, debug.Stack())
			showStartupError(fmt.Sprintf("%v", r))
			os.Exit(1)
		}
	}()
	if e = runHost(); e != nil {
		log.Printf("Host stopped with error: %v", e)
		showStartupError(e.Error())
		os.Exit(1)
	}
	log.Println("Host stopped normally")
}

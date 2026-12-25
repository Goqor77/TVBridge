package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
)

func serveWithUI(s *http.Server, l net.Listener) error { return s.Serve(l) }
func showStartupError(s string)                        { fmt.Fprintln(os.Stdout, s) }
func alreadyRunning() error                            { fmt.Println("TVBridge already running", dashboardURL); return nil }

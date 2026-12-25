package main

import (
	"context"
	"fmt"
	"os/exec"
)

func hideWindow(c *exec.Cmd)   {}
func applyInput(e Event) error { return fmt.Errorf("Windows only") }
func captureAudio(ctx context.Context, h func(int, int) error, w func([]byte) error) error {
	return fmt.Errorf("Windows only")
}

func desktopSize() (int, int) { return 0, 0 }

func releaseInput() {}

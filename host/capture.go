package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ddagrab returns D3D11 textures; download explicitly before the existing scaling pipeline.
func dxgiArgs(args []string, fps int) []string {
	a := append([]string{}, args[:3]...)
	a = append(a, "-f", "lavfi", "-i", fmt.Sprintf("ddagrab=output_idx=0:framerate=%d:draw_mouse=1,hwdownload,format=bgra", fps))
	return append(a, args[11:]...) // begins with -an, then the common scaling/encoder options
}

// Native D3D11 frames go straight to NVENC when no scaling is necessary.
func gpuArgs(args []string, fps int) []string {
	a := append([]string{}, args[:3]...)
	a = append(a, "-f", "lavfi", "-i", fmt.Sprintf("ddagrab=output_idx=0:framerate=%d:draw_mouse=1", fps), "-an")
	// Remove software scale/pad and explicit yuv420p conversion.
	return append(a, args[16:]...)
}

// Use the D3D11 video processor only for matching aspect ratios; otherwise preserve the software letterbox path.
func gpuScaleArgs(args []string, fps, w, h int) []string {
	a := gpuArgs(args, fps)
	return append(append(append([]string{}, a[:8]...), "-vf", fmt.Sprintf("scale_d3d11=%d:%d:format=nv12", w, h)), a[8:]...)
}
func captureModes(w, h, sw, sh int, enc string, preview, forceGDI bool) []string {
	if forceGDI || preview {
		return []string{"GDI"}
	}
	if strings.HasSuffix(enc, "_nvenc") && sw > 0 && sh > 0 {
		if sw == w && sh == h {
			return []string{"DXGI-GPU", "DXGI", "GDI"}
		}
		if sw*h == sh*w {
			return []string{"DXGI-GPU-SCALE", "DXGI", "GDI"}
		}
	}
	return []string{"DXGI", "GDI"}
}
func captureFrames(ctx context.Context, w, h, fps, rate int, enc string, preview, forceGDI bool, parser func(io.Reader, func([]byte) error) error, emit func([]byte) error) error {
	return captureDisplayFrames(ctx, w, h, fps, rate, enc, preview, forceGDI, nil, parser, emit)
}
func captureDisplayFrames(ctx context.Context, w, h, fps, rate int, enc string, preview, forceGDI bool, display *Display, parser func(io.Reader, func([]byte) error) error, emit func([]byte) error) error {
	ctx, cancelGuard := monitorGuard(ctx, display)
	defer cancelGuard()
	base := ffargs(w, h, fps, rate, enc, preview)
	sw, sh := desktopSize()
	modes := captureModes(w, h, sw, sh, enc, preview, forceGDI)
	if display != nil {
		base = regionArgs(base, *display)
		modes = []string{"GDI-Display"}
		log.Printf("Selected display: %s (%dx%d at %d,%d)", display.Name, display.Width, display.Height, display.X, display.Y)
	}
	var last error
	for _, mode := range modes {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		args := base
		if mode == "DXGI-GPU" {
			args = gpuArgs(base, fps)
		}
		if mode == "DXGI-GPU-SCALE" {
			args = gpuScaleArgs(base, fps, w, h)
		}
		if mode == "DXGI" {
			args = dxgiArgs(base, fps)
		}
		cctx, cancel := context.WithCancel(ctx)
		cmd := exec.CommandContext(cctx, ffmpeg, args...)
		cmd.Stderr = os.Stderr
		hideWindow(cmd)
		p, e := cmd.StdoutPipe()
		if e != nil {
			cancel()
			last = e
			continue
		}
		if e = cmd.Start(); e != nil {
			cancel()
			last = e
			continue
		}
		count := 0
		watchdog := time.AfterFunc(6*time.Second, cancel)
		e = parser(p, func(frame []byte) error {
			if count == 0 {
				watchdog.Stop()
				log.Println("Capture:", mode, enc, strconv.Itoa(fps)+" FPS")
			}
			count++
			return emit(frame)
		})
		watchdog.Stop()
		cancel()
		_ = cmd.Wait()
		if count > 0 {
			return e
		}
		last = fmt.Errorf("%s capture produced no frames: %v", mode, e)
		log.Println(last)
	}
	return last
}

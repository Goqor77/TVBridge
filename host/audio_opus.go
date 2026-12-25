package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os/exec"
	"strconv"
)

// Only used for the single local FFmpeg stream. The Ogg lacing table can split
// an Opus packet across pages; never forward container bytes to MediaCodec.
func oggPackets(r io.Reader, emit func([]byte) error) error {
	var partial []byte
	var serial uint32
	first := true
	for {
		var h [27]byte
		if _, err := io.ReadFull(r, h[:]); err != nil {
			return err
		}
		if string(h[:4]) != "OggS" || h[4] != 0 {
			return fmt.Errorf("invalid Ogg page")
		}
		id := binary.LittleEndian.Uint32(h[14:18])
		if first {
			serial = id
			first = false
		} else if id != serial {
			return fmt.Errorf("unexpected Ogg stream")
		}
		if (h[5]&1 != 0) != (len(partial) > 0) {
			return fmt.Errorf("invalid Ogg continuation")
		}
		laces := make([]byte, int(h[26]))
		if _, err := io.ReadFull(r, laces); err != nil {
			return err
		}
		for _, n := range laces {
			if len(partial)+int(n) > 65536 {
				return fmt.Errorf("oversize Ogg packet")
			}
			old := len(partial)
			partial = append(partial, make([]byte, int(n))...)
			if _, err := io.ReadFull(r, partial[old:]); err != nil {
				return err
			}
			if n < 255 {
				if err := emit(partial); err != nil {
					return err
				}
				partial = nil
			}
		}
	}
}
func opusArgs(rate, ch int) []string {
	return []string{"-hide_banner", "-loglevel", "error", "-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", strconv.Itoa(ch), "-probesize", "32", "-analyzeduration", "0", "-i", "pipe:0", "-vn", "-ar", "48000", "-ac", "2", "-c:a", "libopus", "-application", "lowdelay", "-frame_duration", "10", "-b:a", "128k", "-vbr", "constrained", "-page_duration", "10000", "-flush_packets", "1", "-f", "ogg", "pipe:1"}
}

type audioCapture func(context.Context, func(int, int) error, func([]byte) error) error

func streamOpus(ctx context.Context, encoder string, capture audioCapture, emit func([]byte) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	pr, pw := io.Pipe()
	defer pr.Close()
	defer pw.Close()
	format := make(chan [2]int, 1)
	done := make(chan error, 1)
	go func() {
		err := capture(ctx, func(rate, ch int) error { format <- [2]int{rate, ch}; return nil }, func(p []byte) error { _, e := pw.Write(p); return e })
		pw.CloseWithError(err)
		done <- err
	}()
	var f [2]int
	select {
	case f = <-format:
	case err := <-done:
		if err == nil {
			err = io.EOF
		}
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
	cmd := exec.CommandContext(ctx, encoder, opusArgs(f[0], f[1])...)
	hideWindow(cmd)
	cmd.Stdin = pr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	defer func() { cancel(); pr.Close(); out.Close(); cmd.Wait() }()
	count := 0
	return oggPackets(out, func(p []byte) error {
		count++
		switch count {
		case 1:
			if len(p) != 19 || string(p[:8]) != "OpusHead" || p[9] != 2 || p[18] != 0 {
				return fmt.Errorf("invalid stereo OpusHead")
			}
		case 2:
			if len(p) < 8 || string(p[:8]) != "OpusTags" {
				return fmt.Errorf("missing OpusTags")
			}
			return nil
		default:
			if len(p) < 1 || len(p) > 1275 {
				return fmt.Errorf("invalid Opus frame")
			}
		}
		return emit(p)
	})
}

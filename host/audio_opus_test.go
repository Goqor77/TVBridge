package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"testing"
	"time"
)

func TestOggContinuation(t *testing.T) {
	page := func(flags byte, laces []byte, data []byte) []byte {
		h := make([]byte, 27)
		copy(h, "OggS")
		h[5] = flags
		binary.LittleEndian.PutUint32(h[14:], 42)
		h[26] = byte(len(laces))
		return append(append(h, laces...), data...)
	}
	a := bytes.Repeat([]byte{7}, 255)
	b := []byte{8, 9, 10}
	stream := append(page(2, []byte{255}, a), page(1, []byte{3, 1}, append(b, 11))...)
	var packets [][]byte
	err := oggPackets(bytes.NewReader(stream), func(p []byte) error { packets = append(packets, append([]byte(nil), p...)); return nil })
	if err != io.EOF || len(packets) != 2 || !bytes.Equal(packets[0], append(a, b...)) || !bytes.Equal(packets[1], []byte{11}) {
		t.Fatalf("continuation: %v %v", len(packets), err)
	}
	if e := oggPackets(bytes.NewReader(page(1, []byte{1}, []byte{0})), func([]byte) error { return nil }); e == nil || e == io.EOF {
		t.Fatal("accepted unexpected continuation")
	}
}
func TestOpusLiveFFmpeg(t *testing.T) {
	path, e := exec.LookPath("ffmpeg")
	if e != nil {
		t.Skip("ffmpeg unavailable")
	}
	if b, e := exec.Command(path, "-hide_banner", "-encoders").CombinedOutput(); e != nil || !bytes.Contains(b, []byte("libopus")) {
		t.Skip("libopus unavailable")
	}
	for _, rate := range []int{44100, 48000} {
		t.Run(fmt.Sprint(rate), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			start := time.Now()
			stop := errors.New("received audio")
			count := 0
			fake := func(ctx context.Context, h func(int, int) error, w func([]byte) error) error {
				if e := h(rate, 2); e != nil {
					return e
				}
				p := make([]byte, rate/100*4)
				ticker := time.NewTicker(10 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-ticker.C:
						if e := w(p); e != nil {
							return e
						}
					}
				}
			}
			e := streamOpus(ctx, path, fake, func(p []byte) error {
				count++
				if count == 1 && (len(p) != 19 || string(p[:8]) != "OpusHead") {
					return fmt.Errorf("bad header")
				}
				if count == 12 {
					return stop
				}
				return nil
			})
			if !errors.Is(e, stop) {
				t.Fatalf("stream failed: %v (packets %d)", e, count)
			}
			t.Logf("live header + 11 packets received in %v (synthetic capture)", time.Since(start))
		})
	}
}

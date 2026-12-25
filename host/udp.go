package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

const udpChunk = 1168 // 16-byte header + 16-byte GCM tag = 1200 bytes
const udpHeader = 16
const fecGroup = 8
const fecFlag = 0x8000

func udpCipher(key string, salt []byte) (cipher.AEAD, error) {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("TVBridge UDP v1|"))
	m.Write(salt)
	b, e := aes.NewCipher(m.Sum(nil))
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(b)
}
func udpPacket(a cipher.AEAD, seq uint32, part, count uint16, frameLen int, payload []byte) []byte {
	h := make([]byte, udpHeader)
	copy(h, "TVB1")
	binary.BigEndian.PutUint32(h[4:], seq)
	binary.BigEndian.PutUint16(h[8:], part)
	binary.BigEndian.PutUint16(h[10:], count)
	binary.BigEndian.PutUint32(h[12:], uint32(frameLen))
	var nonce [12]byte
	copy(nonce[4:], h[4:10])
	return a.Seal(h, nonce[:], payload, h)
}

// One XOR parity datagram per group of up to eight data datagrams.
// The high bit separates parity nonces from data nonces.
func fecParity(f []byte, start, count int) []byte {
	parity := make([]byte, udpChunk)
	for j := start; j < min(start+fecGroup, count); j++ {
		for i, b := range f[j*udpChunk : min(len(f), (j+1)*udpChunk)] {
			parity[i] ^= b
		}
	}
	return parity
}

// Return parameter sets and IDR marker from normalized Annex B access unit.
func nalInfo(f []byte) (sps, pps []byte, idr bool) {
	start := -1
	for i := 0; i <= len(f); i++ {
		if i == len(f) || (i+4 < len(f) && f[i] == 0 && f[i+1] == 0 && f[i+2] == 0 && f[i+3] == 1) {
			if start >= 0 && start+4 < i {
				switch f[start+4] & 31 {
				case 7:
					sps = f[start:i]
				case 8:
					pps = f[start:i]
				case 5:
					idr = true
				}
			}
			start = i
			if i < len(f) {
				i += 3
			}
		}
	}
	return
}
func videoUDP(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	if r.Method != "GET" || connectionKind(r) != "lan" || r.URL.Query().Get("codec") != "h264" {
		http.Error(w, "UDP is local H.264 only", 400)
		return
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	p, e := strconv.Atoi(r.URL.Query().Get("udpport"))
	if e != nil || p < 1024 || p > 65535 || ip == nil || !ip.IsPrivate() && !ip.IsLoopback() {
		http.Error(w, "Invalid UDP endpoint", 400)
		return
	}
	if ffmpeg == "" {
		http.Error(w, "FFmpeg missing", 503)
		return
	}
	select {
	case streams <- struct{}{}:
		defer func() { <-streams }()
	default:
		http.Error(w, "Another video session is active", 409)
		return
	}
	display, err := requestedDisplay(r)
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	c, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: ip, Port: p})
	if e != nil {
		http.Error(w, e.Error(), 503)
		return
	}
	defer c.Close()
	salt := make([]byte, 32)
	if _, e = rand.Read(salt); e != nil {
		http.Error(w, "Random unavailable", 503)
		return
	}
	a, e := udpCipher(token, salt)
	if e != nil {
		http.Error(w, "Cipher error", 503)
		return
	}
	fec := r.URL.Query().Get("fec") == "1"
	if fec {
		w.Header().Set("X-TVBridge-FEC", "xor8")
	}
	w.Header().Set("X-TVBridge-UDP-Salt", hex.EncodeToString(salt))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/octet-stream")
	fl := w.(http.Flusher)
	w.WriteHeader(200)
	fl.Flush()
	ww, hh, fps, rate, enc := params(r)
	var seq uint32
	var sps, pps []byte
	last := time.Time{}
	e = captureDisplayFrames(r.Context(), ww, hh, fps, rate, enc, false, r.URL.Query().Get("capture") == "gdi", display, h264Frames, func(f []byte) error {
		if r.Context().Err() != nil {
			return r.Context().Err()
		}
		if seq == ^uint32(0) {
			return fmt.Errorf("UDP sequence exhausted")
		}
		seq++
		s, p, idr := nalInfo(f)
		if s != nil {
			sps = append([]byte(nil), s...)
		}
		if p != nil {
			pps = append([]byte(nil), p...)
		}
		if idr && (s == nil || p == nil) && sps != nil && pps != nil {
			f = append(append(append([]byte{}, sps...), pps...), f...)
		}
		if len(f) > 8<<20 {
			return fmt.Errorf("UDP frame too large")
		}
		n := (len(f) + udpChunk - 1) / udpChunk
		_ = c.SetWriteDeadline(time.Now().Add(80 * time.Millisecond))
		for j := 0; j < n; j++ {
			end := min(len(f), (j+1)*udpChunk)
			if _, e := c.Write(udpPacket(a, seq, uint16(j), uint16(n), len(f), f[j*udpChunk:end])); e != nil {
				return e
			}
			if fec && ((j+1)%fecGroup == 0 || j == n-1) {
				start := j / fecGroup * fecGroup
				if j > start {
					if _, e := c.Write(udpPacket(a, seq, uint16(fecFlag|start/fecGroup), uint16(n), len(f), fecParity(f, start, n))); e != nil {
						return e
					}
				}
			}
		}
		if time.Since(last) > 250*time.Millisecond {
			if _, e := w.Write([]byte{1}); e != nil {
				return e
			}
			fl.Flush()
			last = time.Now()
		}
		return nil
	})
	if e != nil && r.Context().Err() == nil {
		log.Println("UDP video:", e)
	}
}

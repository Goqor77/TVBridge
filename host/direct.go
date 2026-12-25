package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"tvbridge/tunnel"
)

const directPort = 48100

var directAddress, directPin string

const directPeer = "100.64.0.2:1"

var directHostPattern = regexp.MustCompile(`^[A-Za-z0-9.-]+$`)

func directBase(address string) (string, error) {
	host, p, e := net.SplitHostPort(address)
	if e != nil || !directHostPattern.MatchString(host) || len(host) > 253 || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") {
		return "", fmt.Errorf("direct address must be hostname:port or IPv4:port")
	}
	n, e := strconv.Atoi(p)
	if e != nil || n < 1 || n > 65535 || strconv.Itoa(n) != p {
		return "", fmt.Errorf("invalid direct port")
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) < 1 || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", fmt.Errorf("invalid hostname")
		}
	}
	return "https://" + strings.ToLower(address), nil
}
func directCertificate(path string) (tls.Certificate, string, error) {
	var cert tls.Certificate
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return cert, "", e
		}
		serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
		if e != nil {
			return cert, "", e
		}
		now := time.Now()
		t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "TVBridge direct host"}, NotBefore: now.Add(-24 * time.Hour), NotAfter: now.AddDate(5, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, BasicConstraintsValid: true}
		der, e := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
		if e != nil {
			return cert, "", e
		}
		k, e := x509.MarshalPKCS8PrivateKey(key)
		if e != nil {
			return cert, "", e
		}
		b = append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: k})...)
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return cert, "", e
		}
		_, we := f.Write(b)
		ce := f.Close()
		if we != nil {
			return cert, "", we
		}
		if ce != nil {
			return cert, "", ce
		}
	} else if e != nil {
		return cert, "", e
	}
	cert, e = tls.X509KeyPair(b, b)
	if e != nil {
		return cert, "", e
	}
	leaf, e := x509.ParseCertificate(cert.Certificate[0])
	if e != nil {
		return cert, "", e
	}
	if time.Now().Before(leaf.NotBefore) || time.Now().After(leaf.NotAfter) {
		return cert, "", fmt.Errorf("direct certificate expired or not yet valid; renew and pair again")
	}
	h := sha256.Sum256(cert.Certificate[0])
	return cert, hex.EncodeToString(h[:]), nil
}

// Public TLS listener is opt-in. No dashboard, pairing, query key, or UDP endpoints.
func directHandler(mux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			http.Error(w, "TLS required", 403)
			return
		}
		if !(tunnel.Allowed(r.URL.Path, r.Method) || (r.URL.Path == "/input-fast" && r.Method == "GET") || (r.URL.Path == "/power" && r.Method == "POST")) || r.URL.Query().Has("key") {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-TVBridge-Key") == "" {
			http.Error(w, "Pairing key required", 401)
			return
		}
		if r.ContentLength > 8192 {
			http.Error(w, "Request too large", 413)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		r.RemoteAddr = directPeer
		if !auth(w, r) {
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func startDirect(dir string, mux http.Handler) {
	b, e := os.ReadFile(filepath.Join(dir, "direct.json"))
	if os.IsNotExist(e) {
		return
	}
	if e != nil {
		log.Println("Direct config:", e)
		return
	}
	var cfg struct {
		Address string `json:"address"`
	}
	if e = json.Unmarshal(b, &cfg); e != nil {
		log.Println("Direct config:", e)
		return
	}
	addr, e := directBase(cfg.Address)
	if e != nil {
		log.Println("Direct config:", e)
		return
	}
	root, e := os.UserConfigDir()
	if e != nil {
		log.Println("Direct identity:", e)
		return
	}
	folder := filepath.Join(root, "TVBridge")
	if e = os.MkdirAll(folder, 0700); e != nil {
		log.Println("Direct identity:", e)
		return
	}
	cert, pin, e := directCertificate(filepath.Join(folder, "direct-tls.pem"))
	if e != nil {
		log.Println("Direct certificate:", e)
		return
	}
	l, e := net.Listen("tcp4", fmt.Sprintf(":%d", directPort))
	if e != nil {
		log.Println("Direct port:", e)
		return
	}
	directAddress, directPin = addr, pin
	// HTTP/1.1 required for Instant Input upgrade. TLS terminates here, not at a relay.
	srv := &http.Server{Handler: directHandler(mux), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}}, TLSNextProto: map[string]func(*http.Server, *tls.Conn, http.Handler){}}
	go func() {
		if e := srv.ServeTLS(l, "", ""); e != nil {
			log.Println("Direct TLS:", e)
		}
	}()
	log.Printf("Direct TLS listening on %d; advertised %s; certificate SHA-256 %s", directPort, addr, pin)
}

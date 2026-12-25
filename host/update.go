package main

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const updateLimit int64 = 512 << 20

type UpdateConfig struct {
	ManifestURL string `json:"manifest_url"`
	PublicKey   string `json:"public_key"`
	AutoCheck   bool   `json:"auto_check"`
}
type UpdateAsset struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type UpdateManifest struct {
	Version            string      `json:"version"`
	Notes              string      `json:"notes"`
	Windows            UpdateAsset `json:"windows"`
	Android            UpdateAsset `json:"android"`
	AndroidVersionCode int         `json:"android_version_code"`
}
type signedUpdate struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

func httpsUpdate(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == ""
}
func updateClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !httpsUpdate(r.URL.String()) {
			return fmt.Errorf("unsafe update redirect")
		}
		return nil
	}}
}
func updateVersion(s string) ([3]int, error) {
	var v [3]int
	p := strings.Split(s, ".")
	if len(p) != 3 {
		return v, fmt.Errorf("invalid version")
	}
	for i, x := range p {
		n, e := strconv.Atoi(x)
		if e != nil || n < 0 || n > 999999 || strconv.Itoa(n) != x {
			return v, fmt.Errorf("invalid version")
		}
		v[i] = n
	}
	return v, nil
}
func newerUpdate(a, b string) bool {
	x, e := updateVersion(a)
	y, f := updateVersion(b)
	if e != nil || f != nil {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func validUpdateAsset(a UpdateAsset) bool {
	b, e := hex.DecodeString(a.SHA256)
	return httpsUpdate(a.URL) && e == nil && len(b) == 32 && a.Size > 0 && a.Size <= updateLimit
}
func parseUpdate(data []byte, key string) (UpdateManifest, error) {
	var m UpdateManifest
	var s signedUpdate
	if e := json.Unmarshal(data, &s); e != nil {
		return m, e
	}
	p, e := base64.StdEncoding.DecodeString(s.Payload)
	if e != nil {
		return m, e
	}
	sig, e := base64.StdEncoding.DecodeString(s.Signature)
	if e != nil {
		return m, e
	}
	der, e := base64.StdEncoding.DecodeString(key)
	if e != nil {
		return m, e
	}
	k, e := x509.ParsePKIXPublicKey(der)
	if e != nil {
		return m, e
	}
	r, ok := k.(*rsa.PublicKey)
	if !ok || r.N.BitLen() < 2048 {
		return m, fmt.Errorf("RSA key too small or invalid")
	}
	h := sha256.Sum256(p)
	if e = rsa.VerifyPKCS1v15(r, crypto.SHA256, h[:], sig); e != nil {
		return m, fmt.Errorf("invalid release signature: %w", e)
	}
	if e = json.Unmarshal(p, &m); e != nil {
		return m, e
	}
	if _, e = updateVersion(m.Version); e != nil || !validUpdateAsset(m.Windows) || !validUpdateAsset(m.Android) || m.AndroidVersionCode <= 0 {
		return m, fmt.Errorf("invalid release metadata")
	}
	return m, nil
}
func readUpdateConfig() (UpdateConfig, error) {
	var c UpdateConfig
	path := filepath.Join(filepath.Dir(filepath.Dir(logPath)), "update-config.json")
	b, e := os.ReadFile(path)
	if e != nil {
		return c, fmt.Errorf("Configure %s first: %w", path, e)
	}
	if len(b) > 16384 {
		return c, fmt.Errorf("update config too large")
	}
	e = json.Unmarshal(b, &c)
	if e == nil && (!httpsUpdate(c.ManifestURL) || c.PublicKey == "") {
		e = fmt.Errorf("invalid update config")
	}
	return c, e
}
func checkUpdate(c UpdateConfig) (UpdateManifest, error) {
	var m UpdateManifest
	if !httpsUpdate(c.ManifestURL) {
		return m, fmt.Errorf("HTTPS required")
	}
	r, e := updateClient(15 * time.Second).Get(c.ManifestURL)
	if e != nil {
		return m, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return m, fmt.Errorf("update HTTP %d", r.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, 262145))
	if e != nil {
		return m, e
	}
	if len(b) > 262144 {
		return m, fmt.Errorf("manifest too large")
	}
	return parseUpdate(b, c.PublicKey)
}
func saveVerifiedUpdate(in io.Reader, a UpdateAsset, path string) error {
	if !validUpdateAsset(a) {
		return fmt.Errorf("invalid asset")
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(path)
		}
	}()
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(in, a.Size+1))
	if e != nil {
		return e
	}
	if n != a.Size || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), a.SHA256) {
		return fmt.Errorf("update size or SHA-256 mismatch")
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	ok = true
	return nil
}
func downloadUpdate(a UpdateAsset) (string, error) {
	if !validUpdateAsset(a) {
		return "", fmt.Errorf("invalid asset")
	}
	r, e := updateClient(10 * time.Minute).Get(a.URL)
	if e != nil {
		return "", e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "", fmt.Errorf("download HTTP %d", r.StatusCode)
	}
	dir, e := os.MkdirTemp(filepath.Dir(filepath.Dir(logPath)), "update-")
	if e != nil {
		return "", e
	}
	path := filepath.Join(dir, "TVBridge-Setup.exe")
	if e = saveVerifiedUpdate(r.Body, a, path); e != nil {
		os.RemoveAll(dir)
		return "", e
	}
	return path, nil
}

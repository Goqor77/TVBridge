package main

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSignedUpdate(t *testing.T) {
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	key := base64.StdEncoding.EncodeToString(der)
	d := []byte("test installer")
	h := sha256.Sum256(d)
	a := UpdateAsset{"https://example.com/update.exe", hex.EncodeToString(h[:]), int64(len(d))}
	p, _ := json.Marshal(UpdateManifest{"1.0.0", "notes", a, a, 24})
	ph := sha256.Sum256(p)
	sig, e := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, ph[:])
	if e != nil {
		t.Fatal(e)
	}
	s := signedUpdate{base64.StdEncoding.EncodeToString(p), base64.StdEncoding.EncodeToString(sig)}
	b, _ := json.Marshal(s)
	m, e := parseUpdate(b, key)
	if e != nil || !newerUpdate(m.Version, "0.9.5") {
		t.Fatalf("%+v %v", m, e)
	}
	s.Payload = base64.StdEncoding.EncodeToString(append(p, ' '))
	b, _ = json.Marshal(s)
	if _, e = parseUpdate(b, key); e == nil {
		t.Fatal("tampering accepted")
	}
	path := filepath.Join(t.TempDir(), "setup.exe")
	if e = saveVerifiedUpdate(bytes.NewReader(d), a, path); e != nil {
		t.Fatal(e)
	}
	bad := path + ".bad"
	if e = saveVerifiedUpdate(bytes.NewReader([]byte("wrong")), a, bad); e == nil {
		t.Fatal("bad asset accepted")
	}
	if _, e = os.Stat(bad); !os.IsNotExist(e) {
		t.Fatal("bad asset retained")
	}
	if newerUpdate("0.9.5", "0.9.5") || newerUpdate("0.8.3", "0.9.5") || newerUpdate("1.0.0-beta", "0.9.5") || httpsUpdate("http://example.com") || httpsUpdate("https://user@example.com") {
		t.Fatal("validation failed")
	}
}

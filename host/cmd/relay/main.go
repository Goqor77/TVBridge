package main

import (
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"time"
	"tvbridge/tunnel"
)

func main() {
	addr := flag.String("listen", ":443", "HTTPS address")
	cert := flag.String("cert", "", "TLS fullchain PEM")
	key := flag.String("key", "", "TLS private key PEM")
	flag.Parse()
	if *cert == "" || *key == "" {
		log.Fatal("TLS certificate and key required")
	}
	s := &http.Server{Addr: *addr, Handler: tunnel.NewRelay(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	log.Fatal(s.ListenAndServeTLS(*cert, *key))
}

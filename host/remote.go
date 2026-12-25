package main

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
)

// An overlay address is only advertised when assigned to a Tailscale interface.
func overlayIP(ip net.IP) bool {
	v := ip.To4()
	return v != nil && v[0] == 100 && v[1] >= 64 && v[1] <= 127
}
func tailscaleIPs() []string {
	result := []string{}
	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || !strings.Contains(strings.ToLower(i.Name), "tailscale") {
			continue
		}
		addresses, _ := i.Addrs()
		for _, address := range addresses {
			ip, _, _ := net.ParseCIDR(address.String())
			if overlayIP(ip) {
				result = append(result, ip.String())
			}
		}
	}
	return result
}
func connectionKind(r *http.Request) string {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	if r.RemoteAddr == directPeer {
		return "direct-tls"
	}
	if r.RemoteAddr == "100.64.0.1:1" {
		return "relay"
	}
	if overlayIP(net.ParseIP(h)) {
		return "vpn"
	}
	return "lan"
}
func pingHandler(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET", 405)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"name": hostName(), "version": version, "connection": connectionKind(r), "encoder": ffmpeg != ""})
}

package main

import (
	"encoding/hex"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
)

const version = "0.9.5"
const discoveryPort = 47991

var rumble [4]atomic.Uint32
var rumbleReady [4]atomic.Bool

func privateIP(ip net.IP) bool {
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || (ip.To4() != nil && ip.To4()[0] == 100 && ip.To4()[1] >= 64 && ip.To4()[1] <= 127))
}
func hostName() string {
	n, _ := os.Hostname()
	if n == "" {
		return "Windows PC"
	}
	return n
}
func discovery() {
	c, e := net.ListenUDP("udp4", &net.UDPAddr{Port: discoveryPort})
	if e != nil {
		log.Printf("UDP discovery port 47991: %v", e)
		return
	}
	defer c.Close()
	b := make([]byte, 128)
	for {
		n, a, e := c.ReadFromUDP(b)
		if e != nil {
			return
		}
		if !privateIP(a.IP) {
			continue
		}
		msg := string(b[:n])
		result := map[string]any{"magic": "TVBRIDGE_V2", "name": hostName(), "port": port, "version": version}
		if msg != "TVBRIDGE_DISCOVER_V2" {
			nonce, ok := strings.CutPrefix(msg, "TVBRIDGE_DISCOVER_V3|")
			raw, err := hex.DecodeString(nonce)
			if !ok || err != nil || len(raw) != 16 {
				continue
			}
			addresses := strings.Join(localIPs(), ",")
			result["addresses"] = addresses
			result["proof"] = discoveryProof(token, nonce, addresses, port)
		}
		p, _ := json.Marshal(result)
		c.WriteToUDP(p, a)
	}
}
func macFor(r *http.Request) string {
	a, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if a == nil {
		return ""
	}
	h, _, _ := net.SplitHostPort(a.String())
	ifaces, _ := net.Interfaces()
	for _, i := range ifaces {
		if len(i.HardwareAddr) != 6 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, v := range addrs {
			ip, _, _ := net.ParseCIDR(v.String())
			if ip != nil && ip.String() == h {
				return i.HardwareAddr.String()
			}
		}
	}
	return ""
}

func rumbleHandler(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	player := 0
	if raw := r.URL.Query().Get("player"); raw != "" {
		var err error
		player, err = strconv.Atoi(raw)
		if err != nil || !validPlayer(player) {
			http.Error(w, "Invalid player", 400)
			return
		}
	}
	v := rumble[player].Load()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"large": v >> 8, "small": v & 255, "available": rumbleReady[player].Load()})
}
func dashboard(w http.ResponseWriter, r *http.Request) {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !net.ParseIP(h).IsLoopback() || (r.Host != "127.0.0.1:"+strconv.Itoa(port) && r.Host != "localhost:"+strconv.Itoa(port)) {
		http.Error(w, "Local PC only", 403)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	b, _ := assets.ReadFile("dashboard.html")
	w.Write(b)
}
func hostStatus(w http.ResponseWriter, r *http.Request) {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !net.ParseIP(h).IsLoopback() || (r.Host != "127.0.0.1:"+strconv.Itoa(port) && r.Host != "localhost:"+strconv.Itoa(port)) {
		http.Error(w, "Local PC only", 403)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"name": hostName(), "port": port, "ips": localIPs(), "vpn_ips": tailscaleIPs(), "key": token, "encoder": ffmpeg != "", "active": sessionActive(), "remote_power": powerEnabled.Load(), "version": version, "relay": remoteAddr, "remote_id": remoteID, "remote_slots": remoteSlots.Load(), "pair_active": pairActive(), "direct": directAddress, "direct_pin": directPin})
}

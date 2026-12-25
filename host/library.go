package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Game struct {
	Name   string   `json:"name"`
	Path   string   `json:"path,omitempty"`
	Args   []string `json:"args,omitempty"`
	Cover  string   `json:"cover,omitempty"`
	Source string   `json:"-"`
	UID    string   `json:"-"`
}

var libraryCache struct {
	sync.Mutex
	at    time.Time
	games []Game
}
var digits = regexp.MustCompile(`^[0-9]{1,12}$`)

func gameID(g Game) int {
	h := sha256.Sum256([]byte(g.UID))
	return int(binary.BigEndian.Uint32(h[:4]) & 0x7fffffff)
}
func smallFile(p string, max int64) ([]byte, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, max))
}

// Valve KeyValues: only quoted strings, braces and line comments are needed for app manifests.
var vdfToken = regexp.MustCompile(`(?m)//[^\r\n]*|"(?:\\.|[^"\\])*"|[{}]`)

func vdfStrings(b []byte, key string) []string {
	ts := vdfToken.FindAllString(string(b), -1)
	var out []string
	for i := 0; i+1 < len(ts); i++ {
		if strings.EqualFold(ts[i], `"`+key+`"`) && strings.HasPrefix(ts[i+1], `"`) {
			v := strings.Trim(ts[i+1], `"`)
			v = strings.ReplaceAll(v, `\\`, `\`)
			v = strings.ReplaceAll(v, `\"`, `"`)
			out = append(out, v)
		}
	}
	return out
}
func firstVDF(b []byte, key string) string {
	v := vdfStrings(b, key)
	if len(v) > 0 {
		return v[0]
	}
	return ""
}
func fileExists(p string) bool { s, e := os.Stat(p); return e == nil && s.Mode().IsRegular() }
func steamRoots() []string {
	var roots []string
	for _, e := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if v := os.Getenv(e); v != "" {
			roots = append(roots, filepath.Join(v, "Steam"))
		}
	}
	if runtime.GOOS == "windows" {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe"), "query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath")
		hideWindow(cmd)
		out, e := cmd.Output()
		if e == nil {
			for _, l := range strings.Split(string(out), "\n") {
				if _, v, ok := strings.Cut(l, "REG_SZ"); ok {
					roots = append(roots, filepath.FromSlash(strings.TrimSpace(v)))
				}
			}
		}
	}
	return roots
}
func steamCover(root, id string) string {
	for _, p := range []string{filepath.Join(root, "appcache", "librarycache", id, "library_600x900.jpg"), filepath.Join(root, "appcache", "librarycache", id+"_library_600x900.jpg"), filepath.Join(root, "appcache", "librarycache", id+"_header.jpg"), filepath.Join(root, "appcache", "librarycache", id, "header.jpg")} {
		if fileExists(p) {
			return p
		}
	}
	return ""
}
func scanSteam(root string) []Game {
	exe := filepath.Join(root, "steam.exe")
	if !fileExists(exe) {
		return nil
	}
	libs := []string{root}
	if b, e := smallFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), 2<<20); e == nil {
		libs = append(libs, vdfStrings(b, "path")...)
	}
	var out []Game
	seen := map[string]bool{}
	for _, lib := range libs {
		if !filepath.IsAbs(lib) {
			continue
		}
		files, _ := filepath.Glob(filepath.Join(lib, "steamapps", "appmanifest_*.acf"))
		for _, p := range files {
			b, e := smallFile(p, 1<<20)
			if e != nil {
				continue
			}
			id, name, dir := firstVDF(b, "appid"), firstVDF(b, "name"), firstVDF(b, "installdir")
			if !digits.MatchString(id) || name == "" || seen[id] || dir == "" || filepath.Base(dir) != dir {
				continue
			}
			state, _ := strconv.Atoi(firstVDF(b, "StateFlags"))
			if state&4 == 0 {
				continue
			}
			if s, e := os.Stat(filepath.Join(lib, "steamapps", "common", dir)); e != nil || !s.IsDir() {
				continue
			}
			seen[id] = true
			out = append(out, Game{Name: name, Path: exe, Args: []string{"-applaunch", id}, Cover: steamCover(root, id), Source: "Steam", UID: "steam:" + id})
			if len(out) >= 300 {
				return out
			}
		}
	}
	return out
}
func scanEpic(dir string) []Game {
	files, _ := filepath.Glob(filepath.Join(dir, "*.item"))
	var out []Game
	for _, p := range files {
		b, e := smallFile(p, 2<<20)
		if e != nil {
			continue
		}
		var v struct{ DisplayName, InstallLocation, LaunchExecutable, AppName string } // incomplete flag decoded separately (JSON uses lower-case b)
		var meta struct {
			Incomplete bool `json:"bIsIncompleteInstall"`
		}
		if json.Unmarshal(b, &v) != nil || json.Unmarshal(b, &meta) != nil || meta.Incomplete || v.DisplayName == "" || v.AppName == "" || !filepath.IsAbs(v.InstallLocation) || filepath.IsAbs(v.LaunchExecutable) {
			continue
		}
		path := filepath.Join(v.InstallLocation, filepath.FromSlash(v.LaunchExecutable))
		rel, e := filepath.Rel(v.InstallLocation, path)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || !strings.EqualFold(filepath.Ext(path), ".exe") || !fileExists(path) {
			continue
		}
		out = append(out, Game{Name: v.DisplayName, Path: path, Source: "Epic", UID: "epic:" + v.AppName})
		if len(out) >= 300 {
			break
		}
	}
	return out
}
func manualGames(dir string) []Game {
	b, e := smallFile(filepath.Join(dir, "games.json"), 2<<20)
	if e != nil {
		return nil
	}
	var gs []Game
	if json.Unmarshal(b, &gs) != nil {
		return nil
	}
	if len(gs) > 100 {
		gs = gs[:100]
	}
	for i := range gs {
		g := &gs[i]
		g.Source = "Manual"
		g.UID = "manual:" + strings.ToLower(filepath.Clean(g.Path)) + "|" + strings.Join(g.Args, "\x00") + "|" + g.Name
		if g.Cover != "" && !filepath.IsAbs(g.Cover) {
			g.Cover = filepath.Join(dir, g.Cover)
		}
	}
	return gs
}
func mergeGames(groups ...[]Game) []Game {
	out := []Game{}
	seen := map[int]bool{}
	for _, gs := range groups {
		for _, g := range gs {
			id := gameID(g)
			if g.Name == "" || g.UID == "" || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, g)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}
func gameList() []Game { return cachedGames(false) }
func cachedGames(refresh bool) []Game {
	libraryCache.Lock()
	defer libraryCache.Unlock()
	age := time.Since(libraryCache.at)
	if age < 30*time.Second && (!refresh || age < 5*time.Second) {
		return libraryCache.games
	}
	exe, _ := os.Executable()
	groups := [][]Game{manualGames(filepath.Dir(exe))}
	for _, root := range steamRoots() {
		groups = append(groups, scanSteam(root))
	}
	if p := os.Getenv("ProgramData"); p != "" {
		groups = append(groups, scanEpic(filepath.Join(p, "Epic", "EpicGamesLauncher", "Data", "Manifests")))
	}
	libraryCache.games = mergeGames(groups...)
	libraryCache.at = time.Now()
	return libraryCache.games
}
func gamesHandler(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	if r.Method != "GET" {
		http.Error(w, "GET", 405)
		return
	}
	list := []map[string]any{}
	for _, g := range cachedGames(r.URL.Query().Get("refresh") == "1") {
		list = append(list, map[string]any{"id": gameID(g), "name": g.Name, "cover": g.Cover != "", "source": g.Source})
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(list)
}
func gameHandler(w http.ResponseWriter, r *http.Request) {
	if !auth(w, r) {
		return
	}
	id, e := strconv.Atoi(r.URL.Query().Get("id"))
	if e != nil {
		http.NotFound(w, r)
		return
	}
	var g Game
	for _, item := range gameList() {
		if gameID(item) == id {
			g = item
			break
		}
	}
	if g.UID == "" {
		http.NotFound(w, r)
		return
	}
	if r.URL.Path == "/cover" && r.Method == "GET" {
		ext := strings.ToLower(filepath.Ext(g.Cover))
		if g.Cover == "" || (ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp") {
			http.NotFound(w, r)
			return
		}
		s, e := os.Stat(g.Cover)
		if e != nil || !s.Mode().IsRegular() || s.Size() > 8<<20 {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeFile(w, r, g.Cover)
		return
	}
	if r.URL.Path != "/launch" || r.Method != "POST" {
		http.Error(w, "POST", 405)
		return
	}
	if !filepath.IsAbs(g.Path) || !strings.EqualFold(filepath.Ext(g.Path), ".exe") || !fileExists(g.Path) {
		http.Error(w, "Game executable missing", 400)
		return
	}
	cmd := exec.Command(g.Path, g.Args...)
	cmd.Dir = filepath.Dir(g.Path)
	if e = cmd.Start(); e != nil {
		http.Error(w, "Launch failed", 500)
		return
	}
	go cmd.Wait()
	w.WriteHeader(204)
}

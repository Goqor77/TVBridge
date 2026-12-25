package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T, p, s string) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestSteamLibrary(t *testing.T) {
	root := t.TempDir()
	lib := t.TempDir()
	fixture(t, filepath.Join(root, "steam.exe"), "")
	fixture(t, filepath.Join(root, "steamapps", "libraryfolders.vdf"), `"libraryfolders" { "1" { "path" "`+lib+`" } }`)
	fixture(t, filepath.Join(lib, "steamapps", "appmanifest_123.acf"), `"AppState" { "appid" "123" "name" "Test Game" "StateFlags" "4" "installdir" "Test" }`)
	fixture(t, filepath.Join(lib, "steamapps", "common", "Test", "game.exe"), "")
	fixture(t, filepath.Join(root, "appcache", "librarycache", "123_library_600x900.jpg"), "cover")
	fixture(t, filepath.Join(lib, "steamapps", "appmanifest_456.acf"), `"AppState" { "appid" "456" "name" "Incomplete" "StateFlags" "2" "installdir" "Test" }`)
	gs := scanSteam(root)
	if len(gs) != 1 || gs[0].Name != "Test Game" || gs[0].Cover == "" || gs[0].Args[1] != "123" {
		t.Fatalf("%+v", gs)
	}
}
func TestEpicLibrary(t *testing.T) {
	dir := t.TempDir()
	install := t.TempDir()
	fixture(t, filepath.Join(install, "Game.exe"), "")
	for _, v := range []struct {
		n, path string
		bad     bool
	}{{"ok", "Game.exe", false}, {"bad", "../Game.exe", false}, {"incomplete", "Game.exe", true}} {
		b, _ := json.Marshal(map[string]any{"DisplayName": v.n, "AppName": v.n, "InstallLocation": install, "LaunchExecutable": v.path, "bIsIncompleteInstall": v.bad})
		fixture(t, filepath.Join(dir, v.n+".item"), string(b))
	}
	gs := scanEpic(dir)
	if len(gs) != 1 || gs[0].Name != "ok" {
		t.Fatalf("%+v", gs)
	}
}
func TestGameIDsAndAuth(t *testing.T) {
	g := Game{Name: "B", UID: "steam:10", Source: "Steam", Path: "private.exe"}
	g2 := Game{Name: "A", UID: "steam:11"}
	gs := mergeGames([]Game{g, g}, []Game{g2})
	if len(gs) != 2 || gs[0].Name != "A" || gameID(gs[1]) != gameID(g) {
		t.Fatal(gs)
	}
	libraryCache.Lock()
	old, at := libraryCache.games, libraryCache.at
	libraryCache.games = gs
	libraryCache.at = time.Now()
	libraryCache.Unlock()
	defer func() { libraryCache.Lock(); libraryCache.games = old; libraryCache.at = at; libraryCache.Unlock() }()
	prev := token
	token = "test"
	defer func() { token = prev }()
	r := httptest.NewRequest("GET", "/games", nil)
	r.RemoteAddr = "127.0.0.1:1000"
	w := httptest.NewRecorder()
	gamesHandler(w, r)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
	r.Header.Set("X-TVBridge-Key", token)
	w = httptest.NewRecorder()
	gamesHandler(w, r)
	var list []map[string]any
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &list) != nil || len(list) != 2 || list[1]["path"] != nil || int(list[1]["id"].(float64)) != gameID(g) {
		t.Fatal(w.Body.String())
	}
}

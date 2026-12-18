// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package wallpaper

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestParseWorkshopID(t *testing.T) {
	valid := [][2]string{
		{"1", "1"},
		{"1234567890", "1234567890"},
		{"0042", "42"},
		{"18446744073709551615", "18446744073709551615"},
		{"https://steamcommunity.com/sharedfiles/filedetails/?id=1234567890", "1234567890"},
		{"https://steamcommunity.com/sharedfiles/filedetails?id=1234567890", "1234567890"},
		{"https://steamcommunity.com/workshop/filedetails/?id=987654321", "987654321"},
		{"http://STEAMCOMMUNITY.COM/workshop/filedetails?id=777&appid=431960&searchtext=rain#top", "777"},
	}
	for _, tc := range valid {
		got, err := ParseWorkshopID(tc[0])
		if err != nil || got != tc[1] {
			t.Errorf("ParseWorkshopID(%q) = (%q, %v), want (%q, nil)", tc[0], got, err, tc[1])
		}
	}

	invalid := []string{
		"",
		"0",
		"-1",
		"+1",
		" 123",
		"123 ",
		"123abc",
		"workshop:123",
		"18446744073709551616",
		"steamcommunity.com/sharedfiles/filedetails/?id=123",
		"ftp://steamcommunity.com/sharedfiles/filedetails/?id=123",
		"steam://url/CommunityFilePage/123",
		"https://user:pass@steamcommunity.com/sharedfiles/filedetails/?id=123",
		"https://evil.com/sharedfiles/filedetails/?id=123",
		"https://steamcommunity.com.evil.com/sharedfiles/filedetails/?id=123",
		"https://sub.steamcommunity.com/sharedfiles/filedetails/?id=123",
		"https://steamcommunity.com:443/sharedfiles/filedetails/?id=123",
		"https://steamcommunity.com/sharedfiles/filedetails/extra?id=123",
		"https://steamcommunity.com/app/431960/workshop/?id=123",
		"https://steamcommunity.com/sharedfiles/%2e%2e/sharedfiles/filedetails/?id=123",
		"https://steamcommunity.com/sharedfiles/filedetails/",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=0",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=18446744073709551616",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&id=456",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&id=123",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&ID=123",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&appid=730",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&appid=",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&appid=431960&appid=431960",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123&appid=431960&AppID=730",
		"https://steamcommunity.com/sharedfiles/filedetails/?id=123;appid=730",
	}
	for _, input := range invalid {
		if got, err := ParseWorkshopID(input); err == nil {
			t.Errorf("ParseWorkshopID(%q) succeeded with %q, want error", input, got)
		}
	}
}

func TestResolveSteamUser(t *testing.T) {
	t.Setenv("MIKAHAYAHI_STEAM_USER", "")
	if _, err := resolveSteamUser(""); err == nil {
		t.Fatal("expected error for missing user")
	}
	t.Setenv("MIKAHAYAHI_STEAM_USER", "env_user-1.2")
	got, err := resolveSteamUser("")
	if err != nil || got != "env_user-1.2" {
		t.Fatalf("resolveSteamUser env = (%q, %v)", got, err)
	}
	got, err = resolveSteamUser("flag@example.com")
	if err != nil || got != "flag@example.com" {
		t.Fatalf("resolveSteamUser flag = (%q, %v)", got, err)
	}

	secret := "TopSecretPass99"
	for _, bad := range []string{
		"anonymous",
		"ANONYMOUS",
		"-login",
		"+quit",
		".hidden",
		"alice " + secret,
		"alice:" + secret,
		"alice\n" + secret,
		"../alice",
		strings.Repeat("a", 65),
	} {
		_, err := resolveSteamUser(bad)
		if err == nil {
			t.Errorf("resolveSteamUser(%q) succeeded, want error", bad)
			continue
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("resolveSteamUser leaked secret in error: %v", err)
		}
	}
}

type workshopEnv struct {
	home     string
	binDir   string
	dataHome string
	logFile  string
}

func setupWorkshopEnv(t *testing.T) workshopEnv {
	t.Helper()
	home := t.TempDir()
	binDir := filepath.Join(home, "bin")
	dataHome := filepath.Join(home, "data")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", dataHome)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(home, "run"))
	t.Setenv("PATH", binDir)
	t.Setenv("MIKAHAYAHI_STEAM_USER", "")
	return workshopEnv{
		home:     home,
		binDir:   binDir,
		dataHome: dataHome,
		logFile:  filepath.Join(home, "steamcmd.log"),
	}
}

func (e workshopEnv) writeSteamCMD(t *testing.T, script string) {
	t.Helper()
	path := filepath.Join(e.binDir, "steamcmd")
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
}

func (e workshopEnv) stagingEntries(t *testing.T) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(WorkshopDir()), ".workshop-staging"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestFetchWorkshopSuccessAndIdempotent(t *testing.T) {
	env := setupWorkshopEnv(t)
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
printf '%s\n' "$@" > "$HOME/steamcmd.log"
if read -r _line; then
  echo "stdin was not closed" >&2
  exit 99
fi
stage="$2"
id="$7"
dst="$stage/steamapps/workshop/content/431960/$id"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Lake Scene"}' > "$dst/project.json"
printf 'pkg-v1' > "$dst/scene.pkg"
`)

	item, err := FetchWorkshop("https://steamcommunity.com/sharedfiles/filedetails/?id=1234567890&appid=431960", "alice")
	if err != nil {
		t.Fatalf("FetchWorkshop failed: %v", err)
	}
	if item.ID != "workshop:1234567890" || item.Title != "Lake Scene" || item.Kind != "we" || item.ProjectType != "scene" {
		t.Fatalf("unexpected item: %+v", item)
	}

	argvBytes, err := os.ReadFile(env.logFile)
	if err != nil {
		t.Fatal(err)
	}
	argv := strings.Split(strings.TrimSpace(string(argvBytes)), "\n")
	if len(argv) != 8 || argv[0] != "+force_install_dir" || argv[2] != "+login" || argv[3] != "alice" ||
		argv[4] != "+workshop_download_item" || argv[5] != "431960" || argv[6] != "1234567890" || argv[7] != "+quit" {
		t.Fatalf("unexpected steamcmd argv: %q", argv)
	}
	stage := argv[1]
	if !filepath.IsAbs(stage) {
		t.Fatalf("stage dir is not absolute: %q", stage)
	}
	if strings.HasPrefix(stage, WorkshopDir()+string(os.PathSeparator)) || stage == WorkshopDir() {
		t.Fatalf("stage dir %q must be outside WorkshopDir %q", stage, WorkshopDir())
	}
	if entries := env.stagingEntries(t); len(entries) != 0 {
		t.Fatalf("staging dir was not cleaned: %v", entries)
	}

	// Repeat fetch by numeric ID works without login or steamcmd on PATH.
	t.Setenv("PATH", "")
	t.Setenv("MIKAHAYAHI_STEAM_USER", "")
	again, err := FetchWorkshop("1234567890", "")
	if err != nil {
		t.Fatalf("idempotent FetchWorkshop failed: %v", err)
	}
	if again.ID != item.ID || again.Source != item.Source {
		t.Fatalf("idempotent fetch mismatch: got %+v, want %+v", again, item)
	}
}

func TestFetchWorkshopFailuresAndNoRawLogs(t *testing.T) {
	env := setupWorkshopEnv(t)

	// Auth failure even with exit 0 must report re-login and never leak raw logs or user.
	env.writeSteamCMD(t, `#!/bin/sh
echo "Logging in user 'alice_secret' to Steam Public...FAILED (Invalid Password)"
echo "RAW_SECRET_BANNER_42" >&2
exit 0
`)
	_, err := FetchWorkshop("101", "alice_secret")
	if err == nil {
		t.Fatal("expected auth failure")
	}
	msg := err.Error()
	if !strings.Contains(msg, "steamcmd +login") {
		t.Errorf("expected re-login hint in error, got: %s", msg)
	}
	if strings.Contains(msg, "RAW_SECRET_BANNER_42") || strings.Contains(msg, "alice_secret") {
		t.Errorf("error leaked raw log or username: %s", msg)
	}
	if entries := env.stagingEntries(t); len(entries) != 0 {
		t.Fatalf("staging dir not cleaned after auth failure: %v", entries)
	}

	// Download failure with exit 0.
	env.writeSteamCMD(t, `#!/bin/sh
echo "Logging in user 'alice' to Steam Public...OK"
echo "ERROR! Download item 102 failed (Timeout)."
echo "INTERNAL_LOG_DO_NOT_LEAK"
exit 0
`)
	_, err = FetchWorkshop("102", "alice")
	if err == nil {
		t.Fatal("expected download failure")
	}
	if strings.Contains(err.Error(), "INTERNAL_LOG_DO_NOT_LEAK") {
		t.Errorf("error leaked raw steam log: %v", err)
	}

	// Timeout kills slow steamcmd cleanly.
	oldTimeout := workshopTimeout
	workshopTimeout = 150 * time.Millisecond
	t.Cleanup(func() { workshopTimeout = oldTimeout })
	env.writeSteamCMD(t, `#!/bin/sh
/bin/sleep 5
`)
	_, err = FetchWorkshop("103", "alice")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got: %v", err)
	}
	if entries := env.stagingEntries(t); len(entries) != 0 {
		t.Fatalf("staging dir not cleaned after timeout: %v", entries)
	}
}

func TestFetchWorkshopRejectsSymlinksAndUnsafeContent(t *testing.T) {
	env := setupWorkshopEnv(t)
	outside := filepath.Join(env.home, "outside.mp4")
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		id      string
		wantErr string
		script  string
	}{
		{
			name:    "symlink inside item",
			id:      "201",
			wantErr: "symlink not allowed",
			script: `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Sym"}' > "$dst/project.json"
printf 'pkg' > "$dst/scene.pkg"
/bin/ln -s "$HOME/outside.mp4" "$dst/leak.mp4"
`,
		},
		{
			name:    "symlinked item directory",
			id:      "202",
			wantErr: "unsafe path",
			script: `#!/bin/sh
set -eu
real="$2/real"
/bin/mkdir -p "$real" "$2/steamapps/workshop/content/431960"
printf '{"type":"scene","title":"SymDir"}' > "$real/project.json"
printf 'pkg' > "$real/scene.pkg"
/bin/ln -s "$real" "$2/steamapps/workshop/content/431960/$7"
`,
		},
		{
			name:    "unsupported web type",
			id:      "203",
			wantErr: "unsupported Wallpaper Engine type",
			script: `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"web","file":"index.html"}' > "$dst/project.json"
printf 'hi' > "$dst/index.html"
`,
		},
		{
			name:    "preview path escape",
			id:      "204",
			wantErr: "unsafe preview path",
			script: `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","preview":"../outside.mp4"}' > "$dst/project.json"
printf 'pkg' > "$dst/scene.pkg"
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env.writeSteamCMD(t, tc.script)
			_, err := FetchWorkshop(tc.id, "alice")
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("FetchWorkshop(%s) err = %v, want substring %q", tc.id, err, tc.wantErr)
			}
			if _, err := os.Lstat(filepath.Join(WorkshopDir(), tc.id)); !os.IsNotExist(err) {
				t.Fatalf("invalid item %s should not be published", tc.id)
			}
			if entries := env.stagingEntries(t); len(entries) != 0 {
				t.Fatalf("staging dir not cleaned: %v", entries)
			}
		})
	}
}

func TestFetchWorkshopPresetDependencies(t *testing.T) {
	env := setupWorkshopEnv(t)
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
if [ "$7" = "300" ]; then
  printf '{"type":"scene","title":"Base Scene"}' > "$dst/project.json"
  printf 'pkg' > "$dst/scene.pkg"
elif [ "$7" = "301" ]; then
  printf '{"title":"Night Preset","dependency":"300","preset":{"speed":1}}' > "$dst/project.json"
fi
`)

	// Fetching preset before dependency reports missing dependency ID.
	_, err := FetchWorkshop("301", "alice")
	if err == nil || !strings.Contains(err.Error(), "300") {
		t.Fatalf("expected error mentioning missing dependency 300, got: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(WorkshopDir(), "301")); !os.IsNotExist(err) {
		t.Fatal("preset with missing dependency must not be published")
	}

	// Fetch dependency first, then preset succeeds.
	if _, err := FetchWorkshop("300", "alice"); err != nil {
		t.Fatalf("FetchWorkshop(300) failed: %v", err)
	}
	preset, err := FetchWorkshop("301", "alice")
	if err != nil {
		t.Fatalf("FetchWorkshop(301) failed: %v", err)
	}
	if preset.ID != "workshop:301" || preset.Title != "Night Preset" || preset.ProjectType != "scene" {
		t.Fatalf("unexpected preset item: %+v", preset)
	}
}

func TestUpdateWorkshopAtomicReplacementAndPreservation(t *testing.T) {
	env := setupWorkshopEnv(t)

	if _, err := UpdateWorkshop("400", "alice"); err == nil {
		t.Fatal("expected error updating uninstalled item")
	}

	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Version 1"}' > "$dst/project.json"
printf 'v1-data' > "$dst/scene.pkg"
`)
	if _, err := FetchWorkshop("400", "alice"); err != nil {
		t.Fatalf("initial fetch failed: %v", err)
	}

	// Failed update (invalid content) must preserve Version 1 intact.
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"application","file":"app.exe"}' > "$dst/project.json"
printf 'bad' > "$dst/app.exe"
`)
	if _, err := UpdateWorkshop("400", "alice"); err == nil {
		t.Fatal("expected update failure for unsupported type")
	}
	data, err := os.ReadFile(filepath.Join(WorkshopDir(), "400", "scene.pkg"))
	if err != nil || string(data) != "v1-data" {
		t.Fatalf("prior version damaged after failed update: %q, %v", data, err)
	}

	// Successful update atomically replaces with Version 2 (also accepting workshop:ID).
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Version 2"}' > "$dst/project.json"
printf 'v2-data' > "$dst/scene.pkg"
`)
	updated, err := UpdateWorkshop("workshop:400", "alice")
	if err != nil {
		t.Fatalf("UpdateWorkshop failed: %v", err)
	}
	if updated.ID != "workshop:400" || updated.Title != "Version 2" {
		t.Fatalf("unexpected updated item: %+v", updated)
	}
	data, err = os.ReadFile(filepath.Join(WorkshopDir(), "400", "scene.pkg"))
	if err != nil || string(data) != "v2-data" {
		t.Fatalf("expected v2-data after update, got %q, %v", data, err)
	}
	var meta struct{ Title string }
	raw, err := os.ReadFile(filepath.Join(WorkshopDir(), "400", "project.json"))
	if err != nil || json.Unmarshal(raw, &meta) != nil || meta.Title != "Version 2" {
		t.Fatalf("unexpected project.json after update: %s, %v", raw, err)
	}
	if entries := env.stagingEntries(t); len(entries) != 0 {
		t.Fatalf("staging dir not cleaned after update: %v", entries)
	}
}

func TestWorkshopDedicatedFlock(t *testing.T) {
	env := setupWorkshopEnv(t)
	if err := os.MkdirAll(WorkshopDir(), 0755); err != nil {
		t.Fatal(err)
	}
	root, err := Canonical(WorkshopDir())
	if err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(filepath.Dir(root), "workshop.lock")
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}

	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Locked"}' > "$dst/project.json"
printf 'pkg' > "$dst/scene.pkg"
`)

	done := make(chan error, 1)
	go func() {
		_, err := FetchWorkshop("500", "alice")
		done <- err
	}()

	select {
	case err := <-done:
		t.Fatalf("FetchWorkshop did not wait for workshop.lock (err=%v)", err)
	case <-time.After(100 * time.Millisecond):
	}

	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("FetchWorkshop failed after unlock: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("FetchWorkshop did not finish after unlock")
	}
}

func TestSteamAuthMatchingRegression(t *testing.T) {
	// Successful cached-credential logins must never be flagged as auth failures.
	for _, benign := range []string{
		"Logging in user 'alice' to Steam Public...OK\nUsing cached credentials ... OK\n",
		"Logging in user 'alice' to Steam Public...Using cached credentials ... OK",
		"Loading Steam API...OK\nUsing cached credentials\nSuccess. Downloaded item 10",
	} {
		if isSteamAuthFailure(strings.ToLower(benign), 0) {
			t.Errorf("false positive auth failure on %q", benign)
		}
	}

	// Actual auth failures and interactive prompts must still be caught.
	for _, failure := range []string{
		"Cached credentials not found",
		"No cached credentials",
		"Cached credentials expired",
		"Cached credentials failed to authenticate",
		"password:",
		"Enter password:",
		"Steam Guard code:",
		"Two-factor code:",
		"Logging in user 'alice' to Steam Public...FAILED (Invalid Password)",
		"ERROR! Not logged on",
	} {
		if !isSteamAuthFailure(strings.ToLower(failure), 0) {
			t.Errorf("missed auth failure on %q", failure)
		}
	}

	// End-to-end fetch succeeds when stub steamcmd prints Using cached credentials ... OK.
	env := setupWorkshopEnv(t)
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
echo "Logging in user 'alice' to Steam Public...OK"
echo "Using cached credentials ... OK"
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Cached OK"}' > "$dst/project.json"
printf 'scene-bytes' > "$dst/scene.pkg"
`)
	item, err := FetchWorkshop("601", "alice")
	if err != nil {
		t.Fatalf("FetchWorkshop failed on cached credentials OK banner: %v", err)
	}
	if item.ID != "workshop:601" || item.Title != "Cached OK" {
		t.Fatalf("unexpected item: %+v", item)
	}
}

func TestRejectZeroByteStagedMediaAndPreservePreviousVersion(t *testing.T) {
	env := setupWorkshopEnv(t)

	// Zero-byte scene.pkg, gifscene.pkg and WE video files are rejected on fetch.
	fetchCases := []struct {
		name   string
		id     string
		script string
	}{
		{
			name: "zero byte scene.pkg",
			id:   "701",
			script: `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Empty Scene"}' > "$dst/project.json"
: > "$dst/scene.pkg"
`,
		},
		{
			name: "zero byte gifscene.pkg",
			id:   "702",
			script: `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Empty GifScene"}' > "$dst/project.json"
: > "$dst/gifscene.pkg"
`,
		},
		{
			name: "zero byte WE video",
			id:   "703",
			script: `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"video","file":"loop.mp4","title":"Empty Video"}' > "$dst/project.json"
: > "$dst/loop.mp4"
`,
		},
	}
	for _, tc := range fetchCases {
		t.Run(tc.name, func(t *testing.T) {
			env.writeSteamCMD(t, tc.script)
			_, err := FetchWorkshop(tc.id, "alice")
			if err == nil || !strings.Contains(err.Error(), "empty project media file") {
				t.Fatalf("FetchWorkshop(%s) err = %v, want empty project media file", tc.id, err)
			}
			if _, err := os.Lstat(filepath.Join(WorkshopDir(), tc.id)); !os.IsNotExist(err) {
				t.Fatalf("zero-byte item %s should not be published", tc.id)
			}
			if entries := env.stagingEntries(t); len(entries) != 0 {
				t.Fatalf("staging dir not cleaned: %v", entries)
			}
		})
	}

	// Install valid scene (710) and valid WE video (711), then fail updates with zero-byte media.
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
if [ "$7" = "710" ]; then
  printf '{"type":"scene","title":"Good Scene"}' > "$dst/project.json"
  printf 'good-scene-pkg' > "$dst/scene.pkg"
else
  printf '{"type":"video","file":"wave.mp4","title":"Good Video"}' > "$dst/project.json"
  printf 'good-video-data' > "$dst/wave.mp4"
fi
`)
	if _, err := FetchWorkshop("710", "alice"); err != nil {
		t.Fatalf("FetchWorkshop(710) failed: %v", err)
	}
	if _, err := FetchWorkshop("711", "alice"); err != nil {
		t.Fatalf("FetchWorkshop(711) failed: %v", err)
	}

	// Failed update with 0-byte scene.pkg preserves previous good scene.
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Broken Scene"}' > "$dst/project.json"
: > "$dst/scene.pkg"
`)
	if _, err := UpdateWorkshop("710", "alice"); err == nil || !strings.Contains(err.Error(), "empty project media file") {
		t.Fatalf("UpdateWorkshop(710) err = %v, want empty project media file", err)
	}
	if data, err := os.ReadFile(filepath.Join(WorkshopDir(), "710", "scene.pkg")); err != nil || string(data) != "good-scene-pkg" {
		t.Fatalf("previous good scene was not preserved: %q, %v", data, err)
	}

	// Failed update with 0-byte video preserves previous good video.
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"video","file":"wave.mp4","title":"Broken Video"}' > "$dst/project.json"
: > "$dst/wave.mp4"
`)
	if _, err := UpdateWorkshop("711", "alice"); err == nil || !strings.Contains(err.Error(), "empty project media file") {
		t.Fatalf("UpdateWorkshop(711) err = %v, want empty project media file", err)
	}
	if data, err := os.ReadFile(filepath.Join(WorkshopDir(), "711", "wave.mp4")); err != nil || string(data) != "good-video-data" {
		t.Fatalf("previous good video was not preserved: %q, %v", data, err)
	}
	if entries := env.stagingEntries(t); len(entries) != 0 {
		t.Fatalf("staging dir not cleaned after failed zero-byte updates: %v", entries)
	}
}

func TestUpdateRollbackFailurePreservesStagingWithRecoveryPath(t *testing.T) {
	env := setupWorkshopEnv(t)
	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Original V1"}' > "$dst/project.json"
printf 'v1-precious' > "$dst/scene.pkg"
`)
	if _, err := FetchWorkshop("800", "alice"); err != nil {
		t.Fatalf("initial fetch failed: %v", err)
	}

	env.writeSteamCMD(t, `#!/bin/sh
set -eu
dst="$2/steamapps/workshop/content/431960/$7"
/bin/mkdir -p "$dst"
printf '{"type":"scene","title":"Candidate V2"}' > "$dst/project.json"
printf 'v2-candidate' > "$dst/scene.pkg"
`)

	// First test: post-exchange Resolve fails and rollback succeeds -> original restored, staging cleaned.
	origResolve := workshopResolve
	origRename := workshopRenameat2
	t.Cleanup(func() {
		workshopResolve = origResolve
		workshopRenameat2 = origRename
	})

	workshopResolve = func(string) (Item, error) {
		return Item{}, errors.New("simulated verify error")
	}
	if _, err := UpdateWorkshop("800", "alice"); err == nil || !strings.Contains(err.Error(), "simulated verify error") {
		t.Fatalf("expected verify error, got: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(WorkshopDir(), "800", "scene.pkg")); err != nil || string(data) != "v1-precious" {
		t.Fatalf("expected rollback to restore v1-precious, got %q, %v", data, err)
	}
	if entries := env.stagingEntries(t); len(entries) != 0 {
		t.Fatalf("staging should be cleaned when rollback succeeds, got: %v", entries)
	}

	// Second test: post-exchange Resolve fails AND rollback RENAME_EXCHANGE also fails ->
	// staging must be preserved and error must include recovery path holding original v1.
	var renameCalls int
	var capturedStaged string
	workshopRenameat2 = func(olddirfd int, oldpath string, newdirfd int, newpath string, flags uint) error {
		renameCalls++
		if renameCalls == 1 {
			capturedStaged = oldpath
			return unix.Renameat2(olddirfd, oldpath, newdirfd, newpath, flags)
		}
		return syscall.EIO
	}
	_, err := UpdateWorkshop("800", "alice")
	if err == nil {
		t.Fatal("expected error when verification and rollback both fail")
	}
	if capturedStaged == "" {
		t.Fatal("expected first RENAME_EXCHANGE to capture staged path")
	}
	if !strings.Contains(err.Error(), capturedStaged) || !strings.Contains(err.Error(), "rollback failed") {
		t.Fatalf("expected error with rollback failure and recovery path %q, got: %v", capturedStaged, err)
	}
	preserved, readErr := os.ReadFile(filepath.Join(capturedStaged, "scene.pkg"))
	if readErr != nil || string(preserved) != "v1-precious" {
		t.Fatalf("original version was not preserved at recovery path %q: %q, %v", capturedStaged, preserved, readErr)
	}
	if entries := env.stagingEntries(t); len(entries) != 1 {
		t.Fatalf("expected preserved staging directory, got: %v", entries)
	}
}

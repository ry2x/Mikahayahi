// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, file, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(contents), 0755); err != nil {
		t.Fatal(err)
	}
}

func isolated(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	t.Setenv("XDG_RUNTIME_DIR", home)
	t.Setenv("XDG_DATA_HOME", home+"/.local/share")
	for _, key := range []string{"MIKAHAYAHI_WALLPAPER_DIR", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_STATE_HOME", "MIKAHAYAHI_THEME_HOOKS_DIR", "MATUGEN_CONFIG", "KAMIMUSUBI_CONFIG"} {
		t.Setenv(key, "")
	}
	return home
}

func TestConfiguration(t *testing.T) {
	home := isolated(t)
	if got := New().directory; got != home+"/Pictures/Wallpapers" {
		t.Fatal(got)
	}
	t.Setenv("KAMIMUSUBI_CONFIG", home+"/custom.json")
	write(t, home+"/custom.json", `{"wallpaper":{"directory":"~/Images","transition":"fade","transitionDurationMs":900}}`)
	if got := New(); got.directory != home+"/Images" || got.duration != 900 || got.effect != "fade" {
		t.Fatalf("%+v", got)
	}
	write(t, home+"/custom.json", `{"wallpaper":{"transitionDurationMs":"2500"}}`)
	if got := New().duration; got != 2500 {
		t.Fatalf("quoted config duration = %d", got)
	}
	write(t, home+"/kamimusubi/wallpaper-transition.json", `{"durationMs":"1200"}`)
	if got := New().duration; got != 1200 {
		t.Fatalf("quoted session duration = %d", got)
	}
	write(t, home+"/kamimusubi/wallpaper-transition.json", `{"durationMs":"invalid"}`)
	if got := New().duration; got != 2500 {
		t.Fatalf("invalid session override did not fall back to config: %d", got)
	}
	t.Setenv("MIKAHAYAHI_WALLPAPER_DIR", "~/override")
	write(t, home+"/kamimusubi/wallpaper-transition.json", `{"transition":"none","durationMs":0}`)
	if got := New(); got.directory != home+"/override" || got.duration != 0 || got.effect != "none" {
		t.Fatalf("%+v", got)
	}
}

func TestRandomAndRefresh(t *testing.T) {
	home := isolated(t)
	th := New()
	a, b := th.directory+"/a.png", th.directory+"/nested/b c.JPG"
	write(t, a, "a")
	write(t, b, "b")
	write(t, th.directory+"/ignore.txt", "")
	if err := os.Symlink(th.directory, th.directory+"/nested/loop"); err != nil {
		t.Fatal(err)
	}
	if got, err := scanWallpapers(th.directory); err != nil || !slices.Equal(got.files, []string{a, b}) {
		t.Fatalf("%+v %v", got, err)
	}
	write(t, home+"/matugen", "#!/bin/sh\necho matugen >> \"$HOME/log\"")
	write(t, home+"/awww", "#!/bin/sh\necho awww >> \"$HOME/log\"")
	write(t, th.hooks+"/20-end", "#!/bin/sh\necho \"$THEME_MODE $THEME_WALLPAPER\" >> \"$HOME/log\"")
	write(t, th.hooks+"/10-first", "#!/bin/sh\necho first >> \"$HOME/log\"; exit 1")
	write(t, th.current, a+"\n")
	if err := th.Random(); err != nil {
		t.Fatal(err)
	}
	if got := th.recorded(); got != b {
		t.Fatalf("selected %q", got)
	}
	if err := os.Remove(th.current); err != nil {
		t.Fatal(err)
	}
	if err := th.Refresh(); err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile(home + "/log")
	if err != nil || string(log) != "matugen\nawww\nfirst\ndark "+b+"\nmatugen\nfirst\ndark "+b+"\n" {
		t.Fatalf("%s %v", log, err)
	}
}

func TestInitialWallpaperSeedsDefaultPicker(t *testing.T) {
	home := isolated(t)
	th := New()
	hypr := home + "/hypr"
	write(t, hypr+"/lockdead.png", "not a wallpaper")
	if _, err := th.initialWallpaper(hypr); err == nil {
		t.Fatal("picked unrelated artwork")
	}
	write(t, hypr+"/wall1.png", "bundled")
	wp, err := th.initialWallpaper(hypr)
	if err != nil || filepath.Dir(wp) != th.directory {
		t.Fatalf("seed: %q %v", wp, err)
	}
	if data, err := os.ReadFile(wp); err != nil || string(data) != "bundled" {
		t.Fatalf("copied wallpaper: %q %v", data, err)
	}
	write(t, wp, "personal")
	if err := copyWallpaper(hypr+"/wall1.png", wp); !os.IsExist(err) {
		t.Fatalf("expected exclusive creation: %v", err)
	}
	if data, _ := os.ReadFile(wp); string(data) != "personal" {
		t.Fatal("overwrote existing wallpaper")
	}
}

func TestInitialWallpaperDoesNotPopulateCustomDirectory(t *testing.T) {
	home := isolated(t)
	t.Setenv("MIKAHAYAHI_WALLPAPER_DIR", "~/unmounted")
	th := New()
	hypr := home + "/hypr"
	write(t, hypr+"/wall0.png", "bundled")
	if wp, err := th.initialWallpaper(hypr); err != nil || wp != hypr+"/wall0.png" {
		t.Fatalf("fallback: %q %v", wp, err)
	}
	if _, err := os.Stat(th.directory); !os.IsNotExist(err) {
		t.Fatal("created a user-configured wallpaper directory")
	}
}

func TestDrawing(t *testing.T) {
	home := isolated(t)
	t.Setenv("SKWD_DRAWING_HOME", home)
	th := New()
	wp := home + "/images/sample.png"
	write(t, wp, "wallpaper")
	if err := os.Chtimes(wp, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
	write(t, th.pack, "{}")
	write(t, home+"/skwd-wall-draw", `#!/bin/sh
printf '{"source":{"path":"%s"}}' "$4" > "$6/manifest.json"
`)
	sha, err := checksum(wp)
	if err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(th.cache, sha, "manifest.json")
	stale := filepath.Join(th.cache, strings.Repeat("a", 64), "manifest.json")
	write(t, stale, "{}")
	write(t, th.cache+"/unrelated/data", "preserve")
	if err := th.Bake(home+"/images", false, true); err != nil {
		t.Fatal(err)
	}
	if !validCache(manifest, wp) || validCache(manifest, th.pack) {
		t.Fatal("invalid manifest validation")
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("stale cache retained")
	}
	if _, err := os.Stat(th.cache + "/unrelated/data"); err != nil {
		t.Fatal(err)
	}
	write(t, home+"/skwd-wall-draw", "#!/bin/sh\nexit 1")
	if err := th.Bake(home+"/images", false, false); err != nil {
		t.Fatal("cache miss", err)
	}
	if err := th.Bake(home+"/images", true, false); err == nil || !validCache(manifest, wp) {
		t.Fatal("force should fail without losing previous cache")
	}
}

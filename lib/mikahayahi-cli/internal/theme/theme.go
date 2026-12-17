// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
)

var Extensions = []string{"png", "jpg", "jpeg", "webp", "jxl"}

type Theme struct {
	current, background, lock, matugen, hooks, cache, palette, pack string
	directory, effect                                               string
	duration                                                        int
}

func readJSON(path string, v any) bool {
	data, err := os.ReadFile(path)
	return err == nil && json.Unmarshal(data, v) == nil
}

// Kamimusubi accepts both JSON numbers and decimal strings in these fields.
func durationMS(raw json.RawMessage) (int, bool) {
	var number json.Number
	if err := json.Unmarshal(raw, &number); err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(number.String())
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func New() *Theme {
	config := paths.Config()
	cache := filepath.Join(paths.Env("XDG_CACHE_HOME", paths.Home(".cache")), "kamimusubi")
	var settings struct {
		Wallpaper struct {
			Directory, Transition string
			TransitionDurationMs  json.RawMessage
		}
	}
	readJSON(paths.Env("KAMIMUSUBI_CONFIG", filepath.Join(config, "kamimusubi/config.json")), &settings)
	var live struct {
		Transition string
		DurationMs json.RawMessage
	}
	readJSON(filepath.Join(paths.Runtime(), "kamimusubi/wallpaper-transition.json"), &live)
	wp := settings.Wallpaper
	if live.Transition != "" {
		wp.Transition = live.Transition
	}
	if wp.Transition == "" || wp.Transition == "null" {
		wp.Transition = "random"
	}
	duration, ok := durationMS(live.DurationMs)
	if !ok {
		duration, _ = durationMS(wp.TransitionDurationMs)
	}
	if wp.Directory == "" {
		wp.Directory = paths.Home("Pictures/Wallpapers")
	}
	return &Theme{
		current:    filepath.Join(paths.Env("XDG_STATE_HOME", paths.Home(".local/state")), "mikahayahi/theme/current-wallpaper"),
		background: paths.Home(".local/share/bg"),
		lock:       filepath.Join(paths.Runtime(), fmt.Sprintf("mikahayahi-theme-%d/lock", os.Getuid())),
		matugen:    paths.Env("MATUGEN_CONFIG", filepath.Join(config, "matugen/config.toml")),
		hooks:      paths.Env("MIKAHAYAHI_THEME_HOOKS_DIR", filepath.Join(config, "mikahayahi/theme-hooks.d")),
		cache:      filepath.Join(cache, "skwd-drawing"),
		palette:    filepath.Join(cache, "skwd-paper-palette.json"),
		pack:       filepath.Join(paths.Env("SKWD_DRAWING_HOME", "/usr/share/skwd-deck/models/drawing"), "pack.json"),
		directory:  paths.ExpandHome(paths.Env("MIKAHAYAHI_WALLPAPER_DIR", wp.Directory)),
		effect:     wp.Transition,
		duration:   duration,
	}
}

func fail(format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	_ = exec.Command("notify-send", "-e", "-u", "critical", "-a", "Mikahayahi", "Theme Error", msg).Run()
	return fmt.Errorf("theme: %s", msg)
}

func (t *Theme) recorded() string {
	data, _ := os.ReadFile(t.current)
	line, _, _ := strings.Cut(string(data), "\n")
	return line
}

func (t *Theme) previous() string {
	if p := t.recorded(); p != "" {
		return p
	}
	if _, err := os.Readlink(t.background); err == nil {
		p, _ := canonical(t.background)
		return p
	}
	return ""
}

func (t *Theme) Status() error {
	fmt.Printf("mode=dark\nwallpaper=%s\n", t.recorded())
	return nil
}

func (t *Theme) Set(file string) error {
	return t.withLock(func(previous string) error {
		return t.applyLocked(file, previous, true)
	})
}

func (t *Theme) Refresh() error {
	return t.withLock(t.refreshLocked)
}

func (t *Theme) refreshLocked(previous string) error {
	if previous == "" {
		return fail("No current wallpaper recorded")
	}
	return t.applyLocked(previous, previous, false)
}

func (t *Theme) Random() error {
	scan, err := scanWallpapers(t.directory)
	if err != nil {
		return fail("%v", err)
	}
	return t.withLock(func(previous string) error {
		files := slices.DeleteFunc(scan.files, func(file string) bool {
			path, err := canonical(file)
			return err != nil || path == previous
		})
		if len(files) == 0 {
			if paths.File(previous) {
				return t.applyLocked(previous, previous, true)
			}
			return fail("No wallpapers found in %s", t.directory)
		}
		return t.applyLocked(files[rand.IntN(len(files))], previous, true)
	})
}

func (t *Theme) save(wp string) error {
	tmp, err := os.CreateTemp(filepath.Dir(t.current), ".wallpaper-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = fmt.Fprintln(tmp, wp)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	link := fmt.Sprintf("%s.tmp.%d", t.background, os.Getpid())
	if err = os.Symlink(wp, link); err != nil {
		return err
	}
	defer os.Remove(link)
	if err = os.Rename(link, t.background); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), t.current)
}

// Serialize the entire read/modify/display cycle across CLI processes.
func (t *Theme) withLock(run func(previous string) error) error {
	for _, path := range []string{t.current, t.background, t.lock} {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
	}
	lock, err := os.OpenFile(t.lock, os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return run(t.previous())
}

func (t *Theme) applyLocked(file, prev string, display bool) error {
	wp, err := canonical(file)
	if err != nil || !paths.File(wp) {
		return fail("Wallpaper file not found: %s", file)
	}
	if !process.Available("matugen") {
		return fail("Required command not found: matugen")
	}
	var args []string
	if paths.File(t.matugen) {
		args = []string{"-c", t.matugen}
	}
	c := exec.Command("matugen", append(args, "image", wp, "-m", "dark", "--source-color-index", "0")...)
	c.Stderr = os.Stderr
	if err = c.Run(); err != nil {
		return fail("matugen failed for %s", wp)
	}
	// A failed first render must not pin an unusable wallpaper for later logins.
	if err = t.save(wp); err != nil {
		return err
	}
	if display {
		t.display(wp, prev)
	}
	entries, _ := os.ReadDir(t.hooks)
	for _, entry := range entries {
		path := filepath.Join(t.hooks, entry.Name())
		if !paths.File(path) || !process.Available(path) {
			continue
		}
		hook := exec.Command(path)
		hook.Env = append(os.Environ(), "THEME_MODE=dark", "THEME_WALLPAPER="+wp)
		if err = process.Run(hook); err != nil {
			fmt.Fprintln(os.Stderr, "mikahayahi-theme: hook failed:", path)
		}
	}
	return nil
}

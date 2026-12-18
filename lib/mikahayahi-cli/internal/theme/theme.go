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
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/wallpaper"
)

var Extensions = wallpaper.Images

func (t *Theme) Directory() string { return t.directory }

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

func (t *Theme) Refresh() error {
	return t.withLock(func(previous string) error {
		if sel := t.selection(previous); sel.Poster != "" {
			previous = sel.Poster
		}
		if previous == "" {
			return fail("No current wallpaper recorded")
		}
		return t.refreshLocked(previous)
	})
}

func (t *Theme) Random() error {
	return t.randomKind("static", true)
}

func (t *Theme) RandomKind(kind string) error { return t.randomKind(kind, false) }
func (t *Theme) randomKind(kind string, legacy bool) error {
	if !slices.Contains([]string{"static", "video", "we", "all"}, kind) {
		return fail("Invalid wallpaper kind: %s", kind)
	}
	items, err := wallpaper.List(t.directory)
	if err != nil {
		return fail("%v", err)
	}
	return t.withLock(func(previous string) error {
		sel := t.selection(previous)
		items = slices.DeleteFunc(items, func(item wallpaper.Item) bool { return kind != "all" && item.Kind != kind })
		if len(items) == 0 {
			if sel.Kind == "static" && kind == "static" && paths.File(sel.Source) {
				item, err := wallpaper.Resolve(sel.Source)
				if err != nil {
					return err
				}
				items = append(items, item)
			} else {
				return fail("No matching wallpapers found")
			}
		}
		if len(items) > 1 {
			items = slices.DeleteFunc(items, func(item wallpaper.Item) bool { return item.Source == sel.Source })
		}
		item := items[rand.IntN(len(items))]
		if err := prepare(&item); err != nil {
			return err
		}
		return t.apply(item, sel, legacy)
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

func (t *Theme) paletteFor(wp string) error {
	if !paths.File(wp) {
		return fail("Wallpaper image not found: %s", wp)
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
	if err := c.Run(); err != nil {
		return fail("matugen failed for %s", wp)
	}
	return nil
}

func (t *Theme) refreshLocked(wp string) error {
	if err := t.paletteFor(wp); err != nil {
		return err
	}
	if err := t.save(wp); err != nil {
		return err
	}
	return t.runHooks(wp)
}

func (t *Theme) runHooks(wp string) error {
	entries, _ := os.ReadDir(t.hooks)
	for _, entry := range entries {
		path := filepath.Join(t.hooks, entry.Name())
		if !paths.File(path) || !process.Available(path) {
			continue
		}
		hook := exec.Command(path)
		hook.Env = append(os.Environ(), "THEME_MODE=dark", "THEME_WALLPAPER="+wp)
		if err := process.Run(hook); err != nil {
			fmt.Fprintln(os.Stderr, "mikahayahi-theme: hook failed:", path)
		}
	}
	return nil
}

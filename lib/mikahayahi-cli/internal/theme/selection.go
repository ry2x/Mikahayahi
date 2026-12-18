// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/wallpaper"
)

type selection struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Source   string `json:"source"`
	Poster   string `json:"poster"`
	Revision string `json:"revision,omitempty"`
}

func (t *Theme) stateDir() string { return filepath.Join(filepath.Dir(t.current), "../wallpaper") }
func (t *Theme) selection(legacy string) selection {
	var s selection
	if readJSON(filepath.Join(t.stateDir(), "current.json"), &s) && s.Source != "" && s.Poster != "" {
		return s
	}
	return selection{ID: legacy, Kind: "static", Source: legacy, Poster: legacy}
}

func (t *Theme) Set(file string) error {
	return t.set(file, true)
}

func (t *Theme) SetWallpaper(file string) error {
	return t.set(file, false)
}

// Decode outside the display lock, then verify that the media did not change.
func (t *Theme) set(file string, legacy bool) error {
	item, err := wallpaper.Resolve(file)
	if err != nil {
		return fail("%v", err)
	}
	if err = prepare(&item); err != nil {
		return err
	}
	return t.withLock(func(prev string) error { return t.apply(item, t.selection(prev), legacy) })
}

func prepare(item *wallpaper.Item) error {
	if !process.Available("matugen") {
		return fail("Required command not found: matugen")
	}
	if item.Kind == "static" {
		return nil
	}
	if !process.Available("skwd-paper-v2") {
		return fail("Video and Wallpaper Engine playback require skwd-paper-v2")
	}
	var worker wallpaper.Worker
	defer worker.Close()
	if err := worker.Ensure(item, true); err != nil {
		return fail("Cannot prepare poster: %v", err)
	}
	return nil
}

func (t *Theme) persist(s selection) error {
	f, err := os.CreateTemp(t.stateDir(), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = t.save(s.Poster); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(t.stateDir(), "current.json"))
}

func (t *Theme) stagePoster(src string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	f, err := os.CreateTemp(t.stateDir(), "poster-*.png")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, in)
	if err = errors.Join(err, f.Close()); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func (t *Theme) render(s selection) error {
	if s.Kind == "static" {
		if !process.Available("skwd-paper-v2") {
			return restoreAwww(s.Source, true)
		}
		return t.skwd("apply", "*", s.Source, "--replace-all").Run()
	}
	cmd := t.skwd("apply", "*", s.Source, "--kind", s.Kind, "--mute", "true", "--replace-all")
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (t *Theme) restoreMotion(s selection) error {
	item, err := wallpaper.Resolve(s.Source)
	// Workshop updates replace the project at the same path. Refresh its
	// saved poster and palette only when we next play that revision.
	if err == nil && (s.Revision != item.Revision() || !paths.File(s.Poster)) {
		if err = prepare(&item); err == nil {
			err = t.apply(item, s, false)
		}
		if err == nil {
			return nil
		}
	}
	if err == nil {
		err = t.render(s)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mikahayahi: restoring poster:", err)
		if paths.File(s.Poster) {
			if e := t.render(selection{Kind: "static", Source: s.Poster}); e != nil {
				fmt.Fprintln(os.Stderr, "mikahayahi: poster display failed:", e)
			}
		}
	}
	return t.refreshLocked(s.Poster)
}

func (t *Theme) apply(item wallpaper.Item, prev selection, legacy bool) error {
	if err := os.MkdirAll(t.stateDir(), 0700); err != nil {
		return err
	}
	next := selection{ID: item.ID, Source: item.Source, Kind: item.Kind, Poster: item.Source}
	motion := item.Kind != "static"
	var err error
	if motion {
		next.Revision = item.Revision()
		next.Poster, err = t.stagePoster(*item.Poster)
		if err != nil {
			return err
		}
	}
	committed := false
	defer func() {
		if motion && !committed {
			os.Remove(next.Poster)
		}
	}()
	if !item.Unchanged() {
		return fail("Wallpaper changed during selection")
	}
	// Keep legacy image theming available in sessions without a compositor.
	display := process.Available("skwd-paper-v2") || process.Available("awww")
	if !display && !legacy {
		return fail("No wallpaper renderer available")
	}
	// Legacy static transitions can consume the newly generated palette.
	paletteFirst := legacy && !motion
	if paletteFirst {
		err = t.paletteFor(next.Poster)
	}
	drawSource := next.Poster
	if item.Poster != nil && paths.File(*item.Poster) {
		drawSource = *item.Poster
	}
	if err == nil && display {
		err = t.display(next, prev, drawSource)
		if err != nil {
			err = fail("Wallpaper display failed: %v", err)
			if !paletteFirst {
				return err
			}
		}
	}
	if err == nil && !paletteFirst {
		err = t.paletteFor(next.Poster)
	}
	if err == nil {
		err = t.persist(next)
	}
	if err != nil {
		if prev.Source != "" {
			if display {
				if e := t.render(prev); e != nil {
					fmt.Fprintln(os.Stderr, "mikahayahi: display rollback failed:", e)
				}
			}
			if e := t.paletteFor(prev.Poster); e != nil {
				fmt.Fprintln(os.Stderr, "mikahayahi: theme rollback failed:", e)
			}
			if e := t.save(prev.Poster); e != nil {
				fmt.Fprintln(os.Stderr, "mikahayahi: state rollback failed:", e)
			}
		} else if display && !paletteFirst && process.Available("skwd-paper-v2") {
			_ = t.skwd("stop").Run()
		}
		return err
	}
	committed = true
	if prev.Kind != "static" && filepath.Dir(prev.Poster) == t.stateDir() && strings.HasPrefix(filepath.Base(prev.Poster), "poster-") && prev.Poster != next.Poster {
		_ = os.Remove(prev.Poster)
	}
	return t.runHooks(next.Poster)
}

func (t *Theme) WallpaperStatus(asJSON bool) error {
	s := t.selection(t.previous())
	type assignment struct {
		Outputs []string `json:"outputs"`
		Source  struct {
			Path string `json:"path"`
			Kind string `json:"kind"`
		} `json:"source"`
	}
	var status struct {
		Saved       *selection   `json:"saved"`
		Assignments []assignment `json:"assignments"`
		Fallback    bool         `json:"fallback"`
	}
	if s.Source != "" {
		status.Saved = &s
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if data, err := exec.CommandContext(ctx, "skwd-paper-v2", "status").Output(); err == nil {
		var live struct {
			Result struct{ Assignments []assignment }
		}
		if json.Unmarshal(data, &live) == nil {
			status.Assignments = live.Result.Assignments
		}
	} else if data, err := exec.CommandContext(ctx, "awww", "query").Output(); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			name, rest, _ := strings.Cut(strings.TrimLeft(line, ": "), ":")
			if _, path, ok := strings.Cut(rest, "image: "); ok {
				a := assignment{Outputs: []string{name}}
				a.Source.Kind = "static"
				a.Source.Path = path
				status.Assignments = append(status.Assignments, a)
			}
		}
	}
	for _, a := range status.Assignments {
		if s.Kind != "static" && a.Source.Path == s.Poster {
			status.Fallback = true
		}
	}
	if status.Assignments == nil {
		status.Assignments = []assignment{}
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(status)
	}
	fmt.Printf("saved=%s\nposter=%s\nfallback=%t\n", s.ID, s.Poster, status.Fallback)
	for _, a := range status.Assignments {
		fmt.Printf("%s\t%s\t%s\n", strings.Join(a.Outputs, ","), a.Source.Kind, a.Source.Path)
	}
	return nil
}

func (t *Theme) RemoveWorkshop(input string) (string, error) {
	id, err := wallpaper.ParseWorkshopRef(input)
	if err != nil {
		return "", err
	}
	targetID := "workshop:" + id
	var removed string
	err = t.withLock(func(prev string) error {
		sel := t.selection(prev)
		targetPath := filepath.Join(wallpaper.WorkshopDir(), id)
		if canonicalTarget, err := wallpaper.Canonical(targetPath); err == nil {
			targetPath = canonicalTarget
		}
		if sel.ID == targetID || (sel.Source != "" && sel.Source == targetPath) {
			return fmt.Errorf("Workshop item %s is currently active; switch to another wallpaper first", id)
		}
		var drawingHash string
		if item, err := wallpaper.Resolve(targetID); err == nil && item.Poster != nil {
			drawingHash, _ = checksum(*item.Poster)
		}
		var err error
		removed, err = wallpaper.RemoveWorkshop(id)
		if err != nil {
			return err
		}
		if drawingHash != "" {
			_ = os.RemoveAll(filepath.Join(t.cache, drawingHash))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return removed, nil
}

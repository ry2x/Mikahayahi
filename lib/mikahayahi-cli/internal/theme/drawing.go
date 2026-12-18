// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/wallpaper"
)

func checksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func validCache(manifest, wp string) bool {
	m, err := os.Stat(manifest)
	if err != nil || m.Size() == 0 {
		return false
	}
	source, err := os.Stat(wp)
	if err != nil || !m.ModTime().After(source.ModTime()) {
		return false
	}
	var data struct{ Source struct{ Path string } }
	return readJSON(manifest, &data) && data.Source.Path == wp
}

func (t *Theme) canDraw() bool { return paths.File(t.pack) && process.Available("skwd-wall-draw") }

// Build outside the live cache entry. A failed renderer must not discard
// the last good artifact, even when --force was requested.
func (t *Theme) prepare(ctx context.Context, wp, sha string, force bool) (string, bool, error) {
	dir := filepath.Join(t.cache, sha)
	manifest := filepath.Join(dir, "manifest.json")
	if !force && validCache(manifest, wp) {
		return manifest, true, nil
	}
	if err := os.MkdirAll(t.cache, 0755); err != nil {
		return "", false, err
	}
	tmp, err := os.MkdirTemp(t.cache, ".drawing-*")
	if err != nil {
		return "", false, err
	}
	defer os.RemoveAll(tmp)
	c := exec.CommandContext(ctx, "skwd-wall-draw", "--pack", t.pack, "--input", wp, "--output", tmp, "--source-sha256", sha)
	if err = c.Run(); err != nil {
		return "", false, err
	}
	info, err := os.Stat(filepath.Join(tmp, "manifest.json"))
	if err != nil || info.Size() == 0 {
		return "", false, fmt.Errorf("no drawing manifest generated")
	}
	if err = ctx.Err(); err != nil {
		return "", false, err
	}
	backup := tmp + ".previous"
	if err = os.Rename(dir, backup); err != nil && !os.IsNotExist(err) {
		return "", false, err
	}
	if err = os.Rename(tmp, dir); err != nil {
		_ = os.Rename(backup, dir)
		return "", false, err
	}
	return manifest, false, os.RemoveAll(backup)
}

func (t *Theme) prune(seen map[string]bool) (int, error) {
	entries, err := os.ReadDir(t.cache)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	count := 0
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || seen[name] || len(name) != sha256.Size*2 {
			continue
		}
		if _, err = hex.DecodeString(name); err != nil {
			continue
		}
		if err = os.RemoveAll(filepath.Join(t.cache, name)); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (t *Theme) Bake(dir string, force, prune bool) error {
	if !t.canDraw() {
		return fail("Drawing requires skwd-wall-draw and model pack %s", t.pack)
	}
	includeWorkshop := dir == ""
	if dir == "" {
		dir = t.directory
	}
	scan, err := wallpaper.ScanDirectory(paths.ExpandHome(dir), false)
	if err != nil && (!includeWorkshop || !os.IsNotExist(err)) {
		return fail("%v", err)
	}
	type bakeEntry struct {
		label string
		item  wallpaper.Item
	}
	var targets []bakeEntry
	seenID := map[string]bool{}
	incomplete := scan.Incomplete
	for _, path := range scan.Files {
		item, err := wallpaper.Resolve(path)
		if err != nil {
			incomplete = true
			fmt.Fprintln(os.Stderr, "mikahayahi: skipping wallpaper:", err)
			continue
		}
		if seenID[item.ID] {
			continue
		}
		seenID[item.ID] = true
		rel, err := filepath.Rel(scan.Root, path)
		if err != nil || rel == "" {
			rel = item.Title
		}
		targets = append(targets, bakeEntry{label: rel, item: item})
	}
	if includeWorkshop {
		entries, err := os.ReadDir(wallpaper.WorkshopDir())
		if err != nil && !os.IsNotExist(err) {
			incomplete = true
			fmt.Fprintln(os.Stderr, "mikahayahi: skipping Workshop directory:", err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if !entry.IsDir() || strings.HasPrefix(name, "workshop:") {
				continue
			}
			id, err := wallpaper.ParseWorkshopRef(name)
			if err != nil || id != name {
				continue
			}
			item, err := wallpaper.Resolve("workshop:" + id)
			if err != nil {
				incomplete = true
				fmt.Fprintln(os.Stderr, "mikahayahi: skipping Workshop wallpaper:", err)
				continue
			}
			if seenID[item.ID] {
				continue
			}
			seenID[item.ID] = true
			targets = append(targets, bakeEntry{label: item.ID, item: item})
		}
	}
	if prune && incomplete {
		fmt.Fprintln(os.Stderr, "mikahayahi: skipping --prune because the wallpaper scan was incomplete")
		prune = false
	}
	if len(targets) == 0 {
		fmt.Println("No wallpapers found in", dir)
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Printf("Baking Drawing cache for %d wallpaper(s) in %s\nCache dir: %s\n", len(targets), dir, t.cache)
	var worker wallpaper.Worker
	defer worker.Close()
	seen := map[string]bool{}
	generated, cached, failed := 0, 0, 0
	for i, target := range targets {
		if ctx.Err() != nil {
			return process.Status(130)
		}
		start := time.Now()
		item := target.item
		wp := item.Source
		var err error
		if item.Kind != "static" {
			if err = worker.Ensure(&item, true); err == nil {
				wp = *item.Poster
			}
		}
		var sha string
		var hit bool
		if err == nil {
			sha, err = checksum(wp)
		}
		if err == nil {
			seen[sha] = true
			_, hit, err = t.prepare(ctx, wp, sha, force)
		}
		if ctx.Err() != nil {
			return process.Status(130)
		}
		prefix := fmt.Sprintf("[%*d/%d]", len(fmt.Sprint(len(targets))), i+1, len(targets))
		switch {
		case err != nil:
			fmt.Fprintf(os.Stderr, "%s failed    %s (%v)\n", prefix, target.label, err)
			failed++
		case hit:
			fmt.Printf("%s cached    %s\n", prefix, target.label)
			cached++
		default:
			fmt.Printf("%s generated %s (%.1fs)\n", prefix, target.label, time.Since(start).Seconds())
			generated++
		}
	}
	summary := fmt.Sprintf("Done: %d generated, %d cached, %d failed", generated, cached, failed)
	if prune && failed == 0 {
		n, err := t.prune(seen)
		if err != nil {
			return err
		}
		summary += fmt.Sprintf(", %d pruned", n)
	}
	fmt.Println(summary)
	if failed > 0 {
		return process.Status(1)
	}
	return nil
}

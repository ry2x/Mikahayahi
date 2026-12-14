// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// filepath.Abs and Join clean ".." lexically. Resolve links first so
// e.g. albums/current/../cover.png follows the target of current.
func canonical(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(real)
}

type wallpaperScan struct {
	root       string
	files      []string
	incomplete bool
}

func (s *wallpaperScan) skip(err error) {
	s.incomplete = true
	fmt.Fprintln(os.Stderr, "mikahayahi: skipping wallpaper entry:", err)
}

// Follow symlinks, but track the current ancestors to avoid directory cycles.
// Only an unreadable root is fatal. Partial scans cannot safely prune caches.
func scanWallpapers(dir string) (wallpaperScan, error) {
	root, err := canonical(dir)
	if err != nil {
		return wallpaperScan{}, err
	}
	scan := wallpaperScan{root: root}
	active := map[string]bool{}
	var walk func(string) error
	walk = func(path string) error {
		real, err := canonical(path)
		if err != nil {
			return err
		}
		if active[real] {
			return fmt.Errorf("directory cycle at %s", path)
		}
		active[real] = true
		defer delete(active, real)
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			file := filepath.Join(path, entry.Name())
			info, err := os.Stat(file)
			if err != nil {
				scan.skip(err)
				continue
			}
			if info.IsDir() {
				if err := walk(file); err != nil {
					scan.skip(err)
				}
			} else if info.Mode().IsRegular() && slices.Contains(Extensions, strings.ToLower(strings.TrimPrefix(filepath.Ext(file), "."))) {
				scan.files = append(scan.files, file)
			}
		}
		return nil
	}
	err = walk(root)
	slices.Sort(scan.files)
	return scan, err
}

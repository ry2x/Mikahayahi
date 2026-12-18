// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import "github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/wallpaper"

func canonical(path string) (string, error) { return wallpaper.Canonical(path) }

type wallpaperScan struct {
	root       string
	files      []string
	incomplete bool
}

func scanWallpapers(dir string) (wallpaperScan, error) {
	scan, err := wallpaper.ScanDirectory(dir, true)
	return wallpaperScan{scan.Root, scan.Files, scan.Incomplete}, err
}

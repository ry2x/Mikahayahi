// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
)

// Called under the theme lock only when neither the state file nor the
// legacy background link supplied a wallpaper.
func (t *Theme) initialWallpaper(hyprDir string) (string, error) {
	if _, err := os.Lstat(t.background); err == nil {
		return "", fmt.Errorf("refusing to replace existing background %s", t.background)
	} else if !os.IsNotExist(err) {
		return "", err
	}

	scan, err := scanWallpapers(t.directory)
	if err == nil && len(scan.files) > 0 {
		return canonical(scan.files[rand.IntN(len(scan.files))])
	}

	// Hyprland ships numbered wallpapers alongside unrelated lock screen art.
	files, err := filepath.Glob(filepath.Join(hyprDir, "wall[0-9]*.png"))
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("no wallpapers found in %s or %s", t.directory, hyprDir)
	}
	src := files[rand.IntN(len(files))]
	// Seed the default picker without writing into a custom or unmounted folder.
	if t.directory != paths.Home("Pictures/Wallpapers") {
		return src, nil
	}
	dst := filepath.Join(t.directory, "Hyprland-"+filepath.Base(src))
	if err := copyWallpaper(src, dst); err != nil {
		fmt.Fprintln(os.Stderr, "mikahayahi: using the system wallpaper directly:", err)
		return src, nil
	}
	return dst, nil
}

func copyWallpaper(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err = os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(dst)
	}
	return err
}

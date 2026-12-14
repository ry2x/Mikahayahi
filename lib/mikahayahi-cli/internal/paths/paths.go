// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package paths

import (
	"os"
	"path/filepath"
	"strings"
)

func Env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Home(path string) string { return filepath.Join(os.Getenv("HOME"), path) }
func Config() string          { return Env("XDG_CONFIG_HOME", Home(".config")) }
func Runtime() string         { return Env("XDG_RUNTIME_DIR", "/tmp") }
func ExpandHome(p string) string {
	if p == "~" {
		return os.Getenv("HOME")
	}
	if strings.HasPrefix(p, "~/") {
		// Keep link/.. intact until the filesystem resolves the link.
		return os.Getenv("HOME") + p[1:]
	}
	return p
}

func File(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// A package may be staged under a temporary prefix for testing.
func BinDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exe), nil
}

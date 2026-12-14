// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package packages

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTargets(t *testing.T) {
	names, err := targets("all")
	if err != nil || !slices.Equal(names, []string{"mikahayahi-remote-desktop", "mikahayahi-system"}) {
		t.Fatalf("all: %v %v", names, err)
	}
	for _, target := range []string{"cli", "mikahayahi-cli"} {
		names, err := targets(target)
		if err != nil || !slices.Equal(names, []string{"mikahayahi-cli"}) {
			t.Fatalf("%s: %v %v", target, names, err)
		}
	}
	if _, err := targets("../foo"); err == nil {
		t.Fatal("unknown target accepted")
	}
}

func TestStowAndOverride(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "base/.config/mikahayahi")
	if err := os.MkdirAll(config, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "repo.marker"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	if err := os.Symlink(config, filepath.Join(home, "mikahayahi")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("MIKAHAYAHI_REPO", "")
	if got, err := repo(); err != nil || got != root {
		t.Fatalf("stow: %q %v", got, err)
	}
	t.Setenv("MIKAHAYAHI_REPO", home)
	if got, err := repo(); err != nil || got != home {
		t.Fatalf("override: %q %v", got, err)
	}
	if err := Run("build", "cli"); err == nil || !strings.Contains(err.Error(), "MIKAHAYAHI_REPO") {
		t.Fatalf("missing PKGBUILD: %v", err)
	}
}

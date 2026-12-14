// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package packages

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
)

func targets(target string) ([]string, error) {
	if target == "all" {
		return []string{"mikahayahi-remote-desktop", "mikahayahi-system"}, nil
	}
	switch name := strings.TrimPrefix(target, "mikahayahi-"); name {
	case "system", "cli", "remote-desktop":
		return []string{"mikahayahi-" + name}, nil
	}
	return nil, fmt.Errorf("unknown package target %q (expected cli, system, remote-desktop or all)", target)
}

func repo() (string, error) {
	if p := os.Getenv("MIKAHAYAHI_REPO"); p != "" {
		return filepath.Abs(p)
	}
	marker, err := filepath.EvalSymlinks(filepath.Join(paths.Config(), "mikahayahi/repo.marker"))
	if err != nil || !strings.HasSuffix(marker, "/base/.config/mikahayahi/repo.marker") {
		return "", fmt.Errorf("cannot locate the checkout. Stow base or set MIKAHAYAHI_REPO")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(marker), "../../..")), nil
}

func Run(action, target string) error {
	names, err := targets(target)
	if err != nil {
		return err
	}
	switch action {
	case "build", "install":
		root, err := repo()
		if err != nil {
			return err
		}
		for _, name := range names {
			file := filepath.Join(root, "packaging", name, "PKGBUILD")
			if !paths.File(file) {
				return fmt.Errorf("missing %s. Set MIKAHAYAHI_REPO to the checkout", file)
			}
		}
		for _, name := range names {
			flag := "-f"
			if action == "install" {
				flag = "-sif"
			}
			fmt.Printf("==> %s %s\n", action, name)
			c := exec.Command("makepkg", flag)
			c.Dir = filepath.Join(root, "packaging", name)
			if err := process.Run(c); err != nil {
				return err
			}
		}
	case "remove":
		// Older autologin packages predate the pacman dependency on the CLI.
		if names[0] == "mikahayahi-cli" {
			if err := exec.Command("pacman", "-Qq", "mikahayahi-system").Run(); err == nil {
				return fmt.Errorf("mikahayahi-system requires mikahayahi-cli for session locking")
			} else if _, ok := err.(*exec.ExitError); !ok {
				return err
			}
		}
		args := []string{"pacman", "-Rns"}
		for _, name := range names {
			if err := exec.Command("pacman", "-Qq", name).Run(); err == nil {
				args = append(args, name)
			} else if _, ok := err.(*exec.ExitError); !ok {
				return err
			}
		}
		if len(args) == 2 {
			fmt.Println("None of the selected Mikahayahi packages are installed.")
			return nil
		}
		return process.Exec(exec.Command("sudo", args...))
	case "status":
		for _, name := range names {
			c := exec.Command("pacman", "-Qi", name)
			c.Env = append(os.Environ(), "LC_ALL=C")
			data, err := c.Output()
			if err != nil {
				if _, ok := err.(*exec.ExitError); !ok {
					return err
				}
				fmt.Println(name + ": not installed")
				continue
			}
			for _, line := range strings.Split(string(data), "\n") {
				key, _, _ := strings.Cut(line, ":")
				switch strings.TrimSpace(key) {
				case "Name", "Version", "Installed Size", "Install Date":
					fmt.Println(line)
				}
			}
			fmt.Println("---")
		}
	}
	return nil
}

// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"os/exec"
	"path/filepath"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
	"github.com/spf13/cobra"
)

func cleanupCmd() *cobra.Command {
	var apply, system bool
	c := command("cleanup-legacy", "Preview or remove legacy Ryprland files", cobra.NoArgs, func([]string) error {
		bin, err := paths.BinDir()
		if err != nil {
			return err
		}
		args := []string{filepath.Join(bin, "../lib/mikahayahi/cleanup-ryprland-legacy.sh")}
		if apply {
			args = append(args, "--apply")
		}
		if system {
			args = append(args, "--system")
		}
		return process.Exec(exec.Command("bash", args...))
	})
	c.Flags().BoolVar(&apply, "apply", false, "Remove listed files (default: preview)")
	c.Flags().BoolVar(&system, "system", false, "Include system files not owned by pacman")
	return c
}

// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/kamimusubi"
	"github.com/spf13/cobra"
)

func shellCmd() *cobra.Command {
	c := &cobra.Command{Args: cobra.NoArgs, Use: "shell", Short: "Control the Kamimusubi shell"}
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("missing shell subcommand (see mikahayahi shell --help)")
	}
	for action, description := range map[string]string{
		"status":      "Show shell status",
		"restart":     "Restart the shell service",
		"reload":      "Reload configuration and theme",
		"prod":        "Switch to the packaged shell",
		"init-config": "Initialize personal settings",
		"path":        "Show the active shell directory",
	} {
		c.AddCommand(command(action, description, cobra.NoArgs, func([]string) error { return kamimusubi.Shell(action, nil) }))
	}
	dev := command("dev [DIR]", "Switch to a development checkout", cobra.MaximumNArgs(1), func(args []string) error { return kamimusubi.Shell("dev", args) })
	dev.ValidArgsFunction = dirs
	c.AddCommand(dev)
	return c
}

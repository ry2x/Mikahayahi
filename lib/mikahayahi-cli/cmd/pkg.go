// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/packages"
	"github.com/spf13/cobra"
)

func pkgCmd() *cobra.Command {
	c := command("pkg", "Manage Arch packages (all excludes the CLI)", cobra.NoArgs, func([]string) error { return packages.Run("status", "all") })
	for action, description := range map[string]string{
		"build":   "Build packages",
		"install": "Build and install packages",
		"remove":  "Uninstall packages",
		"status":  "Show installed versions",
	} {
		sub := command(action+" [TARGET]", description, cobra.MaximumNArgs(1), func(args []string) error {
			target := "all"
			if len(args) > 0 {
				target = args[0]
			}
			return packages.Run(action, target)
		})
		sub.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			if len(args) > 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			return []string{"cli", "remote-desktop", "system", "all\tRemote desktop and system only"}, cobra.ShellCompDirectiveNoFileComp
		}
		c.AddCommand(sub)
	}
	return c
}

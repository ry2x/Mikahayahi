// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/theme"
	"github.com/spf13/cobra"
)

func themeCmd() *cobra.Command {
	c := &cobra.Command{Args: cobra.NoArgs, Use: "theme", Short: "Manage the dark theme and wallpaper"}
	c.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
	set := command("set PATH|workshop:ID", "Apply a wallpaper and regenerate the theme", cobra.ExactArgs(1), func(args []string) error { return theme.New().Set(args[0]) })
	set.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return theme.Extensions, cobra.ShellCompDirectiveFilterFileExt
	}
	var force, prune bool
	bake := command("bake-drawing [DIR]", "Pre-generate Drawing transitions", cobra.MaximumNArgs(1), func(args []string) error {
		var dir string
		if len(args) > 0 {
			dir = args[0]
		}
		return theme.New().Bake(dir, force, prune)
	})
	bake.Flags().BoolVarP(&force, "force", "f", false, "Regenerate valid caches")
	bake.Flags().BoolVar(&prune, "prune", false, "Remove caches outside this wallpaper selection")
	bake.ValidArgsFunction = dirs
	c.AddCommand(set, bake,
		command("random", "Apply a random wallpaper", cobra.NoArgs, func([]string) error { return theme.New().Random() }),
		command("restore", "Restore the saved wallpaper or choose the first one, then refresh the theme", cobra.NoArgs, func([]string) error { return theme.New().Restore() }),
		command("refresh", "Regenerate the current theme", cobra.NoArgs, func([]string) error { return theme.New().Refresh() }),
		command("status", "Show the current wallpaper", cobra.NoArgs, func([]string) error { return theme.New().Status() }))
	return c
}

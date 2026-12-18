// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"path/filepath"
	"strings"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/kamimusubi"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/remote"
	"github.com/spf13/cobra"
)

func arguments(argv []string) []string {
	args := append([]string{}, argv[1:]...)
	switch filepath.Base(argv[0]) {
	case "mikahayahi-theme":
		args = append([]string{"theme"}, args...)
	case "mikahayahi-remote":
		args = append([]string{"remote"}, args...)
	}
	if len(args) > 1 && args[0] == "remote" {
		action := args[1]
		switch action {
		case "-s":
			action = "start"
		case "-t":
			action = "stop"
		default:
			if strings.HasPrefix(action, "--") && remote.Known(action[2:]) {
				action = action[2:]
			}
		}
		args[1] = action
	}
	return args
}

func Execute(argv []string) error {
	// A short-lived intermediate process detaches the history IPC before exec.
	if len(argv) == 3 && argv[1] == "__record-launch" {
		return kamimusubi.StartRecord(argv[2])
	}
	root := &cobra.Command{
		Use:           "mikahayahi",
		Short:         "Manage the Mikahayahi desktop",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(themeCmd(), wallpaperCmd(), remoteCmd(), shellCmd(), ipcCmd(), launchCmd(), lockCmd(), suspendCmd(), pkgCmd(), cleanupCmd())
	root.SetArgs(arguments(argv))
	return root.Execute()
}

func command(use, short string, args cobra.PositionalArgs, run func([]string) error) *cobra.Command {
	return &cobra.Command{
		Use:               use,
		Short:             short,
		Args:              args,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE:              func(_ *cobra.Command, args []string) error { return run(args) },
	}
}

func dirs(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveFilterDirs
}

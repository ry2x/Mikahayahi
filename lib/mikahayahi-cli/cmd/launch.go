// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"
	"os"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/kamimusubi"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
	"github.com/spf13/cobra"
)

func launchCmd() *cobra.Command {
	var browser bool
	c := command("launch DESKTOP-ID COMMAND [ARGS...] | --browser", "Launch an application and record its desktop ID", cobra.ArbitraryArgs, func(args []string) error {
		if browser && len(args) == 0 {
			return kamimusubi.Browser()
		}
		if browser || len(args) < 2 || args[0] == "" {
			fmt.Fprintln(os.Stderr, "Usage: mikahayahi launch <desktop-id> <command> [args...] | --browser")
			return process.Status(2)
		}
		return kamimusubi.Launch(args[0], args[1:])
	})
	c.Flags().BoolVar(&browser, "browser", false, "Open the default browser")
	c.Flags().SetInterspersed(false)
	return c
}

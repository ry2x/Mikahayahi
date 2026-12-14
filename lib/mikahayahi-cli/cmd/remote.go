// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/remote"
	"github.com/spf13/cobra"
)

func remoteCmd() *cobra.Command {
	c := &cobra.Command{Args: cobra.NoArgs, Use: "remote", Short: "Control Sunshine remote desktop"}
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		return fmt.Errorf("missing remote subcommand (see mikahayahi remote --help)")
	}
	for action, description := range remote.Actions {
		sub := command(action, description, cobra.NoArgs, func([]string) error { return remote.Run(action) })
		sub.Hidden = description == ""
		c.AddCommand(sub)
	}
	return c
}

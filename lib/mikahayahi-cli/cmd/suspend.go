// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/kamimusubi"
	"github.com/spf13/cobra"
)

func suspendCmd() *cobra.Command {
	return command("suspend", "Suspend unless Caffeine is active", cobra.NoArgs, func([]string) error { return kamimusubi.Suspend() })
}

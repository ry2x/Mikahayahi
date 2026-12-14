// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/kamimusubi"
	"github.com/spf13/cobra"
)

func lockCmd() *cobra.Command {
	return command("lock", "Lock the session", cobra.NoArgs, func([]string) error { return kamimusubi.Lock() })
}

// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"fmt"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/theme"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/wallpaper"
	"github.com/spf13/cobra"
)

func workshopCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "workshop",
		Short: "Download, update and remove Steam Workshop wallpapers without subscribing",
		Args:  cobra.NoArgs,
	}
	var user string
	c.PersistentFlags().StringVar(&user, "user", "", "Steam account name (defaults to MIKAHAYAHI_STEAM_USER; username only)")
	fetch := command("fetch URL_OR_ID", "Download a Wallpaper Engine Workshop item without subscribing", cobra.ExactArgs(1), func(args []string) error {
		return imported(wallpaper.FetchWorkshop(args[0], user))
	})
	update := command("update ID", "Re-download an installed Wallpaper Engine Workshop item", cobra.ExactArgs(1), func(args []string) error {
		return imported(wallpaper.UpdateWorkshop(args[0], user))
	})
	remove := command("remove ID", "Remove a downloaded Wallpaper Engine Workshop item", cobra.ExactArgs(1), func(args []string) error {
		id, err := theme.New().RemoveWorkshop(args[0])
		if err != nil {
			return err
		}
		fmt.Println(id)
		return nil
	})
	remove.Aliases = []string{"rm"}
	c.AddCommand(fetch, update, remove)
	return c
}

// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/theme"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/wallpaper"
	"github.com/spf13/cobra"
)

func wallpaperCmd() *cobra.Command {
	c := &cobra.Command{Use: "wallpaper", Short: "Manage local and Workshop wallpapers", Args: cobra.NoArgs}
	var link, listJSON, statusJSON bool
	var kind string
	list := command("list", "List wallpapers without generating thumbnails", cobra.NoArgs, func([]string) error {
		items, err := wallpaper.List(theme.New().Directory())
		if err != nil {
			return err
		}
		if listJSON {
			return json.NewEncoder(os.Stdout).Encode(items)
		}
		for _, item := range items {
			fmt.Printf("%s\t%s\t%s\n", item.Kind, item.Title, item.ID)
		}
		return nil
	})
	list.Flags().BoolVar(&listJSON, "json", false, "Print a JSON array")
	add := command("add PATH", "Copy an image or video into the wallpaper directory", cobra.ExactArgs(1), func(args []string) error {
		item, err := wallpaper.Add(theme.New().Directory(), args[0], link)
		return imported(item, err)
	})
	add.Flags().BoolVar(&link, "link", false, "Link the original file or Wallpaper Engine project directory")
	add.ValidArgsFunction = nil
	set := command("set PATH|workshop:ID", "Apply a wallpaper and regenerate the theme", cobra.ExactArgs(1), func(args []string) error { return theme.New().SetWallpaper(args[0]) })
	set.ValidArgsFunction = nil
	random := command("random", "Apply a random wallpaper", cobra.NoArgs, func([]string) error { return theme.New().RandomKind(kind) })
	random.Flags().StringVar(&kind, "kind", "static", "Choose static, video, we or all")
	_ = random.RegisterFlagCompletionFunc("kind", cobra.FixedCompletions([]string{"static", "video", "we", "all"}, cobra.ShellCompDirectiveNoFileComp))
	status := command("status", "Show the saved selection and active outputs", cobra.NoArgs, func([]string) error { return theme.New().WallpaperStatus(statusJSON) })
	status.Flags().BoolVar(&statusJSON, "json", false, "Print saved and live state as JSON")
	c.AddCommand(add, list, set, status, random, thumbsCmd(), workshopCmd())
	return c
}

func imported(item wallpaper.Item, err error) error {
	if err != nil {
		return err
	}
	fmt.Println(item.ID)
	var worker wallpaper.Worker
	defer worker.Close()
	if err := worker.Ensure(&item, false); err != nil {
		fmt.Fprintln(os.Stderr, "mikahayahi: added, thumbnail unavailable:", err)
	}
	return nil
}

func thumbsCmd() *cobra.Command {
	var missing, stdin, jsonl bool
	cmd := command("thumbs [ID...]", "Generate missing wallpaper thumbnails", cobra.ArbitraryArgs, func(args []string) error {
		if (missing || stdin) && len(args) > 0 || (!missing && !stdin && len(args) == 0) {
			return fmt.Errorf("specify IDs, --missing or --stdin")
		}
		if missing {
			items, err := wallpaper.List(theme.New().Directory())
			if err != nil {
				return err
			}
			for _, item := range items {
				if item.Thumbnail == nil {
					args = append(args, item.ID)
				}
			}
		}
		var worker wallpaper.Worker
		defer worker.Close()
		enc := json.NewEncoder(os.Stdout)
		failed := 0
		emit := func(id string, err error) error {
			var item wallpaper.Item
			if err == nil {
				item, err = wallpaper.Resolve(id)
			}
			if err == nil {
				err = worker.Ensure(&item, false)
			}
			var problem *string
			if err != nil {
				failed++
				message := err.Error()
				problem = &message
			}
			if jsonl {
				return enc.Encode(map[string]any{"id": id, "thumbnail": item.Thumbnail, "poster": item.Poster, "error": problem})
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %v\n", id, err)
			} else {
				fmt.Println(*item.Thumbnail)
			}
			return nil
		}
		if stdin {
			sc := bufio.NewScanner(os.Stdin)
			for sc.Scan() {
				var id string
				err := json.Unmarshal(sc.Bytes(), &id)
				if err == nil && id == "" {
					err = fmt.Errorf("expected a nonempty wallpaper ID")
				}
				if err = emit(id, err); err != nil {
					return err
				}
			}
			if err := sc.Err(); err != nil {
				return err
			}
		}
		for _, id := range args {
			if err := emit(id, nil); err != nil {
				return err
			}
		}
		if failed > 0 {
			return fmt.Errorf("%d thumbnail request(s) failed", failed)
		}
		return nil
	})
	cmd.Flags().BoolVar(&missing, "missing", false, "Process the entire library")
	cmd.Flags().BoolVar(&stdin, "stdin", false, "Read one JSON string ID per line")
	cmd.Flags().BoolVar(&jsonl, "jsonl", false, "Emit one JSON result per request")
	cmd.MarkFlagsMutuallyExclusive("stdin", "missing")
	return cmd
}

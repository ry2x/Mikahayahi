# Commands

[Home](../README.md) · [Desktop](Desktop.md) · [Maintenance](Maintenance.md)

Run `mikahayahi --help` to list commands. Append `--help` to a subcommand for its options. Run desktop commands as the user logged into Hyprland.

## Wallpapers and themes

Use `mikahayahi wallpaper` to manage local media. Copy files directly into the [configured folder](Desktop.md#wallpapers-and-themes) or use `add`. Adding prints the item ID and prepares one thumbnail. It leaves the current wallpaper unchanged. Use `--link` for large files or a Wallpaper Engine project directory. Keep linked originals in place.

| Command | Effect |
| --- | --- |
| `mikahayahi wallpaper add ~/Downloads/lake.jpg` | Copy an image into the library without overwriting existing files |
| `mikahayahi wallpaper add --link ~/Videos/waves.mp4` | Link a video into the library |
| `mikahayahi wallpaper add --link ~/Scenes/forest` | Link a project containing `project.json` |
| `mikahayahi wallpaper list --json` | Read library metadata and existing cache paths without conversion |
| `mikahayahi wallpaper thumbs --missing` | Prepare missing thumbnails after a bulk import |
| `mikahayahi wallpaper thumbs --stdin --jsonl` | Read one JSON string ID per line and return an object per request |
| `mikahayahi wallpaper set ~/Videos/waves.mp4` | Apply a file, project directory or `workshop:ID` to all outputs |
| `mikahayahi wallpaper random --kind all` | Include all kinds. The default is `static`, with `video` and `we` also available |
| `mikahayahi wallpaper status --json` | Inspect the saved choice, current assignments and poster fallback |

Supported files include PNG, JPEG, WebP, JXL, MP4, WebM, MKV and MOV. Wallpaper Engine projects can be `scene` or `video`. Playback depends on Skwd's decoder and scene support. Motion starts muted. Videos and scenes require `skwd-paper-v2` with `capture-scenes`. Install `libvips` for 520×320 WebP thumbnails. The CLI keeps the active still frame outside the thumbnail cache so the lock screen, Matugen and theme hooks can use it after a cache cleanup.

### Workshop downloads

Download Wallpaper Engine items by URL or numeric ID. The CLI uses SteamCMD for individual downloads and never requests a subscription. Before the first download or when your cached session expires, sign in interactively in a terminal with a Steam account that owns Wallpaper Engine. Replace `your_account_name` with your Steam login name.

```bash
export MIKAHAYAHI_STEAM_USER=your_account_name
steamcmd +login "$MIKAHAYAHI_STEAM_USER" +quit
```

Pass only the account name via `--user` or `MIKAHAYAHI_STEAM_USER`. Never pass or store passwords or Steam Guard codes in flags or environment variables.

| Command | Effect |
| --- | --- |
| `mikahayahi wallpaper workshop fetch URL_OR_ID` | Download a Wallpaper Engine item into `$XDG_DATA_HOME/mikahayahi/wallpapers/workshop/ID`, print `workshop:ID` and warm one thumbnail. Re-fetching an existing valid item returns it without logging in |
| `mikahayahi wallpaper workshop update ID` | Re-download an installed item and replace it atomically without losing the previous copy on failure |
| `mikahayahi wallpaper workshop remove ID` | Remove a downloaded item and its cached thumbnails/poster (refuses active wallpapers and items required by another preset; alias `rm`) |

If a preset requires another item, fetch the reported dependency ID first. Apply a downloaded item with `mikahayahi wallpaper set workshop:ID`. Updating the active item leaves playback alone until you apply it again or restore the session.

### Theme compatibility

| Command | Effect |
| --- | --- |
| `mikahayahi theme status` | Show the still image used for theming |
| `mikahayahi theme set /path/to/wallpaper.png` | Apply an image, video or project and regenerate the theme |
| `mikahayahi theme random` | Choose another image from the configured folder |
| `mikahayahi theme restore` | Restore the saved selection or initialize the first wallpaper |
| `mikahayahi theme refresh` | Rebuild the theme from the current image |
| `mikahayahi theme bake-drawing [DIR]` | Build Drawing transition caches for a folder |

For `bake-drawing`, `--force` regenerates valid caches. Use `--prune` only when you want to remove caches outside the selected set of wallpapers.

## Shell and session

| Command | Effect |
| --- | --- |
| `mikahayahi shell status` | Check Kamimusubi |
| `mikahayahi shell reload` | Reload configuration and theme |
| `mikahayahi shell restart` | Restart the shell service |
| `mikahayahi shell init-config` | Initialize personal settings |
| `mikahayahi shell path` | Show the active shell directory |
| `mikahayahi shell dev /path/to/Kamimusubi` | Use a local Kamimusubi checkout |
| `mikahayahi shell prod` | Return to the packaged shell |
| `mikahayahi ipc shell status` | Query the running shell over IPC |
| `mikahayahi ipc panel toggle launcher` | Toggle the launcher |
| `mikahayahi lock` | Lock the session |
| `mikahayahi suspend` | Suspend unless Caffeine is active |

## Launch applications

`mikahayahi launch <desktop-id> <command> [args...]` starts the application independently of Kamimusubi. An asynchronous IPC call records the desktop ID when the shell is available.

```bash
mikahayahi launch kitty kitty --title TempTerminal
mikahayahi launch --browser
```

The browser shortcut resolves the default desktop entry once and reports it after a successful `gtk-launch`. Kitty profiles share the `kitty` entry. Yazi counts as `yazi` even when launched in Kitty.

Discord, Sonora and the volume mixer count only when launched. Closing windows, opening panels, switching themes and running the package updater leave scores unchanged.

## Remote desktop

| Command | Effect |
| --- | --- |
| `mikahayahi remote status` | Check standby or streaming state |
| `mikahayahi remote start` | Start Sunshine in standby |
| `mikahayahi remote restore` | Restore local displays while keeping Sunshine running |
| `mikahayahi remote stop` | Stop Sunshine and restore local displays |

## Packages and completion

See [package updates](Maintenance.md#package-updates) for `mikahayahi pkg` targets and [legacy cleanup](Maintenance.md#legacy-cleanup) for `mikahayahi cleanup-legacy`.

The CLI package generates `/usr/share/zsh/site-functions/_mikahayahi` with `mikahayahi completion zsh`. The bundled zsh configuration loads it via `compinit`. Try Tab after `mikahayahi ipc panel toggle`, `mikahayahi pkg install` or `mikahayahi theme set` followed by a space. IPC suggestions mirror Kamimusubi's `core/Ipc.qml` in a static list. Custom handlers still work before the list is updated.

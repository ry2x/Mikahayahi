# Commands

[Home](../README.md) · [Desktop](Desktop.md) · [Maintenance](Maintenance.md)

Run `mikahayahi --help` to list commands. Append `--help` to a subcommand for its options. Run desktop commands as the user logged into Hyprland.

## Wallpapers and themes

| Command | Effect |
| --- | --- |
| `mikahayahi theme status` | Show the current wallpaper |
| `mikahayahi theme set /path/to/wallpaper.png` | Apply an image and regenerate the theme |
| `mikahayahi theme random` | Choose another image from the configured folder |
| `mikahayahi theme restore` | Restore the saved image or initialize the first wallpaper |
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

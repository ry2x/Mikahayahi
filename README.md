# Mikahayahi

Dark-only Arch Linux / Hyprland (Hyprlua) dotfiles, theming pipeline, and Arch Linux system packaging, designed to pair with [Kamimusubi](https://github.com/ry2x/Kamimusubi) (Quickshell).

## Repository Layout

| Path | Description |
| --- | --- |
| `base/` | GNU Stow package for user dotfiles (`hypr`, `matugen`, `kitty`, `zsh`, `systemd --user`, theme hooks) |
| `nvim-yazi/` | GNU Stow package for Neovim and Yazi configurations |
| `packaging/mikahayahi-cli/` | Arch package for the CLI, compatibility links, zsh completion and cleanup helper |
| `packaging/mikahayahi-remote-desktop/` | Arch `PKGBUILD` building and installing `/usr/bin/mikahayahi-remote-desktop` |
| `packaging/mikahayahi-system/` | Arch `PKGBUILD` managing `getty@tty1` autologin and system maintenance timers |
| [`lib/mikahayahi-cli/`](lib/mikahayahi-cli/README.md) | Go module for the Cobra CLI |
| `lib/mikahayahi-remote-desktop/` | Rust display & Sunshine supervisor for on-demand virtual output (`RMT-1`) |
| `system/` | Source files packaged by `mikahayahi-system` |
| `scripts/` | Maintenance helpers (`cleanup-ryprland-legacy.sh`) |

## Key Design Choices

- **Location-Independent Stow + Pacman**: Clone `Mikahayahi` to **any directory** and link user dotfiles with GNU Stow (`base/`, `nvim-yazi/`). The `mikahayahi-cli` package installs the CLI in `/usr/bin`. Only package builds and installs need the checkout. Kamimusubi is installed independently as an Arch package (`kamimusubi`) and writes personal settings to `~/.config/kamimusubi/config.json` outside Stow. Arch `PKGBUILD`s manage system files under `/etc` and `/usr`.
- **Dark-Only Matugen Pipeline**: `mikahayahi theme` applies wallpapers via `skwd-paper-v2` (with `awww` fallback and optional AI `Drawing` transitions via `skwd-deck-bin` + `skwd-drawing-model`), generates dark palettes via `matugen -m dark --source-color-index 0` (including `~/.cache/kamimusubi/theme.json` and `skwd-paper-palette.json`), and executes hooks in `~/.config/mikahayahi/theme-hooks.d/` (including ImageMagick diagonal-cut `launcher_bg.png` generation).
- **Session Services (`systemd --user`)**: Coordinates `kamimusubi` (from the `kamimusubi` package), `mikahayahi-wallpaper-restore`, `cliphist`, `fcitx5`, `hypridle`, `hyprpolkitagent`, and optional `mikahayahi-sunshine`.
- **On-Demand Remote Desktop**: `RMT-1` stays inactive during local use and activates automatically when Sunshine remote sessions connect, notifying Kamimusubi via IPC.

## Prerequisites

- **Arch Linux** with **Hyprland 0.57+** (Hyprlua config support), `hypridle`, `hyprlock`, `hyprpolkitagent`, `xdg-desktop-portal-hyprland`
- Install `base-devel` for Arch package builds. The CLI package uses Go 1.23+ at build time and Python, Lua and zsh during checks.
- **Core desktop & dotfiles tools**: `stow`, `kitty`, `zsh`, `starship`, `thunar`, `fcitx5`, `fcitx5-mozc`, `qt6ct`, `kvantum`, `nwg-look`
- **AUR (recommended)**: `skwd-paper-bin` (wallpaper transitions), `hyprcrop` (screenshots)
- **AUR (optional)**:
  - `skwd-deck-bin` + `skwd-drawing-model` (opt-in AI `Drawing` / `Drawing (Rainbow)` wallpaper transitions)
  - `par_tui`, `missioncenter`, `pavucontrol`, `blueman`, `nm-connection-editor` (default external app launchers)
- **Hyprland plugin (optional)**: `hyprland-scroll-overview` (`scrolloverview`) via `hyprpm` for scroll workspace overview (`split-monitor-workspaces` is vendored in `base/.config/hypr/plugins/`)

## Installation

### 1. Install Kamimusubi (Arch Package)

Build and install [Kamimusubi](https://github.com/ry2x/Kamimusubi) via its `PKGBUILD` (installs `/usr/share/kamimusubi`, `/usr/bin/kamimusubi`, `/usr/lib/systemd/user/kamimusubi.service`, and shell dependencies):

```bash
git clone https://github.com/ry2x/Kamimusubi.git
cd Kamimusubi/packaging/kamimusubi
makepkg -si
kamimusubi init-config
```

### 2. Install the CLI and link dotfiles with GNU Stow

You can place `Mikahayahi` anywhere (e.g. `~/dotfiles/Mikahayahi` or `~/Profile/Mikahayahi`):

```bash
git clone https://github.com/ry2x/Mikahayahi.git ~/dotfiles/Mikahayahi
cd ~/dotfiles/Mikahayahi
(cd packaging/mikahayahi-cli && makepkg -si)
/usr/bin/mikahayahi --help
stow -v base nvim-yazi
```

#### Upgrading from the Stow-managed CLI

Install the CLI package before the next login. Hyprland calls `mikahayahi lock` at startup. From the updated checkout, verify the installed binary and remove only links that point to this checkout's former scripts.

```bash
(cd packaging/mikahayahi-cli && makepkg -si) &&
    /usr/bin/mikahayahi theme status &&
    for name in mikahayahi mikahayahi-theme mikahayahi-remote; do
        link="$HOME/.local/bin/$name"
        if [[ -L "$link" && "$(realpath -m "$link")" == "$(realpath -m "base/.local/bin/$name")" ]]; then
            unlink "$link"
        fi
    done
stow -v base
systemctl --user daemon-reload
```

Start a new zsh session to refresh command paths and completion. The next desktop login reloads Hyprland, hypridle and the Sunshine hook. To update Sunshine sooner, check `mikahayahi remote status` and run `systemctl --user try-restart mikahayahi-sunshine.service` when no remote session is active.

> **Older Kamimusubi installations**
> - Remove any old Stow symlink `~/.config/systemd/user/kamimusubi.service` so systemd picks up `/usr/lib/systemd/user/kamimusubi.service` from the `kamimusubi` package, then run `systemctl --user daemon-reload && systemctl --user reenable --now kamimusubi.service`.
> - If `~/.config/kamimusubi` was previously a symlink into `base/`, back up `config.json`, replace the symlink with a real directory, and restore `config.json` there.

### 3. Machine-Specific Customization

Review and adjust hardware- or user-specific files for your machine:

- **Monitors**: `base/.config/hypr/modules/constants.lua` (`primaryMonitor` / `secondaryMonitor`) and `base/.config/hypr/modules/monitors.lua`
- **GPU / Cursor env vars**: `base/.config/hypr/modules/env.lua` (RDNA4 flags `AQ_MGPU_NO_EXPLICIT` / `HSA_OVERRIDE_GFX_VERSION`, cursor theme `M200`)
- **Per-keyboard layout overrides**: `base/.config/hypr/modules/devices.lua`
- **Lock screen** — Hyprland startup, `Super + L` and hypridle use `mikahayahi lock`. If the CLI is missing during migration, they call `kamimusubi lock` directly or use `hyprlock` when both commands are absent. The selected locker handles its own fallback and timeout. A fresh desktop login picks up all three changes.
- **User avatar**: place or symlink your avatar image at `~/.face` (used by Kamimusubi's lock screen, Control Center, and `hyprlock` fallback)
- **Personal Kamimusubi settings**: edit `~/.config/kamimusubi/config.json` (`weather.location`, `wallpaper.directory`, `externalApps`, etc.)
- **Wallpaper folder**: the selector and random rotation use `wallpaper.directory` or default to `~/Pictures/Wallpapers`. Set `MIKAHAYAHI_WALLPAPER_DIR` before starting Hyprland only to override the folder and disable folder selection. Set `KAMIMUSUBI_CONFIG` to use a custom config file. After upgrading from a session that exported the default folder, start a fresh login session to clear the old override.
- **External monitor brightness (`ddcutil`)**: add your user to the `i2c` group (`sudo usermod -aG i2c "$USER"`) and re-login

### 4. Generate Initial Theme & Enable User Services

Run `mikahayahi theme set` once to generate `~/.cache/kamimusubi/theme.json`, `skwd-paper-palette.json`, and `launcher_bg.png`:

```bash
mikahayahi theme set /path/to/wallpaper.jpg

# Optional: pre-bake Drawing caches for all wallpapers (if skwd-deck-bin + skwd-drawing-model are installed)
mikahayahi theme bake-drawing
```

Enable the session user services:

```bash
systemctl --user daemon-reload
systemctl --user enable --now \
    kamimusubi.service \
    mikahayahi-wallpaper-restore.service \
    cliphist.service \
    fcitx5.service \
    hypridle.service \
    hyprpolkitagent.service
```

Local hypridle hooks work without the remote desktop package. They use Kamimusubi for brightness, Hyprland for display power and `mikahayahi suspend` (Caffeine-aware) for automatic sleep. Installing the optional controller delegates these hooks to it so remote sessions keep their display policy.

### 5. Build & Install System Packages (Optional)

Requires `cargo` for `mikahayahi-remote-desktop`:

```bash
mikahayahi pkg install remote-desktop
mikahayahi pkg install system
```

`mikahayahi-system` installs `/etc/systemd/system/getty@tty1.service.d/autologin.conf` (expanding `MIKAHAYAHI_AUTOLOGIN_USER`, defaulting to the build user) so TTY1 logs in automatically, launches Hyprland via `base/.config/zsh/.zprofile` with a persistent watchdog flag (`~/.local/state/mikahayahi/hypr-starting`, cleared after 15 seconds of live Hyprland startup), and immediately locks the session. TTY2–TTY6 remain standard password logins for recovery. If migrating from `greetd`, disable `greetd.service`, ensure `getty@tty1.service` is enabled, run `sudo systemctl daemon-reload`, and enable optional system timers (e.g. `system-maintenance.timer`, `cachyos-mirrorlist.timer`) or `mikahayahi-sunshine.service` as needed.

## CLI Usage

```bash
# Theme & wallpaper
mikahayahi theme set /path/to/wallpaper.png
mikahayahi theme random
mikahayahi theme restore
mikahayahi theme refresh
mikahayahi theme status
mikahayahi theme bake-drawing [--force] [--prune] [DIR]

# Launch an application and report its desktop ID to the active Kamimusubi shell
mikahayahi launch kitty kitty --title TempTerminal
mikahayahi launch --browser

# Kamimusubi shell control, lock screen, suspend, remote desktop, dev/prod switching & IPC
mikahayahi lock
mikahayahi suspend
mikahayahi remote status
mikahayahi remote start
mikahayahi remote restore
mikahayahi remote stop
mikahayahi shell status
mikahayahi shell reload
mikahayahi shell restart
mikahayahi shell dev /path/to/Kamimusubi
mikahayahi shell prod
mikahayahi shell init-config
mikahayahi shell path
mikahayahi ipc shell status
mikahayahi ipc panel toggle launcher

# Manage Arch PKGBUILDs
mikahayahi pkg status
mikahayahi pkg status cli
mikahayahi pkg build cli
mikahayahi pkg install cli
mikahayahi pkg install all
mikahayahi pkg remove all
```

The old `mikahayahi-theme` and `mikahayahi-remote` names are symlinks to the same executable. Existing calls such as `mikahayahi remote --status`, `mikahayahi-remote --start` and `mikahayahi-theme random` still work. The Rust controller receives the path to the remote compatibility link through `REMOTE_DESKTOP_HOOK`.

Run `mikahayahi cleanup-legacy` to preview cleanup. The packaged Bash helper only removes files with `--apply`. Add `--system` to include legacy system files.

### Package updates

After pulling changes, run `mikahayahi pkg install cli` to rebuild and install the CLI. The actions `build`, `install`, `status` and `remove` accept `cli`, `system`, `remote-desktop` and `all`. Omitting the target selects `all`, which includes only `system` and `remote-desktop`.

`mikahayahi-system` requires `mikahayahi-cli` for session locking after TTY1 autologin. On older installations, update the CLI first and then run `mikahayahi pkg install system` to register this dependency with pacman. The CLI also refuses `pkg remove cli` while an older system package is installed.

For builds and installs, `MIKAHAYAHI_REPO` selects a specific checkout. Otherwise the CLI resolves the Stow link to `~/.config/mikahayahi/repo.marker` under `XDG_CONFIG_HOME`. Status and removal work independently of the checkout.

### zsh completion

The package generates `/usr/share/zsh/site-functions/_mikahayahi` with `mikahayahi completion zsh`. The existing `compinit` loads it automatically. Try Tab after `mikahayahi ipc panel toggle `, `mikahayahi pkg install ` or `mikahayahi theme set `. IPC suggestions come from a static list mirroring Kamimusubi's `core/Ipc.qml`. New or custom handlers still work before the list is updated.

### Launcher history

Application shortcuts use `mikahayahi launch <desktop-id> <command> [args...]`. The command runs independently of Kamimusubi. An asynchronous IPC call records the desktop ID when the shell is available. Browser shortcuts resolve the default desktop entry once and report it after a successful `gtk-launch`.

Kitty profiles share the `kitty` entry. Yazi is counted as `yazi` even when run in Kitty. Discord, Sonora and the volume mixer count only on the launch branch. Closing a window, opening a panel, switching a theme and running the package updater do not affect scores.

## CLI development

See the [CLI development checks](lib/mikahayahi-cli/README.md#development-checks). The Python suite builds a temporary CLI with both compatibility links and uses test doubles for desktop operations.

To test a package build without installing it, run `packaging/mikahayahi-cli/src/mikahayahi --help`. The optional nested remote desktop integration test finds `mikahayahi-remote` on `PATH`. Prepend the package build's `src` directory to test that version.

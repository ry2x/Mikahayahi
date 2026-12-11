# Mikahayahi

Dark-only Arch Linux / Hyprland dotfiles, theming pipeline, and Arch Linux system packaging, designed to pair with [Kamimusubi](https://github.com/ry2x/Kamimusubi) (Quickshell).

## Repository Layout

| Path | Description |
| --- | --- |
| `base/` | GNU Stow package for user dotfiles (`hypr`, `matugen`, `kitty`, `zsh`, `systemd --user`, `mikahayahi` CLI, theme hooks) |
| `nvim-yazi/` | GNU Stow package for Neovim and Yazi configurations |
| `packaging/mikahayahi-remote-desktop/` | Arch `PKGBUILD` building and installing `/usr/bin/mikahayahi-remote-desktop` |
| `packaging/mikahayahi-system/` | Arch `PKGBUILD` managing `/etc/greetd`, `udev` rules, `sysusers`/`tmpfiles`, and system maintenance timers |
| `lib/mikahayahi-remote-desktop/` | Rust display & Sunshine supervisor for on-demand virtual output (`RMT-1`) |
| `system/` | Source files packaged by `mikahayahi-system` |
| `scripts/` | Maintenance helpers (`cleanup-ryprland-legacy.sh`, `set-greeter-background.sh`) |

## Key Design Choices

- **Stow + Pacman**: GNU Stow manages shared dotfiles (`base/`, `nvim-yazi/`). Kamimusubi writes personal settings to a local file outside Stow. Arch `PKGBUILD`s manage system files under `/etc` and `/usr`.
- **Dark-Only Matugen Pipeline**: `mikahayahi-theme` applies wallpapers via `skwd-paper-v2` (with `awww` fallback and optional AI `Drawing` transitions via `skwd-deck-bin` + `skwd-drawing-model`), generates dark palettes via `matugen -m dark --source-color-index 0` (including `~/.cache/kamimusubi/theme.json` and `skwd-paper-palette.json`), and executes hooks in `~/.config/mikahayahi/theme-hooks.d/` (including ImageMagick diagonal-cut `launcher_bg.png` generation).
- **Session Services (`systemd --user`)**: Manages `mikahayahi-wallpaper-restore`, `cliphist`, `fcitx5`, `hypridle`, `kamimusubi`, and `mikahayahi-sunshine`.
- **On-Demand Remote Desktop**: `RMT-1` stays inactive during local use and activates automatically when Sunshine remote sessions connect, notifying Kamimusubi via IPC.

## Installation

### 1. Clone Repositories

```bash
mkdir -p ~/Profile
git clone https://github.com/ry2x/Mikahayahi.git ~/Profile/Mikahayahi
git clone https://github.com/ry2x/Kamimusubi.git ~/Profile/Kamimusubi
```

### 2. Link User Dotfiles with GNU Stow

Kamimusubi saves changes such as wallpaper preferences directly to its config.
If an older installation still links this directory into `base/`, back up
`config.json` outside the checkout before updating. Replace the directory
symlink with a real directory and restore your copy there.

On first install, copy the Kamimusubi template before running Stow, then edit
`weather.location` locally. Repeating these commands preserves your settings.

```bash
cd ~/Profile/Mikahayahi
config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/kamimusubi"
mkdir -p "$config_dir"
cp --update=none ~/Profile/Kamimusubi/config.json.template "$config_dir/config.json"
stow -v base nvim-yazi
```

### 3. Build & Install System Packages (Optional)

```bash
mikahayahi pkg install remote-desktop
mikahayahi pkg install system
```

### 4. Enable User Services

```bash
systemctl --user daemon-reload
systemctl --user enable --now mikahayahi-wallpaper-restore.service fcitx5.service hypridle.service kamimusubi.service
```

## CLI Usage

```bash
# Theme & wallpaper
mikahayahi theme set /path/to/wallpaper.png
mikahayahi theme random
mikahayahi theme refresh
mikahayahi theme status
mikahayahi theme bake-drawing [--force] [--prune] [DIR]

# Kamimusubi shell control & IPC
mikahayahi shell status
mikahayahi shell reload
mikahayahi shell restart
mikahayahi ipc shell status
mikahayahi ipc panel toggle launcher

# Manage Arch PKGBUILDs
mikahayahi pkg status
mikahayahi pkg install all
mikahayahi pkg remove all

# Greeter wallpaper
mikahayahi set greeter-background /path/to/image.png
```

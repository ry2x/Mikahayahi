# Mikahayahi

Dark-only desktop dotfiles and Arch Linux packaging for Hyprland, built to pair with [Kamimusubi](../Kamimusubi) (Quickshell).

## Architecture

- **User Dotfiles (`base/`, `nvim-yazi/`)**: Managed cleanly via GNU Stow (`stow -v base nvim-yazi`).
- **System & Compiled Binaries (`packaging/`)**: Managed cleanly via Arch Linux `PKGBUILD`s (`pacman`), so every `/etc`, `/usr/bin`, `/usr/lib/systemd/system`, and `/usr/lib/udev/rules.d` file can be cleanly uninstalled with `pacman -Rns`:
  - `packaging/mikahayahi-remote-desktop`: Rust display/Sunshine controller installed to `/usr/bin/mikahayahi-remote-desktop`
  - `packaging/mikahayahi-system`: `greetd` remote login, udev, sysusers/tmpfiles, and system maintenance timers
- **Desktop Shell**: [Kamimusubi](../Kamimusubi) (`kamimusubi.service`)
- **Theming**: Dark-only `mikahayahi-theme` (`awww` + `matugen -m dark --source-color-index 0` → `~/.cache/kamimusubi/theme.json`)
- **Session Daemons (`systemd --user`)**: `awww-daemon`, `mikahayahi-wallpaper-restore`, `cliphist`, `fcitx5`, `hypridle`, `kamimusubi`, `mikahayahi-sunshine`

## CLI Usage

```bash
# Theme & shell
mikahayahi theme random
mikahayahi shell status
mikahayahi ipc shell status

# Build / install / cleanly remove Arch packages
mikahayahi pkg status
mikahayahi pkg install remote-desktop
mikahayahi pkg install system
mikahayahi pkg remove all

# Inspect & remove legacy non-Stow files from Ryprland-dot (v1)
mikahayahi cleanup-legacy                  # dry-run (user files)
mikahayahi cleanup-legacy --apply          # remove user-level legacy files
mikahayahi cleanup-legacy --system         # dry-run (user + untracked system files)
mikahayahi cleanup-legacy --system --apply # remove before `mikahayahi pkg install system`
```

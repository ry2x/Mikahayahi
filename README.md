# Mikahayahi

Mikahayahi sets up a dark Hyprland desktop on Arch Linux with [Kamimusubi](https://github.com/ry2x/Kamimusubi) as its Quickshell interface. A wallpaper sets the colors across the desktop. Sunshine uses a virtual display (`RMT-1`) when a remote session connects.

Start here to install both projects together. Pacman manages the applications and system packages. GNU Stow links the dotfiles from this checkout, so **keep the checkout in place**.

## Installation

Use an up-to-date **Arch Linux x86_64** system with Git, sudo access and a CPU supported by the [CachyOS optimized repositories](https://wiki.cachyos.org/features/optimized_repos/). Run the installer as your login user. Full setup requires a working systemd user session and the standard `~/.config` directory.

> [!IMPORTANT]
> Both installation modes use CachyOS packages. Adding the repositories changes pacman configuration and runs a system upgrade.
>
> A full install can enable **TTY1 autologin** for your zsh account. Review [login and recovery](docs/Installation.md#tty1-autologin) and [monitor settings](docs/Desktop.md#before-starting-hyprland) before proceeding.

### Preview the changes

Install Git with `sudo pacman -S git` if needed. Choose a permanent location for the checkout.

```bash
git clone https://github.com/ry2x/Mikahayahi.git ~/dotfiles/Mikahayahi
cd ~/dotfiles/Mikahayahi
./install.sh --dry-run
```

The preview runs without sudo or downloads. Review the package choices, service decisions and any file conflicts. If Stow is missing, the installer checks conflicts after installing it.

### Choose an installation mode

| Goal | Command |
| --- | --- |
| Install packages and configure the desktop | `./install.sh` |
| Install packages only, without setting up a new desktop or enabling new autologin | `./install.sh --packages-only` |

Add `--dry-run` to either command to preview it. Both modes ask about Drawing transitions, Discord, Sonora and the Mozc dictionary.

## First session

After a full install, check your [display and keyboard settings](docs/Desktop.md#before-starting-hyprland). If Hyprland does not start automatically, run `start-hyprland` from a TTY. The first session picks a wallpaper locally and generates the theme.

Press **Super + Return** for a terminal, **Super + R** for the launcher or **Super + Shift + N** for Control Center.

## Documentation

| Guide | What you can do |
| --- | --- |
| [Installation](docs/Installation.md) | Review package choices, GPU drivers, CPU microcode, backups and login changes |
| [Desktop](docs/Desktop.md) | Configure displays, shortcuts, wallpapers, Wi-Fi, Bluetooth and Sunshine |
| [Commands](docs/Commands.md) | Control the shell, change themes, launch apps and manage remote sessions |
| [Troubleshooting](docs/Troubleshooting.md) | Resolve Stow conflicts, recover a failed login or diagnose missing services |
| [Maintenance](docs/Maintenance.md) | Update packages, locate source files and run development checks |

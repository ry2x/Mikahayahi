# Mikahayahi

Mikahayahi sets up a dark Hyprland desktop on Arch Linux with [Kamimusubi](https://github.com/ry2x/Kamimusubi) as its Quickshell interface. A wallpaper sets the colors across the desktop. Sunshine uses a virtual display (`RMT-1`) when a remote session connects.

Start here to install both projects together. Pacman manages the applications and system packages. GNU Stow links the dotfiles from this checkout, so **keep the checkout in place**.

## Installation

### Quick install

On Arch Linux x86_64, run these commands as your login user with sudo access. Review the [installation guide](docs/Installation.md) first. Setup uses CachyOS repositories and can enable TTY1 autologin for zsh accounts.

```bash
sudo pacman -S --needed git
git clone https://github.com/ry2x/Mikahayahi.git ~/dotfiles/Mikahayahi
cd ~/dotfiles/Mikahayahi
./install.sh
```

The full installer enables the [UFW firewall](docs/Installation.md#firewall) by default. Review your remote access rules before installing.

### `--dry-run`

To preview packages, services and potential file conflicts, replace the last command above with the following. The preview runs without sudo, downloads or system changes.

```bash
./install.sh --dry-run
```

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

# Installation

[Home](../README.md) · [Desktop](Desktop.md) · [Troubleshooting](Troubleshooting.md)

Use the [quick start](../README.md#installation) to clone Mikahayahi and preview the installation. This guide explains what [install.sh](../install.sh) changes and which settings it preserves.

## Requirements

Use an up-to-date **Arch Linux x86_64** system with Git, sudo access and a CPU supported by the [CachyOS optimized repositories](https://wiki.cachyos.org/features/optimized_repos/). Install Git with `sudo pacman -S --needed git` if needed.

Both modes use CachyOS packages. Adding the repositories changes pacman configuration and runs a system upgrade. Before a full install, review [TTY1 autologin](#tty1-autologin) and [monitor settings](Desktop.md#before-starting-hyprland).

## Choose a mode

Run `./install.sh` for full desktop setup or `./install.sh --packages-only` to install packages without configuring the desktop.

| Step | Full install | `--packages-only` |
| --- | --- | --- |
| Set up CachyOS repositories if needed | Yes | Yes |
| Detect hardware and install the selected packages | Yes | Yes |
| Install system maintenance timers | Yes, activation is manual | Yes, activation is manual |
| Link dotfiles and initialize Kamimusubi and Matugen | Yes | Skip |
| Configure desktop services, NetworkManager and BlueZ | Yes, subject to checks below | Skip |
| Set up [UFW](#firewall) | Install, start and enable at boot | Install package only |
| Enable TTY1 autologin | Eligible zsh accounts | Preserve an existing managed configuration only |

Run either mode as a regular user with sudo access. Full setup checks that `systemctl --user show-environment` works and that `XDG_CONFIG_HOME` is unset or set to `$HOME/.config`. The installer leaves your login shell unchanged.

Use `./install.sh --dry-run` for a full preview or `./install.sh --dry-run --packages-only` to preview package choices without checking the desktop session.

## Package choices

The installer asks four questions before using sudo, including during previews. Press Enter to accept a default.

| Prompt | Default | Selection |
| --- | --- | --- |
| SKWD Drawing transitions | No | `skwd-deck-bin` and `skwd-drawing-model` via paru |
| Discord | No | `discord` via pacman |
| Sonora | No | `sonora-bin` via paru |
| Mozc | 1 (UT) | **1** installs `mozc-ut` and `fcitx5-mozc-ut`. **2** installs `fcitx5-mozc-ext-neologd`. Both use paru. |

Skipping an optional app keeps an existing installation. Switching Mozc variants may prompt you to replace conflicting packages. If input ends early, a preview uses the remaining defaults and a real install stops before making changes.

## Vulkan and CPU microcode

Both modes inspect hardware before calling sudo. Check the package list in the preview, especially on hybrid systems.

| Detected hardware | Installer action |
| --- | --- |
| AMD GPU | Install `vulkan-radeon` |
| Intel GPU | Install `vulkan-intel` |
| NVIDIA GPU, including Nouveau | Warn and leave NVIDIA driver selection to you |
| AMD CPU | Install `amd-ucode` |
| Intel CPU | Install `intel-ucode` |

The installer checks all PCI display controllers, skips devices bound to `vfio-pci` or `pci-stub`, and selects each supported Vulkan driver once. An NVIDIA GPU does not prevent selection of a driver for an Intel or AMD GPU. See [ArchWiki on Vulkan](https://wiki.archlinux.org/title/Vulkan).

Virtual machines and containers skip CPU microcode. On physical machines, pacman hooks handle initramfs updates. The installer leaves boot loader settings unchanged. Reboot to load the update and check [ArchWiki on microcode](https://wiki.archlinux.org/title/Microcode) if you use a custom boot setup.

## Package sources

Every run submits the full package list and your selections, including packages already installed. See [install.sh](../install.sh) for the complete list.

1. Pacman installs `base-devel`, Git and Stow. The CachyOS script uses GCC for CPU detection.
2. If `pacman-conf --repo-list` lacks `cachyos`, the installer downloads the [CachyOS repository script](https://github.com/CachyOS/cachyos-repo-add-script) and verifies the archive against the SHA-256 pinned in the installer. Running `sudo ./cachyos-repo.sh` installs CachyOS pacman, backs up and updates `/etc/pacman.conf`, and runs a system upgrade.
3. Pacman installs `cachyos/sunshine`, `cachyos/paru`, `cachyos/zen-browser-bin` and the desktop packages. Existing LizardByte repositories are left untouched. The desktop includes Hyprland 0.57+, Fcitx5, PipeWire, NetworkManager, Blueman, Kitty, Neovim and Yazi. Pacman may offer to replace PulseAudio with `pipewire-pulse`.
4. Paru installs `hyprcrop`, `par_tui`, `skwd-paper-bin` and the selected extras. The installer supplies `devtools` for paru's chroot builds.
5. The installer fetches a temporary shallow clone of [Kamimusubi](https://github.com/ry2x/Kamimusubi). It runs `makepkg -sif` for Kamimusubi and the local [Mikahayahi packages](../packaging/), rebuilding even at the same version. It installs `mikahayahi-system` last, after any requested desktop setup succeeds.

## Dotfiles and backups

The full installer checks for conflicts before linking [base](../base/) and [nvim-yazi](../nvim-yazi/) into your home directory with GNU Stow. [Resolve any conflicts](Troubleshooting.md#stow-reports-conflicts) before continuing.

Matugen rewrites its [configured outputs](../base/.config/matugen/config.toml) at login and on wallpaper changes. These include GTK stylesheets and Cava and Hyprcrop settings. The preview lists existing outputs. Each full install backs them up before linking files and prints the private backup directory.

```text
${XDG_STATE_HOME:-$HOME/.local/state}/mikahayahi/backups/matugen.XXXXXXXX/
```

Paths inside the backup are relative to your home directory. The installer stops if an output is a symlink or a non-regular file. To keep customizations across theme changes, merge them into the [Matugen templates](../base/.config/matugen/templates/).

The installer initializes missing Kamimusubi settings, generates missing starter colors and enables Kamimusubi, wallpaper restore, cliphist, Fcitx5, hypridle and hyprpolkitagent for the next graphical session.

## Network and Bluetooth

A full install keeps the current network manager in place. It enables and starts NetworkManager only when it can verify the service state and finds no competing manager, global IP address or SSH session. A warning means [Wi-Fi controls may be unavailable](Troubleshooting.md#wi-fi-controls-are-unavailable) even if the machine has internet access.

When a Bluetooth adapter is present, the installer enables and starts BlueZ. Hyprland starts [Blueman's pairing agent](../base/.config/systemd/user/hyprland-session.target.d/blueman.conf) for passkey prompts. The installer respects masked services and includes `bluez-utils` for diagnostics.

## Firewall

A full installation enables UFW by default. Use `./install.sh --dry-run` to preview the changes.

The full install runs `ufw enable`, enables and starts `ufw.service`, then prints the active rules. It preserves existing policies and rules. **Review remote access before enabling UFW.** The installer adds no exceptions for SSH, Sunshine or other services. A new installation can block incoming connections.

The installer warns and skips UFW activation if it detects an SSH session, a masked UFW unit, or an active or enabled firewalld, nftables, iptables or ip6tables service. It also skips activation if it cannot inspect those services. `--packages-only` installs the package and leaves firewall settings unchanged.

On a machine that already has UFW installed, you can enable it separately from a local console. See [ArchWiki's UFW guide](https://wiki.archlinux.org/title/ufw).

```bash
sudo ufw enable
sudo systemctl enable --now ufw.service
sudo ufw status verbose
```

## TTY1 autologin

The full installer checks your UID with `getent passwd`. If the registered home matches `$HOME` and the login shell is `/bin/zsh` or `/usr/bin/zsh`, it packages the following file for your account.

```text
/etc/systemd/system/getty@tty1.service.d/autologin.conf
```

If either check fails, the package omits that file. To opt in later, set zsh as your login shell and rerun the full installer. If greetd owns TTY1, decide which login manager to use before switching. The getty setup requires `getty@tty1.service` enabled, `greetd.service` disabled and a systemd daemon reload after changing the configuration.

On TTY1, [the zsh login profile](../base/.config/zsh/.zprofile) starts Hyprland. The session immediately requests a screen lock. Verify that you can lock and unlock the session and that you have a working password login on TTY2. See [TTY1 recovery](Troubleshooting.md#tty1-skips-hyprland) if startup fails.

`--packages-only` preserves an existing, unmodified drop-in owned by `mikahayahi-system`. It stops before sudo if that managed file has been customized.

Continue with [desktop setup and the first session](Desktop.md).

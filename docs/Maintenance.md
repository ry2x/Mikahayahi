# Maintenance

[Home](../README.md) · [Installation](Installation.md) · [Commands](Commands.md) · [Troubleshooting](Troubleshooting.md)

## Package updates

Existing Stow links follow edits in the checkout. When a change adds new files, rerun the [full installer](../README.md#installation) to link them and apply the desktop setup. Preview the changes first.

After pulling CLI changes, use `mikahayahi pkg install cli`. The CLI also supports targeted builds and updates of the other local packages.

| Target | Packages |
| --- | --- |
| `cli` | `mikahayahi-cli` |
| `remote-desktop` | `mikahayahi-remote-desktop` |
| `system` | `mikahayahi-system`, which depends on the CLI for session locking |
| `all` or omitted | `remote-desktop` and `system` only |

> [!IMPORTANT]
> `all` excludes the CLI and Kamimusubi. Use the full installer to refresh the packaged Kamimusubi from its upstream repository. To test local shell changes, use [development mode](Commands.md#shell-and-session).
>
> `mikahayahi pkg install system` and `mikahayahi pkg install all` preserve an existing TTY1 autologin file owned by `mikahayahi-system` if it matches the template. A customized managed file stops the update. Use [the installer](Installation.md#tty1-autologin) to enable autologin on a new machine.
>
> The resulting package contains the login account name. Keep it on this machine. A build-only package omits autologin unless you set `MIKAHAYAHI_AUTOLOGIN_USER`. Installing that generic package with `pacman -U` can remove your existing autologin file.

| Action | Example | Effect |
| --- | --- | --- |
| `status` | `mikahayahi pkg status cli` | Check installed packages |
| `build` | `mikahayahi pkg build cli` | Build without installing |
| `install` | `mikahayahi pkg install remote-desktop` | Rebuild and install the target |
| `remove` | `mikahayahi pkg remove all` | Uninstall the selected packages |

Build and install use `MIKAHAYAHI_REPO` if set. Otherwise the CLI follows the Stow link at `${XDG_CONFIG_HOME:-$HOME/.config}/mikahayahi/repo.marker`. Status and removal work independently of the checkout.

## Maintenance timers

The system package installs [systemd units](../system/etc/systemd/system/). Review the corresponding services and their dependencies before enabling the timers you want. The available timers are `system-maintenance.timer`, `cachyos-mirrorlist.timer` and `rkhunter.timer`. Check the schedule with `systemctl list-timers --all`.

## Legacy cleanup

Run `mikahayahi cleanup-legacy` to preview files left by Ryprland. Add `--system` to include unmanaged system files. Review the [cleanup helper](../scripts/cleanup-ryprland-legacy.sh) and the preview before adding `--apply` to remove files.

## Repository layout

| Path | Responsibility |
| --- | --- |
| [install.sh](../install.sh) | Installer for Mikahayahi and Kamimusubi |
| [base](../base/) | Hyprland, Matugen, Kitty, zsh, systemd user units and theme hooks |
| [nvim-yazi](../nvim-yazi/) | Neovim and Yazi Stow package |
| [packaging/mikahayahi-cli](../packaging/mikahayahi-cli/) | CLI package, compatibility links, zsh completion and cleanup helper |
| [packaging/mikahayahi-remote-desktop](../packaging/mikahayahi-remote-desktop/) | Package for the Rust display and Sunshine controller |
| [packaging/mikahayahi-system](../packaging/mikahayahi-system/) | System package for getty and maintenance timers |
| [lib/mikahayahi-cli](../lib/mikahayahi-cli/) | Go CLI and session controls |
| [lib/mikahayahi-remote-desktop](../lib/mikahayahi-remote-desktop/) | Rust controller for the virtual display and Sunshine |
| [system](../system/) | Files installed by the system package |
| [scripts](../scripts/) | Maintenance helpers |

## Development checks

Follow the [Go CLI checks](../lib/mikahayahi-cli/README.md#development-checks) or [Rust controller checks](../lib/mikahayahi-remote-desktop/README.md#development-checks) from the repository root. The Python suite builds a temporary CLI with both compatibility links and uses test doubles for desktop operations.

After building the CLI package, run `packaging/mikahayahi-cli/src/mikahayahi --help` to test it without installing. The CLI passes its `mikahayahi-remote` path to the Rust controller through `REMOTE_DESKTOP_HOOK`. The optional nested remote desktop integration test looks up `mikahayahi-remote` on `PATH`. Prepend the package build's `src` directory to test that version.

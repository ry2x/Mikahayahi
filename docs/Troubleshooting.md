# Troubleshooting

[Home](../README.md) · [Installation](Installation.md) · [Desktop](Desktop.md) · [Maintenance](Maintenance.md)

## Stow reports conflicts

Run `./install.sh --dry-run` from the checkout and inspect the paths Stow reports. Back up your files and move conflicting files out of the way before retrying. If Stow is missing, the full installer installs it and checks again before linking dotfiles.

A Matugen output warning has a different cause. The installer can back up regular files but stops on symlinks or other file types. Inspect the destination before changing it. See [dotfiles and backups](Installation.md#dotfiles-and-backups).

## The installer cannot reach systemd

Check `systemctl --user show-environment >/dev/null` from your normal login session. Run the installer directly as that user. It invokes sudo where needed. If a user session is unavailable, `./install.sh --packages-only` skips desktop setup. Run the full installer from a working session later.

## TTY1 skips Hyprland

Use TTY2 through TTY6 for a normal password login. Check the launcher, the boot logs and the monitor settings before retrying.

```bash
command -v start-hyprland
journalctl -b -p warning
journalctl -b -1 -p warning
```

[The login profile](../base/.config/zsh/.zprofile) writes a startup flag before launching Hyprland. [The startup hook](../base/.config/hypr/modules/autostart.lua) clears it after 15 seconds if the compositor responds. A stale flag, a missing launcher or a flag write failure sends TTY1 to recovery. The recovery shell requires authentication with `vlock --current` from `kbd`. If authentication fails, the shell exits.

After correcting the startup problem, clear a stale flag from your own account before retrying TTY1.

```bash
rm -f -- "${XDG_STATE_HOME:-$HOME/.local/state}/mikahayahi/hypr-starting"
```

Startup, **Super + L** and hypridle use `mikahayahi lock`. If that command is missing, the configuration tries `kamimusubi lock`, then `hyprlock`. Once a locker starts, it handles its own timeout and fallback.

## The shell or wallpaper is missing

```bash
mikahayahi shell status
mikahayahi shell path
mikahayahi theme status
journalctl --user -b -u kamimusubi.service -u mikahayahi-wallpaper-restore.service
```

If the shell points to an old development checkout, `mikahayahi shell prod` switches back to the packaged version. For a missing wallpaper, check the [folder settings](Desktop.md#wallpapers-and-themes) and run `mikahayahi theme restore`. If the saved image was deleted, choose an existing image with `mikahayahi theme set /path/to/wallpaper.jpg`.

## Wi-Fi controls are unavailable

```bash
systemctl is-active NetworkManager.service systemd-networkd.service
nmcli device status
rfkill list
```

Kamimusubi's Wi-Fi controls require NetworkManager. Another manager can provide internet access while those controls remain unavailable. Check which manager owns each interface before changing services. Plan any migration at a local console to avoid interrupting SSH or Sunshine. A hardware block requires checking the device's wireless switch or firmware settings.

## Bluetooth pairing fails

```bash
systemctl status bluetooth.service
bluetoothctl list
systemctl --user status blueman-applet.service
```

Check for a controller first. If the installer found no Bluetooth adapter, it skipped BlueZ activation. If the controller is present but the passkey prompt is missing, check the Blueman user service inside the Hyprland session. [The session target](../base/.config/systemd/user/hyprland-session.target.d/blueman.conf) starts the applet. The polkit agent handles permission requests separately.

## Local displays stay in remote mode

Check `mikahayahi remote status`. Once the stream has ended, run `mikahayahi remote restore` to restore local displays or `mikahayahi remote stop` to stop Sunshine as well. Inspect `journalctl --user -b -u mikahayahi-sunshine.service` if the display layout still looks wrong.

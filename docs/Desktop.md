# Desktop

[Home](../README.md) · [Installation](Installation.md) · [Commands](Commands.md) · [Troubleshooting](Troubleshooting.md)

## Before starting Hyprland

The default layout assumes two specific displays and an RDNA4 setup. Review these files in your checkout before the first graphical login. Stow links them into your home directory, so edits there also change the checkout.

| Setting | File | What to check |
| --- | --- | --- |
| Display names | [constants.lua](../base/.config/hypr/modules/constants.lua) | `primaryMonitor` is `DP-1`, `secondaryMonitor` is `HDMI-A-1` |
| Display layout | [monitors.lua](../base/.config/hypr/modules/monitors.lua) | Resolution, refresh rate, position and scale. Reserve `RMT-1` for Sunshine. |
| GPU and cursor | [env.lua](../base/.config/hypr/modules/env.lua) | RDNA4 overrides (`AQ_MGPU_NO_EXPLICIT`, `HIP_VISIBLE_DEVICES`, `HSA_OVERRIDE_GFX_VERSION`) and the `M200` cursor |
| Keyboard | [devices.lua](../base/.config/hypr/modules/devices.lua) | Per-device US and Japanese layout overrides |

## First session

If [TTY1 autologin](Installation.md#tty1-autologin) is configured, Hyprland starts and requests a screen lock. Otherwise, run `start-hyprland` from a TTY or use your session launcher.

After unlocking, press **Super + Return** to open Kitty. Check the shell and wallpaper with `mikahayahi shell status` and `mikahayahi theme status`. Test **Super + L** while you have access to a second TTY.

## Shortcuts

Mikahayahi defines these Hyprland shortcuts in [applications.lua](../base/.config/hypr/modules/keybinds/applications.lua) and [power.lua](../base/.config/hypr/modules/keybinds/power.lua). The default modifier is Super, set by `M.mod` in [constants.lua](../base/.config/hypr/modules/constants.lua).

### Kamimusubi

| Shortcut | Action |
| --- | --- |
| Super + R | Toggle the application launcher |
| Super + Shift + N | Toggle Control Center |
| Super + N | Toggle Notification Center |
| Super + V | Toggle clipboard history |
| Super + Semicolon | Toggle the emoji picker |
| Super + Q | Toggle the wallpaper selector |
| Super + X | Toggle the power menu |
| Super + L | Lock the session |
| Super + Alt + B | Reload Kamimusubi settings and theme |
| Super + Shift + B | Restart Kamimusubi |

### Applications and themes

| Shortcut | Action |
| --- | --- |
| Super + Return | Open Kitty |
| Super + E | Open Thunar |
| Super + Shift + E | Open Yazi |
| Super + W | Open the default browser |
| Super + Shift + Q | Pick a random wallpaper |
| Super + Shift + T | Regenerate theme colors |

See [all keybindings](../base/.config/hypr/modules/keybinds/). Split-monitor workspaces are [bundled](../base/.config/hypr/plugins/split-monitor-workspaces/). The optional scroll workspace overview uses `hyprland-scroll-overview` via `hyprpm`.

## Personal settings

Kamimusubi reads `~/.config/kamimusubi/config.json`, which stays outside Stow. Edit `weather.location`, `wallpaper.directory` and `externalApps` there. Set `KAMIMUSUBI_CONFIG` before starting Hyprland to use another file.

- Place an image or symlink at `~/.face` for Control Center and the lock screens.
- For external monitor brightness through `ddcutil`, grant your account access with `sudo usermod -aG i2c "$USER"`, then log out and back in.

## Wallpapers and themes

The [restore service](../base/.config/systemd/user/mikahayahi-wallpaper-restore.service) runs `mikahayahi theme restore` at login. The first session works offline.

| Wallpaper source | First session |
| --- | --- |
| Configured folder with images | Pick a random image |
| Default `~/Pictures/Wallpapers` missing or empty | Copy a bundled Hyprland wallpaper into it |
| Custom folder empty or unavailable | Use a bundled image directly and leave the custom folder untouched |

Later sessions restore your saved wallpaper. To force a folder and disable folder selection, set `MIKAHAYAHI_WALLPAPER_DIR` before starting Hyprland. It takes precedence over `wallpaper.directory`.

With the updated Kamimusubi selector and `mikahayahi-cli` 0.3.0 or later, press **Super + Q** and choose **Add** to copy an image or video, link a file or Wallpaper Engine project, or fetch a [Workshop item](Commands.md#workshop-downloads). Adding an item highlights it in the selector. Press **Enter** to apply it. The random wallpaper shortcut still selects images only.

The [wallpaper CLI](Commands.md#wallpapers-and-themes) uses `skwd-paper-v2` for playback, with `awww` as an optional fallback for still images. If a video or project is unavailable at login, Mikahayahi tries to show its saved still frame and keeps the selection for the next session.

Matugen generates a dark palette from the image or saved frame using `-m dark --source-color-index 0`. [Theme hooks](../base/.config/mikahayahi/theme-hooks.d/) run afterward, including the ImageMagick hook that creates `launcher_bg.png` with a diagonal cut.

If you selected Drawing during installation, run `mikahayahi theme bake-drawing` after choosing a wallpaper folder. See [theme commands](Commands.md#wallpapers-and-themes) for cache options.

## Wi-Fi and Bluetooth

Open Control Center with **Super + Shift + N**. Wi-Fi uses NetworkManager. Use advanced settings for enterprise connections. Bluetooth uses BlueZ, with Blueman handling passkey confirmation.

When multiple adapters are present, choose one on the corresponding page. Wi-Fi power applies to all radios managed by NetworkManager. Bluetooth power and device lists follow the selected adapter. See [connectivity diagnostics](Troubleshooting.md#wi-fi-controls-are-unavailable) if controls are unavailable.

## Remote desktop

[Hyprland startup](../base/.config/hypr/modules/autostart.lua) starts the Sunshine controller in standby. Connecting a remote session activates the virtual display `RMT-1` and notifies Kamimusubi over IPC. The controller also handles hypridle hooks during streaming.

Run `mikahayahi remote status` to check whether Sunshine is waiting or streaming. See [remote commands](Commands.md#remote-desktop) to restore local displays or stop the service.

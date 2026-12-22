#!/bin/sh

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Export session environment and start systemd user services
# (mikahayahi-wallpaper-restore, cliphist, fcitx5, hypridle, kamimusubi, polkit, sunshine).
set -eu

# SSH agent (keys are unlocked lazily through a GCR prompt)
systemctl --user start gcr-ssh-agent.socket || true

dbus-update-activation-environment --systemd \
    WAYLAND_DISPLAY \
    HYPRLAND_INSTANCE_SIGNATURE \
    XDG_CURRENT_DESKTOP \
    XDG_SESSION_DESKTOP \
    XDG_SESSION_TYPE \
    SSH_AUTH_SOCK \
    INPUT_METHOD \
    QT_IM_MODULE \
    XMODIFIERS \
    SDL_IM_MODULE \
    GLFW_IM_MODULE \
    QT_QPA_PLATFORM \
    QT_QPA_PLATFORMTHEME \
    KAMIMUSUBI_CONFIG \
    MIKAHAYAHI_WALLPAPER_DIR

systemctl --user start hyprland-session.target
exec mikahayahi remote start

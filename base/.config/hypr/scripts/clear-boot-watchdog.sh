#!/bin/sh

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Clear TTY1 boot watchdog flag once Hyprland stays alive and responsive for 15 seconds.
set -eu

sleep 15
[ -n "${HYPRLAND_INSTANCE_SIGNATURE:-}" ] || exit 0
hyprctl version >/dev/null 2>&1 || exit 0

state_dir="${XDG_STATE_HOME:-${HOME:+$HOME/.local/state}}"
[ -n "$state_dir" ] || exit 0
rm -f "$state_dir/mikahayahi/hypr-starting"

#!/usr/bin/env bash

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

set -euo pipefail

SUNSHINE_SERVICE="mikahayahi-sunshine.service"
SCRIPT_DIR="$(dirname -- "$(readlink -f -- "${BASH_SOURCE[0]}")")"
DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
LEGACY_CONTROLLER="$DATA_HOME/ryprland-remote-desktop/ryprland-remote-desktop"

if [[ -n "${REMOTE_DESKTOP_BIN:-}" ]]; then
    CONTROLLER="$REMOTE_DESKTOP_BIN"
elif command -v mikahayahi-remote-desktop >/dev/null 2>&1; then
    CONTROLLER="$(command -v mikahayahi-remote-desktop)"
else
    CONTROLLER="$LEGACY_CONTROLLER"
fi

export REMOTE_DESKTOP_HOOK="$SCRIPT_DIR/remote-desktop.sh"

notify_kamimusubi_remote() {
    local action="$1"
    if command -v mikahayahi >/dev/null 2>&1; then
        mikahayahi ipc remote "$action" >/dev/null 2>&1 || true
    elif [[ -x "$SCRIPT_DIR/mikahayahi" ]]; then
        "$SCRIPT_DIR/mikahayahi" ipc remote "$action" >/dev/null 2>&1 || true
    fi
}

help() {
    cat <<'EOF'
Usage: remote-desktop.sh [options]

Options:
  -h, --help     Show this help message
  -s, --start    Start Sunshine in standby mode
  -t, --stop     Stop Sunshine and restore local displays
  --status       Show standby/streaming state
  --restore      Restore local displays without stopping Sunshine

  Internal hook options:
  --prepare, --serve, --enter, --release, --sync, --wake,
  --idle-off, --idle-dim, --idle-brightness, --idle-suspend, --remove-output
EOF
}

require_controller() {
    if [[ ! -x "$CONTROLLER" ]]; then
        echo "Remote desktop controller is unavailable. Run: mikahayahi pkg install remote-desktop" >&2
        exit 1
    fi
}

case "${1:-}" in
    -h|--help)
        help
        ;;
    -s|--start)
        systemctl --user import-environment WAYLAND_DISPLAY HYPRLAND_INSTANCE_SIGNATURE XDG_CURRENT_DESKTOP
        systemctl --user start "$SUNSHINE_SERVICE"
        echo "Remote desktop is ready in standby mode."
        ;;
    -t|--stop)
        systemctl --user stop "$SUNSHINE_SERVICE" || true
        notify_kamimusubi_remote release
        require_controller
        "$CONTROLLER" --restore
        "$CONTROLLER" --remove-output
        echo "Remote desktop stopped; local displays restored."
        ;;
    --enter)
        require_controller
        "$CONTROLLER" --enter
        notify_kamimusubi_remote enter
        ;;
    --release|--restore)
        require_controller
        notify_kamimusubi_remote release
        exec "$CONTROLLER" "$1"
        ;;
    --wake|--idle-off|--idle-dim|--idle-brightness|--idle-suspend)
        if [[ -x "$CONTROLLER" ]]; then
            exec "$CONTROLLER" "$1"
        fi
        # Do not apply local idle policy if the controller disappeared during a stream.
        if [[ -n "${XDG_RUNTIME_DIR:-}" && -n "${HYPRLAND_INSTANCE_SIGNATURE:-}" &&
              -e "$XDG_RUNTIME_DIR/mikahayahi-remote-desktop-$HYPRLAND_INSTANCE_SIGNATURE/state.json" ]]; then
            require_controller
        fi
        case "$1" in
            --idle-dim) exec mikahayahi ipc brightness dim ;;
            --idle-brightness) exec mikahayahi ipc brightness restore ;;
            --idle-suspend) exec "$HOME/.config/hypr/scripts/suspend.sh" ;;
            --wake|--idle-off)
                action=disable
                if [[ "$1" == --wake ]]; then action=enable; fi
                result="$(hyprctl eval "hl.dispatch(hl.dsp.dpms({ action = '$action' }))")"
                if [[ "$result" != ok ]]; then
                    printf 'Hyprland DPMS failed: %s\n' "$result" >&2
                    exit 1
                fi
                ;;
        esac
        ;;
    --prepare|--serve|--sync|--status|--remove-output)
        require_controller
        exec "$CONTROLLER" "$1"
        ;;
    *)
        help >&2
        exit 1
        ;;
esac

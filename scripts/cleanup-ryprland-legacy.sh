#!/usr/bin/env bash

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Inspect or remove legacy non-Stow files installed by Ryprland-dot (v1).
# Defaults to dry-run mode; pass --apply to actually delete files.

set -euo pipefail

apply=false
include_system=false

usage() {
    cat <<'EOF'
Usage: cleanup-ryprland-legacy.sh [--apply] [--system]

Options:
  --apply    Actually delete listed legacy files (default: dry-run preview)
  --system   Also include root-owned /etc and /usr/bin files from Ryprland setup-system.sh
             (run this before `mikahayahi pkg install system` so pacman owns them cleanly)
EOF
}

for arg in "$@"; do
    case "$arg" in
        --apply) apply=true ;;
        --system) include_system=true ;;
        -h|--help) usage; exit 0 ;;
        *) printf 'Unknown option: %s\n' "$arg" >&2; usage >&2; exit 1 ;;
    esac
done

USER_LEGACY=(
    "$HOME/.local/bin/rystal-shell"
    "$HOME/.local/share/ryprland-remote-desktop"
    "$HOME/.cache/rystal-shell"
    "$HOME/.local/state/rystal-shell"
)

SYSTEM_LEGACY=(
    "/usr/bin/ryprland-greeter"
    "/usr/bin/ryprland-login-stream"
    "/usr/bin/system-maintenance.sh"
    "/usr/bin/update-cachyos-mirrors.sh"
    "/etc/udev/rules.d/70-ryprland-login.rules"
    "/etc/systemd/system/hyprland-session.target"
    "/etc/systemd/system/system-maintenance.service"
    "/etc/systemd/system/system-maintenance.timer"
    "/etc/systemd/system/cachyos-mirrorlist.service"
    "/etc/systemd/system/cachyos-mirrorlist.timer"
    "/etc/systemd/system/rkhunter.service"
    "/etc/systemd/system/rkhunter.timer"
    "/etc/greetd/config.remote-login.toml"
    "/etc/greetd/hyprland.lua"
    "/etc/greetd/sunshine.conf"
    "/etc/greetd/sunshine-apps.json"
    "/usr/share/backgrounds/greeter.png"
)

is_pacman_owned() {
    pacman -Qo "$1" >/dev/null 2>&1
}

remove_path() {
    local target="$1"
    local need_sudo="$2"

    if [[ ! -e "$target" && ! -L "$target" ]]; then
        return 0
    fi
    if [[ "$need_sudo" == "1" ]] && is_pacman_owned "$target"; then
        printf '[skip: owned by pacman] %s\n' "$target"
        return 0
    fi

    if "$apply"; then
        printf '[remove] %s\n' "$target"
        if [[ "$need_sudo" == "1" ]]; then
            sudo rm -rf -- "$target"
        else
            rm -rf -- "$target"
        fi
    else
        printf '[would remove] %s\n' "$target"
    fi
}

printf '=== User-level legacy files ===\n'
for p in "${USER_LEGACY[@]}"; do
    remove_path "$p" 0
done

if "$include_system"; then
    printf '\n=== System-level legacy files (untracked by pacman) ===\n'
    for p in "${SYSTEM_LEGACY[@]}"; do
        remove_path "$p" 1
    done
    if "$apply"; then
        sudo systemctl daemon-reload
        sudo udevadm control --reload-rules
    fi
fi

if ! "$apply"; then
    printf '\nDry-run only. Re-run with --apply (and optionally --system) to remove.\n'
fi

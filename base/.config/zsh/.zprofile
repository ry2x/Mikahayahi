# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Start the graphical session only on TTY1, guarded by a persistent watchdog flag.
if [[ -z ${DISPLAY:-} && -z ${WAYLAND_DISPLAY:-} && "${XDG_VTNR:-}" == "1" ]]; then
    _state_dir="${XDG_STATE_HOME:-$HOME/.local/state}/mikahayahi"
    _boot_flag="${_state_dir}/hypr-starting"

    if (( ! $+commands[start-hyprland] )); then
        print -u2 "[mikahayahi] start-hyprland is unavailable."
    elif [[ -e "$_boot_flag" ]]; then
        print -u2 ""
        print -u2 "[mikahayahi] Previous Hyprland startup did not complete cleanly (flag exists: $_boot_flag)."
        print -u2 "[mikahayahi] Autostart skipped for recovery."
        print -u2 "  Check logs : journalctl -b -1 -p err..warning"
        print -u2 "  Reset flag : rm -f '$_boot_flag'"
        print -u2 ""
    elif mkdir -p "$_state_dir" && date -Iseconds > "$_boot_flag"; then
        sync "$_boot_flag" 2>/dev/null || true
        exec start-hyprland
    else
        print -u2 ""
        print -u2 "[mikahayahi] Failed to write boot watchdog flag: $_boot_flag."
        print -u2 "[mikahayahi] Autostart skipped for recovery."
        print -u2 ""
    fi

    unset _state_dir _boot_flag
    # Only recovery reaches this point. Never leave an autologged-in shell
    # behind if console authentication is unavailable or interrupted.
    print -u2 "[mikahayahi] Authenticate to enter the recovery shell, or use TTY2."
    vlock --current || exit 1
fi

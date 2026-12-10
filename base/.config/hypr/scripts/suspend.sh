#!/usr/bin/env bash
# ┏┓┳┳┏┓┏┓┏┓┳┓┳┓
# ┗┓┃┃┗┓┃┃┣ ┃┃┃┃
# ┗┛┗┛┗┛┣┛┗┛┛┗┻┛

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

caffeine_state=""
if command -v mikahayahi >/dev/null 2>&1; then
    caffeine_state="$(mikahayahi ipc caffeine status 2>/dev/null || true)"
fi
if [[ -z "$caffeine_state" && -s "${XDG_RUNTIME_DIR:-/tmp}/kamimusubi/caffeine-mode" ]]; then
    caffeine_state="$(tr -d '[:space:]' < "${XDG_RUNTIME_DIR:-/tmp}/kamimusubi/caffeine-mode" 2>/dev/null || true)"
fi
if [[ "$caffeine_state" == "active" || "$caffeine_state" == "remote" ]]; then
    notify-send -a "Mikahayahi" -i system-suspend "Suspend prevented" \
        "Caffeine ($caffeine_state) is active in Kamimusubi." || true
    exit 0
fi

notify-send -a "Mikahayahi" -i system-suspend "Suspending" \
    "Requesting system suspend." || true
systemctl suspend
suspend_status=$?
if (( suspend_status != 0 )); then
    notify-send -a "Mikahayahi" -i system-suspend -u critical "Suspend failed" \
        "systemctl suspend failed (exit code: $suspend_status)." || true
fi
exit "$suspend_status"

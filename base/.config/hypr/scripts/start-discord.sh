#!/bin/sh

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Launch Discord minimized to tray when installed.
discord_bin=$(command -v discord 2>/dev/null) || exit 0

# Oncord's `discord` wrapper invokes `oncord --discord`, which strips non-URL
# flags like `--start-minimized`. Calling `oncord` directly forwards flags to Phoenix.
if command -v oncord >/dev/null 2>&1; then
    use_oncord=0
    i=0
    while [ "$i" -lt 5 ] && IFS= read -r line; do
        case "$line" in
            "# oncord-launcher:"*)
                use_oncord=1
                break
                ;;
        esac
        i=$((i + 1))
    done < "$discord_bin"
    if [ "$use_oncord" -eq 1 ]; then
        exec oncord --start-minimized
    fi
fi

exec "$discord_bin" --start-minimized

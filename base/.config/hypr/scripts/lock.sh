#!/bin/sh

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# During a Stow upgrade the old CLI may be gone before pacman installs it.
# Choose the locker once. A timeout from a running locker must not launch another.
if command -v mikahayahi >/dev/null 2>&1; then
    exec mikahayahi lock
fi
if command -v kamimusubi >/dev/null 2>&1; then
    exec kamimusubi lock
fi

# Fallback to hyprlock if kamimusubi is not available
exec hyprlock

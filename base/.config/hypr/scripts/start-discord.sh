#!/bin/sh

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Launch Discord minimized to tray when installed.
command -v discord >/dev/null 2>&1 || exit 0
exec discord --start-minimized

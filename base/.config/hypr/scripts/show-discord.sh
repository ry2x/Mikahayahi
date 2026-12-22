#!/bin/sh

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

# Oncord's discord wrapper exits without restoring a running Phoenix window.
tray=$(busctl --user --acquired --full --no-legend --no-pager list |
    awk '$1 ~ /^org\.kde\.StatusNotifierItem-/ && $3 == "discord-phoenix" { print $1; exit }')

if [ -n "$tray" ] && busctl --user --timeout=1s call "$tray" /StatusNotifierItem \
    org.kde.StatusNotifierItem Activate ii 0 0; then
    exit 0
fi

exec mikahayahi launch discord discord

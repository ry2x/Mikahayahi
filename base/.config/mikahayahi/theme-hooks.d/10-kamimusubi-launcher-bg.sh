#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

set -euo pipefail

wallpaper="${THEME_WALLPAPER:-}"
if [[ -z "$wallpaper" && -L "$HOME/.local/share/bg" ]]; then
    wallpaper="$(readlink -f -- "$HOME/.local/share/bg")"
fi

[[ -n "$wallpaper" && -f "$wallpaper" ]] || exit 0
command -v magick >/dev/null 2>&1 || exit 0

cache_dir="${XDG_CACHE_HOME:-$HOME/.cache}/kamimusubi"
dest="$cache_dir/launcher_bg.png"
mkdir -p "$cache_dir"

tmp="$(mktemp "$cache_dir/.launcher_bg.XXXXXX.png")"
trap 'rm -f "$tmp"' EXIT

# Penpot 08 / Application Launcher: 544x544 square artwork with diagonal translucent + transparent right cut
magick "${wallpaper}[0]" -strip \
    -thumbnail 544x544^ -gravity center -extent 544x544 \
    \( +clone -fill white -colorize 100 \
       -fill 'gray(30%)' -draw 'polygon 435,544 544,544 544,0 490,0' \
       -fill black -draw 'polygon 544,544 544,0 490,544' \) \
    -alpha off -compose CopyOpacity -composite \
    "png:$tmp"

mv -f "$tmp" "$dest"
trap - EXIT

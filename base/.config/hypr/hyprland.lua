-- ┓┏┓┏┏┓┳┓┓ ┏┓┳┓┳┓  ┏┓┏┓┳┓┏┓┳┏┓
-- ┣┫┗┫┃┃┣┫┃ ┣┫┃┃┃┃  ┃ ┃┃┃┃┣ ┃┃┓
-- ┛┗┗┛┣┛┛┗┗┛┛┗┛┗┻┛  ┗┛┗┛┛┗┻ ┻┗┛

-- SPDX-FileCopyrightText: 2026 Ry2X
-- SPDX-License-Identifier: GPL-3.0-or-later

package.path = package.path .. ";./?.lua;./?/init.lua"

-- environment variables
require("modules.env")

-- autostart
require("modules.autostart")

-- inputs (keyboard, mouse, touch)
require("modules.inputs")

-- devices (config per device)
require("modules.devices")

-- monitors
require("modules.monitors")

-- settings (misc, layouts, xwayland)
require("modules.settings")

-- workspaces (split-monitor-workspaces & per-workspace layout state)
require("modules.workspace")

-- decorations (gaps, borders, blur, shadows, tearing)
require("modules.decorations")

-- animations
require("modules.animations")

-- window & layer rules
require("modules.window")

-- keybinds
require("modules.keybinds")

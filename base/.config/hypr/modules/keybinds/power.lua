-- Keybinds for power management and system actions
local P = require("modules.constants")
local mod = P.mod

hl.bind(mod .. " + X", hl.dsp.exec_cmd("mikahayahi ipc panel toggle power"), { description = "⏻ PowerMenu" })
hl.bind(mod .. " + L", hl.dsp.exec_cmd("mikahayahi lock"), { description = " Lock screen" })
hl.bind("CTRL + ALT + Delete", hl.dsp.exit(), { description = "⏻ Exit Hyprland" })
hl.bind(mod .. " + CTRL + Escape", hl.dsp.exec_cmd("remote-desktop.sh --stop"),
    { description = "Stop remote desktop and restore local displays" })

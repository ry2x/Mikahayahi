-- Keybinds for power management and system actions
local cfg = require("modules.keybinds.config")
local paths = require("lib.paths")
local mod = cfg.mod

hl.bind(mod .. " + X", hl.dsp.exec_cmd("mikahayahi ipc panel toggle power"), { description = "⏻ PowerMenu" })
hl.bind(mod .. " + L", hl.dsp.exec_cmd(paths.script("lock.sh")), { description = " Lock screen" })
hl.bind("CTRL + ALT + Delete", hl.dsp.exit(), { description = "⏻ Exit Hyprland" })
hl.bind(mod .. " + CTRL + Escape", hl.dsp.exec_cmd("mikahayahi remote stop"),
    { description = "Stop remote desktop and restore local displays" })

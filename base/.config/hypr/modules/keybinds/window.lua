-- Keybinds for window management
local P = require("modules.constants")
local F = require("modules.utils")
local mod = P.mod

-- drag & resize window
hl.bind(mod .. " + mouse:272", hl.dsp.window.drag(), { mouse = true, description = "Drag window" })
hl.bind(mod .. " + mouse:273", hl.dsp.window.resize(), { mouse = true, description = "Resize window" })

-- move and focus windows
local directions = {
    { "Left",  "l" },
    { "Right", "r" },
    { "Up",    "u" },
    { "Down",  "d" },
}

for _, dir in ipairs(directions) do
    hl.bind(mod .. " + SHIFT + " .. dir[1], hl.dsp.window.move({ direction = dir[2] }),
        { description = "Move window " .. dir[1] })
    hl.bind(mod .. " + " .. dir[1], hl.dsp.focus({ direction = dir[2] }),
        { description = "Move focus " .. dir[1] })
end

hl.bind(mod .. " + mouse_down", hl.dsp.focus({ direction = "left" }), { description = "Focus window left" })
hl.bind(mod .. " + mouse_up", hl.dsp.focus({ direction = "right" }), { description = "Focus window right" })

-- swap columns
hl.bind(mod .. " + MOD3 + Left", hl.dsp.window.swap({ direction = "l" }), { description = "Swap column left" })
hl.bind(mod .. " + MOD3 + Right", hl.dsp.window.swap({ direction = "r" }), { description = "Swap column right" })

-- cycle & close windows
hl.bind(mod .. " + TAB", hl.dsp.window.cycle_next(), { description = "Cycle windows" })
hl.bind(mod .. " + C", hl.dsp.window.close(), { description = "Kill window" })
hl.bind(mod .. " + SHIFT + C", F.killActiveProcess, { description = "Kill active window process" })

-- toggle fullscreen & floating
hl.bind(mod .. " + F", hl.dsp.window.fullscreen({ action = "toggle" }), { description = "Toggle fullscreen" })
hl.bind(mod .. " + SHIFT + F", hl.dsp.window.float(), { description = "Toggle floating" })

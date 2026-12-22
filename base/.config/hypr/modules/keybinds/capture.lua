-- Keybinds for screen capture and recording
local cfg = require("modules.keybinds.config")
local mod = cfg.mod

local captures = {
    -- screenshot
    { mod .. " + S",         "hyprcrop monitor",            "Capture screen" },
    { mod .. " + SHIFT + S", "hyprcrop freeze",             "Clipping screen" },
    { "Print",               "hyprcrop all",                "Capture area" },

    -- record screen (uses Kamimusubi config.json audio preference)
    { mod .. " + ALT + R",   "mikahayahi ipc record toggle", "Record region" },
}

for _, capture in ipairs(captures) do
    hl.bind(capture[1], hl.dsp.exec_cmd(capture[2]), { description = capture[3] })
end

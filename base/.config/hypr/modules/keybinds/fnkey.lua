-- Keybinds for function keys, media control, and brightness
local cfg = require("modules.keybinds.config")
local notify = require("lib.notify")
local mod = cfg.mod

local fn_binds = {
    -- Volume, mic, brightness
    { "XF86AudioRaiseVolume",  "mikahayahi ipc audio up",                          "Volume Up" },
    { "XF86AudioLowerVolume",  "mikahayahi ipc audio down",                        "Volume Down" },
    { "XF86AudioMute",         "mikahayahi ipc audio mute",                        "Volume Mute" },
    { "XF86AudioMicMute",      "mikahayahi ipc audio micMute",                     "Mic Mute" },
    { "ALT + M",               "wpctl set-volume -l 1 @DEFAULT_AUDIO_SOURCE@ 5%+", "Mic Volume Up" },
    { "ALT + SHIFT + M",       "wpctl set-volume @DEFAULT_AUDIO_SOURCE@ 5%-",      "Mic Volume Down" },
    { "XF86MonBrightnessUp",   "mikahayahi ipc brightness up",                     "Brightness Up" },
    { "XF86MonBrightnessDown", "mikahayahi ipc brightness down",                   "Brightness Down" },

    -- Media control
    { "XF86AudioNext",         "playerctl next",                                   "Play next" },
    { "XF86AudioPause",        "playerctl play-pause",                             "Play/Pause" },
    { "XF86AudioPlay",         "playerctl play-pause",                             "Play/Pause" },
    { "XF86AudioPrev",         "playerctl previous",                               "Play previous" },
}

for _, bind in ipairs(fn_binds) do
    hl.bind(bind[1], hl.dsp.exec_cmd(bind[2]), { description = bind[3] })
end

-- Function submap for keyboards without dedicated media/brightness keys
hl.bind(mod .. " + F1",
    function()
        hl.dispatch(hl.dsp.submap("fnlayer"))
        notify("fn_on.png", "Function Layer ON", "ESC to exit")
    end,
    { description = "Function Layer" }
)

local function_binds = {
    -- brightness
    { "F1",  "mikahayahi ipc brightness down", "Brightness Down" },
    { "F2",  "mikahayahi ipc brightness up",   "Brightness Up" },

    -- playerctl
    { "F7",  "playerctl previous",             "Play previous" },
    { "F8",  "playerctl play-pause",           "Play/Pause" },
    { "F9",  "playerctl next",                 "Play next" },

    -- volume
    { "F10", "mikahayahi ipc audio mute",      "Volume Mute" },
    { "F11", "mikahayahi ipc audio down",      "Volume Down" },
    { "F12", "mikahayahi ipc audio up",        "Volume Up" },
}

hl.define_submap("fnlayer",
    function()
        for _, bind in ipairs(function_binds) do
            hl.bind(bind[1], hl.dsp.exec_cmd(bind[2]), { description = bind[3] })
        end
        hl.bind("escape",
            function()
                hl.dispatch(hl.dsp.submap("reset"))
                notify("fn_off.png", "Function Layer OFF", "")
            end,
            { description = "Back to Default Layer" }
        )
    end
)

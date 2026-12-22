-- Keybinds for applications and Kamimusubi shell overlays
local cfg = require("modules.keybinds.config")
local tray = require("lib.tray")

local ApplicationBinds = {
    -- Applications
    { "Return",         "mikahayahi launch kitty kitty",                                                    " Kitty" },
    { "SHIFT + Return", "mikahayahi launch kitty kitty --title TempTerminal",                               " TempTerminal" },
    { "CTRL + Return",  'mikahayahi launch kitty kitty --config "${XDG_CONFIG_HOME:-$HOME/.config}/kitty/dev.conf"', " Dev Terminal" },
    { "E",              "mikahayahi launch thunar thunar",                                                  " FileManager" },
    { "SHIFT + E",      "mikahayahi launch yazi kitty --title \"yazi\" -e yazi",                            " TUIFileManager" },
    { "W",              "mikahayahi launch --browser",                                                      " Browser" },
    { "SHIFT + V",      "pkill -x pavucontrol || mikahayahi launch org.pulseaudio.pavucontrol pavucontrol", " VolumeControl" },
    { "SHIFT + U",      "kitty --title PacUpdate par_tui",                                                  "󰏔 UpdatePackages" },
    { "D",              function() tray.toggleApp("discord") end,                                           " Discord" },
    { "A",              function() tray.toggleApp(cfg.player) end,                                          " Music" },

    -- Kamimusubi Overlays
    { "R",              "mikahayahi ipc panel toggle launcher",                                             "󱓞 Launcher" },
    { "V",              "mikahayahi ipc panel toggle clipboard",                                            " ClipBoard" },
    { "N",              "mikahayahi ipc panel toggle notifications",                                        "󰂞 Notification" },
    { "SHIFT + N",      "mikahayahi ipc panel toggle control-center",                                       "󰒓 ControlCenter" },
    { "Q",              "mikahayahi ipc panel toggle wallpaper",                                            "󰸉 WallpaperSelector" },
    { "Semicolon",      "mikahayahi ipc panel toggle emoji",                                                "󰞅 Emoji" },

    -- Shell & Theme
    { "SHIFT + B",      "mikahayahi shell restart",                                                         "Restart Kamimusubi" },
    { "ALT + B",        "mikahayahi ipc shell reload",                                                      "Reload Kamimusubi Theme" },
    { "SHIFT + Q",      "mikahayahi theme random",                                                          "RandomWallpaper" },
    { "SHIFT + T",      "mikahayahi theme refresh",                                                         "RefreshTheme" },
}

for _, bind in ipairs(ApplicationBinds) do
    local key_combination = cfg.mod .. " + " .. bind[1]
    local action = bind[2]
    local opts = { description = bind[3] }

    if type(action) == "string" then
        hl.bind(key_combination, hl.dsp.exec_cmd(action), opts)
    elseif type(action) == "function" then
        hl.bind(key_combination, action, opts)
    end
end

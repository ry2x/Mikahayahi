-- Keybinds for applications and Kamimusubi shell overlays
local P = require("modules.constants")
local F = require("modules.utils")

local ApplicationBinds = {
    -- Applications
    { "Return",         "mikahayahi launch kitty " .. P.terminal,                              " Kitty" },
    { "SHIFT + Return", "mikahayahi launch kitty " .. P.terminal_tmp,                          " TempTerminal" },
    { "CTRL + Return",  "mikahayahi launch kitty " .. P.terminal_dev,                          " Dev Terminal" },
    { "E",              "mikahayahi launch thunar " .. P.fileManager,                          " FileManager" },
    { "SHIFT + E",      "mikahayahi launch yazi kitty --title \"yazi\" -e yazi",               " TUIFileManager" },
    { "W",              P.browser,                                                             " Browser" },
    { "SHIFT + V",      "pkill -x pavucontrol || mikahayahi launch org.pulseaudio.pavucontrol pavucontrol", " VolumeControl" },
    { "SHIFT + U",      P.updater,                                                             "󰏔 UpdatePackages" },
    { "D",              function() F.toggleTrayApp("discord") end,                             " Discord" },
    { "A",              function() F.toggleTrayApp(P.player) end,                              " Music" },

    -- Kamimusubi Overlays
    { "R",              "mikahayahi ipc panel toggle launcher",                                "󱓞 Launcher" },
    { "V",              "mikahayahi ipc panel toggle clipboard",                               " ClipBoard" },
    { "N",              "mikahayahi ipc panel toggle notifications",                           "󰂞 Notification" },
    { "SHIFT + N",      "mikahayahi ipc panel toggle control-center",                          "󰒓 ControlCenter" },
    { "Q",              "mikahayahi ipc panel toggle wallpaper",                               "󰸉 WallpaperSelector" },
    { "Semicolon",      "mikahayahi ipc panel toggle emoji",                                   "󰞅 Emoji" },

    -- Shell & Theme
    { "SHIFT + B",      "mikahayahi shell restart",                                            "Restart Kamimusubi" },
    { "ALT + B",        "mikahayahi ipc shell reload",                                         "Reload Kamimusubi Theme" },
    { "SHIFT + Q",      "mikahayahi-theme random",                                             "RandomWallpaper" },
    { "SHIFT + T",      "mikahayahi-theme refresh",                                            "RefreshTheme" },
}

for _, bind in ipairs(ApplicationBinds) do
    local key_combination = P.mod .. " + " .. bind[1]
    local action = bind[2]
    local opts = { description = bind[3] }

    if type(action) == "string" then
        hl.bind(key_combination, hl.dsp.exec_cmd(action), opts)
    elseif type(action) == "function" then
        hl.bind(key_combination, action, opts)
    end
end

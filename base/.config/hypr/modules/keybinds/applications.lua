-- Keybinds for applications and Kamimusubi shell overlays
local P = require("modules.constants")
local F = require("modules.utils")
local toggleWindowTray = F.toggleWindowTray
local getRofiScript = F.getRofiScript

local ApplicationBinds = {
    -- Applications
    { "Return", P.terminal, " Kitty" },
    { "SHIFT + Return", P.terminal_tmp, " TempTerminal" },
    { "CTRL + Return", P.terminal_dev, " Dev Terminal" },
    { "E", P.fileManager, " FileManager" },
    { "SHIFT + E", "kitty --title \"yazi\" -e yazi", " TUIFileManager" },
    { "W", P.browser, " Browser" },
    { "SHIFT + V", "pkill pavucontrol || pavucontrol", " VolumeControl" },
    { "SHIFT + U", P.updater, "󰏔 UpdatePackages" },
    { "D", function() toggleWindowTray("vesktop", "", "vesktop") end, " Discord" },
    { "A",
        function()
            toggleWindowTray(P.player, "", P.player)
        end,
        " Music"
    },

    -- Kamimusubi Overlays
    { "R", "mikahayahi ipc panel toggle launcher", "󱓞 Launcher" },
    { "V", "mikahayahi ipc panel toggle clipboard", " ClipBoard" },
    { "N", "mikahayahi ipc panel toggle notifications", "󰂞 Notification" },
    { "SHIFT + N", "mikahayahi ipc panel toggle control-center", "󰒓 ControlCenter" },
    { "Q", "mikahayahi ipc panel toggle wallpaper", "󰸉 WallpaperSelector" },

    -- Auxiliary pickers
    { "Semicolon", getRofiScript("emoji-select.sh"), "󰞅 Emoji" },
    { "SHIFT + W", getRofiScript("web-search.sh"), " WebSearch" },

    -- Shell & Theme
    { "SHIFT + B", "mikahayahi shell restart", "Restart Kamimusubi" },
    { "ALT + B", "mikahayahi ipc shell reload", "Reload Kamimusubi Theme" },
    { "SHIFT + Q", "mikahayahi-theme random", "RandomWallpaper" },
    { "SHIFT + T", "mikahayahi-theme refresh", "RefreshTheme" },
}

for _, bind in ipairs(ApplicationBinds) do
    local key_combination = P.mod .. " + " .. bind[1]
    local action = bind[2]
    local opts = { description = bind[3] }

    if type(action) == "string" then
        hl.bind(key_combination, function() hl.dispatch(hl.dsp.exec_cmd(action)) end, opts)
    elseif type(action) == "function" then
        hl.bind(key_combination, action, opts)
    end
end

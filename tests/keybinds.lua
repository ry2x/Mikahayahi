-- Run with lua tests/keybinds.lua from the repository root. No live Hyprland calls.
package.path = "base/.config/hypr/?.lua;" .. package.path
package.loaded["plugins.split-monitor-workspaces"] = {
    move_to_workspace_silent = function() end,
}
local ws, windows, events = {}, {}, {}
local bindings = { normal = {}, gaming = {} }
local mode = "normal"
local function noop() end
hl = {
    bind = function(key, action) bindings[mode][key] = action end,
    define_submap = function(name, define)
        mode = name
        define()
        mode = "normal"
    end,
    get_active_workspace = function() return ws end,
    get_windows = function() return windows end,
    dispatch = function(action) table.insert(events, action) end,
    dsp = {
        exec_cmd = function(cmd) return cmd end,
        window = { close = function(opts) return opts and opts.window end, move = noop, fullscreen = noop },
        focus = noop, exit = noop,
    },
}

require("modules.keybinds.applications")
require("modules.keybinds.game")

local function press(group, key)
    events = {}
    local action = bindings[group]["SUPER + " .. key]
    if type(action) == "string" then return action end
    action()
    assert(#events == 1, group .. " " .. key .. " should dispatch exactly once")
    return events[1]
end

local unrelated = { class = "other", title = "", workspace = ws }
for group in pairs(bindings) do
    for key, app in pairs({ D = "discord", A = "sonora" }) do
        windows = { unrelated }
        local command = press(group, key)
        if app == "discord" then
            assert(command == [["${XDG_CONFIG_HOME:-$HOME/.config}/hypr/scripts/show-discord.sh"]])
        else
            assert(command == "mikahayahi launch sonora sonora")
        end
        local target = { class = app, title = "Playing", workspace = ws }
        windows = { unrelated, target }
        assert(press(group, key) == target)
    end
end

local toggle = require("modules.utils").toggleWindowTray
for _, title in ipairs({ "", false }) do
    windows, events = { unrelated }, {}
    toggle("discord", title or nil, "discord")
    assert(#events == 1 and events[1] == "discord")
end

local expected = {
    Return = "kitty kitty",
    ["SHIFT + Return"] = "kitty kitty --title TempTerminal",
    ["CTRL + Return"] = "kitty kitty --config $HOME/.config/kitty/dev.conf",
    E = "thunar thunar",
    ["SHIFT + E"] = 'yazi kitty --title "yazi" -e yazi',
    W = "--browser",
}
for key, command in pairs(expected) do
    assert(press("normal", key) == "mikahayahi launch " .. command)
end
assert(press("normal", "SHIFT + V") == "pkill -x pavucontrol || mikahayahi launch org.pulseaudio.pavucontrol pavucontrol")
for _, key in ipairs({ "R", "V", "N", "SHIFT + N", "Q", "SHIFT + Q", "SHIFT + T", "SHIFT + B", "ALT + B" }) do
    assert(not press("normal", key):find("mikahayahi launch ", 1, true))
end
assert(press("normal", "SHIFT + Q") == "mikahayahi theme random")
assert(press("normal", "SHIFT + T") == "mikahayahi theme refresh")
require("modules.keybinds.power")
assert(press("normal", "L") == require("modules.constants").lock)
assert(press("normal", "CTRL + Escape") == "mikahayahi remote stop")

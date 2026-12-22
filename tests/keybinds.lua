-- Run with lua tests/keybinds.lua from the repository root. No live Hyprland calls.
package.path = "base/.config/hypr/?.lua;" .. package.path
package.loaded["plugins.split-monitor-workspaces"] = {
    setup = function() end,
    workspace = function() end,
    move_to_workspace_silent = function() end,
}
local ws, windows, events, monitors_configured, env_calls, ws_rules = {}, {}, {}, {}, {}, {}
local active_window = nil
local handlers = {}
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
    env = function(k, v) env_calls[k] = v end,
    monitor = function(cfg) table.insert(monitors_configured, cfg) end,
    workspace_rule = function(rule) table.insert(ws_rules, rule) end,
    on = function(ev, fn)
        handlers[ev] = handlers[ev] or {}
        table.insert(handlers[ev], fn)
    end,
    get_active_workspace = function() return ws end,
    get_active_special_workspace = function() return nil end,
    get_active_window = function() return active_window end,
    get_windows = function() return windows end,
    dispatch = function(action) table.insert(events, action) end,
    dsp = {
        exec_cmd = function(cmd) return cmd end,
        window = {
            close = function(opts) return opts and opts.window end,
            move = noop,
            fullscreen = noop,
            drag = noop,
            resize = noop,
            swap = noop,
            cycle_next = noop,
            float = noop,
        },
        focus = noop,
        exit = noop,
    },
}

require("modules.keybinds.applications")
require("modules.keybinds.game")
require("modules.keybinds.window")

local monitors = require("modules.monitors")
assert(monitors.primary == "DP-1")
assert(monitors.secondary == "HDMI-A-1")
assert(monitors.remote == "RMT-1")
assert(#monitors_configured == 3)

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

local toggle = require("lib.tray").toggleWindow
for _, title in ipairs({ "", false }) do
    windows, events = { unrelated }, {}
    toggle("discord", title or nil, "discord")
    assert(#events == 1 and events[1] == "discord")
end

local notify = require("lib.notify")
events = {}
notify("gamemode_on.png", "-Game Mode", "It's ON")
assert(#events == 1)
assert(events[1] == [[notify-send -a Mikahayahi -e -u low -i "${XDG_CONFIG_HOME:-$HOME/.config}/hypr/icons/gamemode_on.png" -- '-Game Mode' 'It'\''s ON']])

-- killActiveProcess ignores missing or non-positive PIDs
for _, invalid in ipairs({ nil, { pid = 0 }, { pid = -1 } }) do
    active_window, events = invalid, {}
    bindings.normal["SUPER + SHIFT + C"]()
    assert(#events == 0, "killActiveProcess should ignore invalid PID")
end
active_window = { pid = 4321 }
assert(press("normal", "SHIFT + C") == "kill 4321")

local expected = {
    Return = "kitty kitty",
    ["SHIFT + Return"] = "kitty kitty --title TempTerminal",
    ["CTRL + Return"] = 'kitty kitty --config "${XDG_CONFIG_HOME:-$HOME/.config}/kitty/dev.conf"',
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
assert(press("normal", "L") == require("lib.paths").script("lock.sh"))
assert(press("normal", "CTRL + Escape") == "mikahayahi remote stop")

-- Exercise modules.env runtime edge cases (empty PATH / HOME / XDG_RUNTIME_DIR, no duplicates)
local real_getenv = os.getenv
local function runWithEnv(overrides, fn)
    os.getenv = function(name) return overrides[name] end
    local ok, err = pcall(fn)
    os.getenv = real_getenv
    assert(ok, err)
end

runWithEnv({ HOME = "/home/tester", PATH = "", XDG_RUNTIME_DIR = "/run/user/1000" }, function()
    env_calls = {}
    package.loaded["modules.env"] = nil
    require("modules.env")
    assert(env_calls.PATH == "/home/tester/.local/bin:/usr/local/bin:/usr/bin", env_calls.PATH)
    assert(env_calls.SSH_AUTH_SOCK == "/run/user/1000/gcr/ssh")
end)

runWithEnv({ HOME = "/home/tester", PATH = "/usr/bin:/home/tester/.local/bin" }, function()
    env_calls = {}
    package.loaded["modules.env"] = nil
    require("modules.env")
    assert(env_calls.PATH == "/usr/bin:/home/tester/.local/bin", env_calls.PATH)
    assert(env_calls.SSH_AUTH_SOCK == nil)
end)

runWithEnv({ HOME = "", PATH = "", XDG_RUNTIME_DIR = "" }, function()
    env_calls = {}
    package.loaded["modules.env"] = nil
    require("modules.env")
    assert(env_calls.PATH == "/usr/local/bin:/usr/bin", env_calls.PATH)
    assert(env_calls.SSH_AUTH_SOCK == nil)
end)

-- Exercise modules.workspace layout cache directory creation and empty XDG_CACHE_HOME fallback
local tmp_handle = assert(io.popen("mktemp -d"))
local tmp_home = assert(tmp_handle:read("*l"))
tmp_handle:close()

local ok_ws, err_ws = pcall(function()
    runWithEnv({ HOME = tmp_home, XDG_CACHE_HOME = "" }, function()
        ws = { id = 1, name = "1", special = false, tiled_layout = "scrolling" }
        ws_rules, events = {}, {}
        package.loaded["modules.workspace"] = nil
        local workspace = require("modules.workspace")
        workspace.cycleLayout()
        assert(#ws_rules == 1 and ws_rules[1].workspace == "1" and ws_rules[1].layout == "dwindle")

        local cache_file = assert(io.open(tmp_home .. "/.cache/hyprland/ws_cache.txt", "r"))
        local content = cache_file:read("*a")
        cache_file:close()
        assert(content == "1,dwindle\n", content)

        -- Reloading workspace restores persisted layout on workspace.active
        ws_rules = {}
        handlers["workspace.active"] = {}
        package.loaded["modules.workspace"] = nil
        require("modules.workspace")
        handlers["workspace.active"][1](ws)
        assert(#ws_rules == 1 and ws_rules[1].workspace == "1" and ws_rules[1].layout == "dwindle")
    end)
end)
os.execute("rm -rf '" .. tmp_home:gsub("'", "'\\''") .. "'")
assert(ok_ws, err_ws)

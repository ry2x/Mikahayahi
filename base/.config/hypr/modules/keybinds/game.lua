-- Keybinds for Game Mode submap and game workspace
local cfg = require("modules.keybinds.config")
local monitors = require("modules.monitors")
local smw = require("plugins.split-monitor-workspaces")
local notify = require("lib.notify")
local tray = require("lib.tray")
local mod = cfg.mod

local ws_nm = "game"
local dp_nm = monitors.primary

-- move focused window to game workspace
hl.bind(mod .. " + SHIFT + G", smw.move_to_workspace_silent("name:" .. ws_nm),
    { description = "Move window to game workspace" })

local last_cursor_x = 0
local last_cursor_y = 0
local last_workspace = nil

local function startGaming()
    local cursor = hl.get_cursor_pos()
    if not cursor then
        return
    end

    local current_dp = hl.get_active_monitor()
    if not current_dp then
        return
    end

    local last_ws = hl.get_active_workspace(current_dp)
    if not last_ws then
        return
    end

    if not hl.get_monitor(dp_nm) then
        return
    end

    last_cursor_x = cursor.x
    last_cursor_y = cursor.y
    last_workspace = last_ws.name

    hl.dispatch(smw.workspace("name:" .. ws_nm))
    hl.dispatch(hl.dsp.submap("gaming"))
    hl.dispatch(hl.dsp.exec_cmd("mikahayahi ipc wallpaper pause"))
    notify("gamemode_on.png", "Game Mode ON", "All keybinds are disabled \nWIN + F12 to EXIT")
end

local function exitGaming()
    hl.dispatch(hl.dsp.submap("reset"))

    if last_workspace then
        hl.dispatch(smw.workspace(last_workspace))
    end
    hl.dispatch(hl.dsp.cursor.move({ x = last_cursor_x, y = last_cursor_y }))
    hl.dispatch(hl.dsp.exec_cmd("mikahayahi ipc wallpaper resume"))
    notify("gamemode_off.png", "Game Mode OFF", "")
end

local directions = {
    { "Left",  "l" },
    { "Right", "r" },
    { "Up",    "u" },
    { "Down",  "d" },
}

hl.define_submap("gaming",
    function()
        -- Blocked workspace switches emit a reminder notification
        for i = 1, 5 do
            hl.bind(mod .. " + " .. tostring(i),
                function()
                    notify("gamemode_on.png", "Running Game Mode",
                        "All keybinds are disabled \nWIN + F12 to EXIT")
                end,
                { description = "Game Mode: Keybinds Disabled" }
            )
        end

        -- Move and focus windows (helps escape pointer-grabbing games)
        for _, dir in ipairs(directions) do
            hl.bind(mod .. " + SHIFT + " .. dir[1], hl.dsp.window.move({ direction = dir[2] }),
                { description = "Move window " .. dir[1] })
            hl.bind(mod .. " + " .. dir[1], hl.dsp.focus({ direction = dir[2] }),
                { description = "Move focus " .. dir[1] })
        end

        -- Screen capture
        hl.bind(mod .. " + S", hl.dsp.exec_cmd("hyprcrop monitor"), { description = "Capture screen" })
        hl.bind(mod .. " + SHIFT + S", hl.dsp.exec_cmd("hyprcrop freeze"), { description = "Clipping screen" })
        hl.bind("Print", hl.dsp.exec_cmd("hyprcrop all"), { description = "Capture area" })

        -- Discord and music overlay toggles
        hl.bind(mod .. " + D", function() tray.toggleApp("discord") end, { description = "Toggle Discord" })
        hl.bind(mod .. " + A", function() tray.toggleApp(cfg.player) end, { description = "Toggle Sonora" })

        -- Kept on SHIFT+F to avoid accidental presses and fix Proton window sizing outside Gamescope
        hl.bind(mod .. " + SHIFT + F", hl.dsp.window.fullscreen({ action = "toggle" }),
            { description = "Toggle fullscreen" })

        -- Require CTRL+C to close windows in Game Mode
        hl.bind(mod .. " + C",
            function()
                notify("gamemode_on.png", "Running Game Mode",
                    "WIN + C is disabled \nWIN + CTRL + C to KILL")
            end,
            { description = "Game Mode: Keybinds Disabled" }
        )
        hl.bind(mod .. " + CTRL + C", hl.dsp.window.close(), { description = "Kill window" })

        hl.bind("CTRL + ALT + Delete", hl.dsp.exit(), { description = "⏻ Exit Hyprland" })
        hl.bind(mod .. " + F12", exitGaming, { description = "Exit game workspace" })
    end
)

hl.bind(mod .. " + G", startGaming, { description = "Switch to game workspace" })

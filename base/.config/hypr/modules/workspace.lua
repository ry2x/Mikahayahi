-- ┓ ┏┏┓┳┓┓┏┓┏┓┏┓┏┓┏┓┏┓
-- ┃┃┃┃┃┣┫┃┫ ┗┓┃┃┣┫┃ ┣
-- ┗┻┛┗┛┛┗┛┗┛┗┛┣┛┛┗┗┛┗┛

local P = require("modules.constants")
local F = require("modules.utils")
local smw = P.smw

local M = {}

-- Default per-monitor workspace setup
smw.setup({
    workspace_count = 5,
    monitor_priority = { P.primaryMonitor, P.secondaryMonitor },
})

-- Per-workspace layout persistence across reloads (cleared on Hyprland shutdown)
local LAYOUTS = { "scrolling", "dwindle", "master" }
local home = os.getenv("HOME") or "."
local WS_CACHE_FILE = home .. "/.cache/hyprland/ws_cache.txt"
local ws_layouts = F.loadCSV(WS_CACHE_FILE) or {}

local function workspaceId(ws)
    return tostring(ws.special and ws.name or ws.id)
end

local function restoreLayout(ws)
    if not ws then
        return
    end
    local id = workspaceId(ws)
    local saved_layout = ws_layouts[id]
    if saved_layout then
        hl.workspace_rule({ workspace = id, layout = saved_layout })
    end
end

function M.cycleLayout()
    local ws = hl.get_active_special_workspace() or hl.get_active_workspace()
    if not ws then
        return
    end

    local id = workspaceId(ws)
    local next_layout = "dwindle"
    for i, layout in ipairs(LAYOUTS) do
        if layout == ws.tiled_layout then
            next_layout = LAYOUTS[(i % #LAYOUTS) + 1]
            break
        end
    end

    hl.workspace_rule({ workspace = id, layout = next_layout })
    ws_layouts[id] = next_layout
    F.saveCSV(WS_CACHE_FILE, ws_layouts)

    F.sendNotification(
        P.icon .. "/layout_" .. next_layout .. ".png",
        "Current Layout: " .. string.upper(next_layout),
        "Layout has been changed!"
    )
end

hl.on("workspace.active", function(current_ws)
    restoreLayout(current_ws)
end)

hl.on("config.reloaded", function()
    restoreLayout(hl.get_active_special_workspace() or hl.get_active_workspace())
end)

hl.on("hyprland.shutdown", function()
    os.remove(WS_CACHE_FILE)
end)

return M

-- ┓ ┏┏┓┳┓┓┏┓┏┓┏┓┏┓┏┓┏┓
-- ┃┃┃┃┃┣┫┃┫ ┗┓┃┃┣┫┃ ┣
-- ┗┻┛┗┛┛┗┛┗┛┗┛┣┛┛┗┗┛┗┛

local monitors = require("modules.monitors")
local smw = require("plugins.split-monitor-workspaces")
local notify = require("lib.notify")

local M = {}

-- Default per-monitor workspace setup
smw.setup({
    workspace_count = 5,
    monitor_priority = monitors.priority,
})

-- Per-workspace layout persistence across reloads (cleared on Hyprland shutdown)
local LAYOUTS = { "scrolling", "dwindle", "master" }

local function nonEmptyEnv(name)
    local value = os.getenv(name)
    return (value and value ~= "") and value or nil
end

local cache_root = nonEmptyEnv("XDG_CACHE_HOME")
    or ((nonEmptyEnv("HOME") or ".") .. "/.cache")
local WS_CACHE_FILE = cache_root .. "/hyprland/ws_cache.txt"

local function shellQuote(value)
    return "'" .. tostring(value):gsub("'", "'\\''") .. "'"
end

local function loadLayoutCache(filename)
    local data = {}
    local file = io.open(filename, "r")
    if not file then
        return data
    end

    for line in file:lines() do
        local key, value = line:match("^([^,]+),([^,]+)$")
        if key and value then
            data[key] = value
        end
    end

    file:close()
    return data
end

local function saveLayoutCache(filename, data)
    local file = io.open(filename, "w")
    if not file then
        local dir = filename:match("^(.*)/[^/]+$")
        if dir and dir ~= "" then
            os.execute("mkdir -p " .. shellQuote(dir))
            file = io.open(filename, "w")
        end
        if not file then
            return
        end
    end

    local keys = {}
    for key in pairs(data) do
        table.insert(keys, key)
    end
    table.sort(keys)

    for _, key in ipairs(keys) do
        file:write(key .. "," .. data[key] .. "\n")
    end

    file:close()
end

local ws_layouts = loadLayoutCache(WS_CACHE_FILE)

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
    saveLayoutCache(WS_CACHE_FILE, ws_layouts)

    notify(
        "layout_" .. next_layout .. ".png",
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

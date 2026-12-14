-- Keybinds for workspace management
local P = require("modules.constants")
local workspace = require("modules.workspace")
local mod = P.mod
local smw = P.smw

for i = 1, 5 do
    local key = tostring(i)
    hl.bind(mod .. " + " .. key, smw.workspace(key),
        { description = "Switch to workspace " .. key })
    hl.bind(mod .. " + SHIFT + " .. key, smw.move_to_workspace_silent(key),
        { description = "Move window to workspace " .. key })
end

hl.bind(mod .. " + MOD3 + Up", smw.workspace("-1"), { description = "Switch to -1 workspace" })
hl.bind(mod .. " + MOD3 + Down", smw.workspace("+1"), { description = "Switch to +1 workspace" })

-- toggle workspace overview
hl.bind(mod .. " + SHIFT + TAB",
    function()
        if hl.plugin and hl.plugin.scrolloverview then
            hl.plugin.scrolloverview.overview("toggle")
        end
    end,
    { description = "Toggle workspace overview" }
)

-- cycle layout per workspace
hl.bind(mod .. " + MOD3 + TAB", workspace.cycleLayout, { description = "Cycle workspace layout" })

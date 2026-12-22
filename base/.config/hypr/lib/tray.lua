-- Toggle helpers for tray-backed application windows

local paths = require("lib.paths")

local M = {}

local app_commands = {
    discord = paths.script("show-discord.sh"),
}

function M.toggleWindow(win_class, title, cmd)
    local ws = hl.get_active_workspace()
    if not ws then
        return
    end

    for _, window in ipairs(hl.get_windows()) do
        local match_class = win_class and win_class ~= "" and window.class == win_class
        local match_title = title and title ~= "" and window.title == title

        if match_class or match_title then
            hl.dispatch(hl.dsp.window.close({ window = window }))
            if window.workspace == ws then
                return
            end
        end
    end

    hl.dispatch(hl.dsp.exec_cmd(cmd))
end

function M.toggleApp(app)
    local cmd = app_commands[app] or ("mikahayahi launch " .. app .. " " .. app)
    M.toggleWindow(app, nil, cmd)
end

return M

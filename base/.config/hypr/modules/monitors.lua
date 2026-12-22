-- ┳┳┓┏┓┳┓┳┏┳┓┏┓┳┓┏┓
-- ┃┃┃┃┃┃┃┃ ┃ ┃┃┣┫┗┓
-- ┛ ┗┗┛┛┗┻ ┻ ┗┛┛┗┗┛

-- Display names and layout configuration (single source of truth for outputs)
local M = {
    primary   = "DP-1",
    secondary = "HDMI-A-1",
    remote    = "RMT-1",
}

M.priority = { M.primary, M.secondary }

local layouts = {
    {
        output   = M.primary,
        scale    = "1",
        mode     = "2560x1440@100",
        position = "1920x0",
        vrr      = 2,
        cm       = "auto",
        sdr_eotf = "gamma22",
    },
    {
        output   = M.secondary,
        scale    = "1",
        mode     = "1920x1080@60",
        position = "0x0",
        vrr      = 0,
        cm       = "auto",
        sdr_eotf = "gamma22",
    },
    {
        output   = M.remote,
        scale    = "1",
        mode     = "1920x1080@60",
        -- Keep the remote desktop outside the physical monitors' pointer edges.
        position = "10000x10000",
    },
}

for _, layout in ipairs(layouts) do
    hl.monitor(layout)
end

hl.on("monitor.added", function()
    hl.dispatch(hl.dsp.exec_cmd("mikahayahi ipc brightness refresh"))
end)

return M

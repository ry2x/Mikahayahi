-- ┓ ┏┏┓┓ ┓ ┏┓┏┓┏┓┏┓┳┓
-- ┃┃┃┣┫┃ ┃ ┃┃┣┫┃┃┣ ┣┫
-- ┗┻┛┛┗┗┛┗┛┣┛┛┗┣┛┗┛┛┗

local M = {}

M.timer = hl.timer(
    function()
        hl.dispatch(hl.dsp.exec_cmd("mikahayahi-theme random"))
    end,
    {
        timeout = 3600000,
        type = "repeat"
    }
)

return M

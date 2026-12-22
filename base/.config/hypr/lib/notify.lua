-- Desktop notification helper using Hyprland bundled icons

local paths = require("lib.paths")

local function shellQuote(value)
    return "'" .. tostring(value):gsub("'", "'\\''") .. "'"
end

local function notify(icon, title, message)
    local cmd = string.format(
        "notify-send -a Mikahayahi -e -u low -i %s -- %s %s",
        paths.icon(icon),
        shellQuote(title),
        shellQuote(message or "")
    )
    hl.dispatch(hl.dsp.exec_cmd(cmd))
end

return notify

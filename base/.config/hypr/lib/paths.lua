-- Shared POSIX-shell-quoted path builders for Hyprland scripts and icons

local M = {}

M.config_dir = "${XDG_CONFIG_HOME:-$HOME/.config}/hypr"

function M.script(name)
    return string.format('"%s/scripts/%s"', M.config_dir, name)
end

function M.icon(name)
    return string.format('"%s/icons/%s"', M.config_dir, name)
end

return M

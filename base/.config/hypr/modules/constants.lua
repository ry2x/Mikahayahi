-- ┏┓┏┓┳┓┏┓┏┳┓┏┓┳┓┏┳┓┏┓
-- ┃ ┃┃┃┃┗┓ ┃ ┣┫┃┃ ┃ ┗┓
-- ┗┛┗┛┛┗┗┛ ┻ ┛┗┛┗ ┻ ┗┛

local smw = require("plugins.split-monitor-workspaces")

local M = {}

M.icon = "$HOME/.config/hypr/icons"

M.terminal = "kitty"
M.terminal_tmp = "kitty --title TempTerminal"
M.terminal_dev = "kitty --config $HOME/.config/kitty/dev.conf"
M.browser = "mikahayahi launch --browser"
-- During a Stow upgrade the old CLI may be gone before pacman installs it.
-- Choose the locker once. A timeout from a running locker must not launch another.
M.lock = [[sh -c 'command -v mikahayahi >/dev/null && exec mikahayahi lock; command -v kamimusubi >/dev/null && exec kamimusubi lock; exec hyprlock']]
M.fileManager = "thunar"
M.updater = "kitty --title PacUpdate par_tui"
M.player = "sonora"

M.mod = "SUPER"

M.primaryMonitor = "DP-1"
M.secondaryMonitor = "HDMI-A-1"
M.remoteMonitor = "RMT-1"

M.smw = smw

return M

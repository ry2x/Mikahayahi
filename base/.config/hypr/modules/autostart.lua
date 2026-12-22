-- ┏┓┳┳┏┳┓┏┓  ┏┓┏┳┓┏┓┳┓┏┳┓
-- ┣┫┃┃ ┃ ┃┃  ┗┓ ┃ ┣┫┣┫ ┃
-- ┛┗┗┛ ┻ ┗┛  ┗┛ ┻ ┛┗┛┗ ┻

local paths = require("lib.paths")

hl.on("hyprland.start", function()
    local autostart = {
        -- Immediately lock the autologged-in session (Kamimusubi lock with hyprlock fallback)
        paths.script("lock.sh"),

        -- Clear boot watchdog flag once Hyprland stays alive and responsive for 15 seconds
        paths.script("clear-boot-watchdog.sh"),

        -- Export session environment and start systemd user services + remote desktop standby
        paths.script("start-session.sh"),

        -- Hyprland ecosystem
        "hyprpm reload -n",

        -- User applications
        paths.script("start-discord.sh"),
    }

    for _, cmd in ipairs(autostart) do
        hl.exec_cmd(cmd)
    end
end)

hl.on("hyprland.shutdown", function()
    hl.exec_cmd("systemctl --user --no-block stop hyprland-session.target")
end)

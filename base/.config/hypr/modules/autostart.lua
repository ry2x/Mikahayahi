-- ┏┓┳┳┏┳┓┏┓  ┏┓┏┳┓┏┓┳┓┏┳┓
-- ┣┫┃┃ ┃ ┃┃  ┗┓ ┃ ┣┫┣┫ ┃
-- ┛┗┗┛ ┻ ┗┛  ┗┛ ┻ ┛┗┛┗ ┻

hl.on("hyprland.start",
    function()
        local env_vars = table.concat({
            "WAYLAND_DISPLAY",
            "HYPRLAND_INSTANCE_SIGNATURE",
            "XDG_CURRENT_DESKTOP",
            "XDG_SESSION_DESKTOP",
            "XDG_SESSION_TYPE",
            "SSH_AUTH_SOCK",
            "INPUT_METHOD",
            "QT_IM_MODULE",
            "XMODIFIERS",
            "SDL_IM_MODULE",
            "GLFW_IM_MODULE",
            "QT_QPA_PLATFORM",
            "QT_QPA_PLATFORMTHEME",
            "QT_STYLE_OVERRIDE",
            "KAMIMUSUBI_CONFIG",
            "MIKAHAYAHI_WALLPAPER_DIR",
        }, " ")

        local autostart = {
            -- Immediately lock the autologged-in session (Kamimusubi lock with hyprlock fallback)
            require("modules.constants").lock,

            -- Clear boot watchdog flag once Hyprland stays alive and responsive for 15 seconds
            [[sh -c 'sleep 15 && [ -n "${HYPRLAND_INSTANCE_SIGNATURE:-}" ] && hyprctl version >/dev/null 2>&1 && rm -f "${XDG_STATE_HOME:-$HOME/.local/state}/mikahayahi/hypr-starting"']],

            -- SSH agent (keys are unlocked lazily through a GCR prompt)
            "systemctl --user start gcr-ssh-agent.socket",

            -- Export session environment before starting systemd user services
            -- (mikahayahi-wallpaper-restore, cliphist, fcitx5, hypridle, kamimusubi, polkit, sunshine)
            "dbus-update-activation-environment --systemd " .. env_vars
                .. " && systemctl --user start hyprland-session.target"
                .. " && mikahayahi remote start",

            -- hyprland ecosystem
            "hyprpm reload -n",

            -- user applications
            [[sh -c 'command -v discord >/dev/null || exit 0; exec discord --start-minimized']],
        }

        for _, cmd in ipairs(autostart) do
            hl.exec_cmd(cmd)
        end
    end
)

hl.on("hyprland.shutdown", function()
    hl.exec_cmd("systemctl --user --no-block stop hyprland-session.target")
end)

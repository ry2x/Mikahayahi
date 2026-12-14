-- ┏┓┏┓┏┳┓┏┳┓┳┳┓┏┓┏┓
-- ┗┓┣  ┃  ┃ ┃┃┃┃┓┗┓
-- ┗┛┗┛ ┻  ┻ ┻┛┗┗┛┗┛

hl.config({
    -- Layouts
    dwindle = {
        preserve_split = true,
        smart_split = false,
        smart_resizing = false
    },

    master = {
        new_status = "master",
        orientation = "left",
        new_on_top = true,
        allow_small_split = true,
        mfact = 0.5
    },

    scrolling = {
        column_width = 1
    },

    -- misc
    misc = {
        disable_hyprland_logo = true,
        disable_splash_rendering = true,
        vrr = 2,
        mouse_move_enables_dpms = true,
        enable_swallow = false,
        focus_on_activate = false,
        initial_workspace_tracking = 0,
        middle_click_paste = false
    },

    -- xwayland
    xwayland = {
        enabled = true,
        force_zero_scaling = true
    }
})

-- Reapply streaming-only overrides after reloading the local configuration.
hl.on("config.reloaded", function()
    hl.exec_cmd("remote-desktop.sh --sync")
end)

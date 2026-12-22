-- Window rules for games and game-related applications

local monitors = require("modules.monitors")

---------------------------------------------------------------------
-- 1. Tag assignment (register BEFORE rules that consume these tags)
---------------------------------------------------------------------

-- Steam client
hl.window_rule({
    match = { class = "^([Ss]team)$" },
    tag = "+steam"
})
hl.window_rule({
    match = { class = "^(steamwebhelper)$" },
    tag = "+steam"
})

-- Steam / Proton games
hl.window_rule({
    match = { class = "^(steam_app.*)$" },
    tag = "+game"
})
hl.window_rule({
    match = { xdg_tag = "^(proton-game)$" },
    tag = "+game"
})

-- Gamescope (recommended for gaming on Wayland with RDNA4 GPU)
hl.window_rule({
    match = { class = "^(gamescope)$" },
    tag = "+game"
})

-- Minecraft (all versions; explicitly untags Prism Launcher so JVM tuning stays out of Game Mode)
hl.window_rule({
    match = { class = "^(Minecraft.*|com\\.mojang\\.minecraft.*)$" },
    tag = "+game"
})
hl.window_rule({
    match = { title = "^(Minecraft.*)$" },
    tag = "+game"
})
hl.window_rule({
    match = { class = "^(org\\.prismlauncher\\.PrismLauncher)$" },
    tag = "-game"
})

-- Specific floating / idle games
hl.window_rule({
    match = { title = "^(Chill With You)$" },
    tag = "+float_game"
})
hl.window_rule({
    match = { class = "^(steam_app_3548580)$" },
    tag = "+float_game"
})

---------------------------------------------------------------------
-- 2. Tag-consuming rules & game workspace defaults
---------------------------------------------------------------------

-- game tag
hl.window_rule({
    match = { tag = "game" },
    immediate = true,
    workspace = "name:game silent",
    fullscreen = true,
    render_unfocused = true,
    content = "game"
})

-- floating game tag
hl.window_rule({
    match = { tag = "float_game" },
    float = true,
    center = true,
    size = { "1900", "1046" },
    immediate = true,
    workspace = "name:game silent",
    render_unfocused = true,
    content = "game"
})

-- Steam tag
hl.window_rule({
    match = { tag = "steam" },
    workspace = "name:game silent",
    suppress_event = "activate",
    fullscreen = true,
    no_initial_focus = true
})

-- Any window manually placed in the game workspace gets immediate + render_unfocused
hl.window_rule({
    match = { workspace = "name:game" },
    immediate = true,
    render_unfocused = true
})

-- special game workspace
hl.workspace_rule({
    workspace = "name:game",
    layout = "master",
    monitor = monitors.primary,
    no_border = true,
    no_shadow = true,
    no_rounding = true,
    decorate = false,
    gaps_out = 0
})

-- Mate Engine (desktop mascot)
hl.window_rule({
    match = { class = "^(MateEngineX.x86_64)$" },
    pin = true,
    size = { "885", "580" },
    move = { "3735", "860" },
    opacity = "0.9 0.9 1"
})

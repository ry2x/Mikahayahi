-- Window rules for floating windows

local matugen = require("matugen.matugen-hyprland")

local function withDefaults(defaults, values)
    local merged = {}
    for key, value in pairs(defaults) do
        merged[key] = value
    end
    for key, value in pairs(values) do
        merged[key] = value
    end
    return merged
end

local function applyTagRules(rules)
    for _, rule in ipairs(rules) do
        hl.window_rule({
            match = rule[1],
            tag = "+" .. rule[2]
        })
    end
end

---------------------
-- center floating --
---------------------
-- Assign tags before registering the rules that consume them.
local centerFloating = {
    { { class = "^(nwg-look)$" },                 "center_float_half" },
    { { class = "^(kvantummanager)$" },           "center_float_half" },
    { { class = "^(qt6ct)$" },                    "center_float_half" },
    { { class = "^(hyprpolkitagent)$" },          "center_float_half" },
    { { title = "^(HyprBind.*)$" },               "center_float_half" },
    -- file dialogs
    { { class = "^(org\\.gnome\\.FileRoller)$" }, "center_float_big" },
    { { initial_title = "^(Open File)$" },        "center_float_big" },
    { { title = "^(Choose Files)$" },             "center_float_big" },
    { { title = "^(Save As)$" },                  "center_float_big" },
    { { title = "^(Confirm to replace files)$" }, "center_float_big" },
    { { title = "^(File Operation Progress)$" },  "center_float_big" },
    { { title = "^(Rename.*)$" },                 "center_float_big" },
    -- terminal
    { { initial_title = "^(TempTerminal)$" },     "center_float_big" },
    { { title = "^(yazi)$" },                     "center_float_half" },
    { { initial_title = "^(PacUpdate)$" },        "center_float_big" },
}

applyTagRules(centerFloating)

local CENTER_BASE = {
    float = true,
    center = true,
    animation = "popin 80%",
    focus_on_activate = true
}

hl.window_rule(withDefaults(CENTER_BASE, {
    match = { tag = "center_float_big" },
    size = { "monitor_w * 0.8", "monitor_h * 0.8" },
}))

hl.window_rule(withDefaults(CENTER_BASE, {
    match = { tag = "center_float_half" },
    size = { "monitor_w * 0.5", "monitor_h * 0.5" },
}))

-------------------------
-- top pinned floating --
-------------------------
local pinFloating = {
    -- toggle applications
    { { class = "^(sonora)$" },                       "pin_float_big" },
    { { class = "^(discord)$" },                      "pin_float_big" },
    -- xdg-desktop-portal dialogs
    { { class = "^(xdg-desktop-portal-gtk)$" },       "pin_float_big" },
    { { class = "^(xdg-desktop-portal-kde)$" },       "pin_float_big" },
    -- share picker
    { { class = "^(hyprland-share-picker)$" },        "pin_float_big" },
    -- setting apps
    { { class = "^(org\\.pulseaudio\\.pavucontrol)$" }, "pin_float_mini" },
    { { class = "^(blueman-manager)$" },              "pin_float_mini" },
}

applyTagRules(pinFloating)

local TOP_GAP = "13"
local PINNED_TOP_BASE = {
    float = true,
    animation = "slide top",
    pin = true,
    focus_on_activate = true
}

hl.window_rule(withDefaults(PINNED_TOP_BASE, {
    match = { tag = "pin_float_big" },
    size = { "monitor_w * 0.8", "monitor_h * 0.8" },
    move = { "monitor_w * 0.1", TOP_GAP }
}))

hl.window_rule(withDefaults(PINNED_TOP_BASE, {
    match = { tag = "pin_float_mini" },
    size = { "monitor_w * 0.3", "monitor_h * 0.5" },
    move = { "monitor_w * 0.35", TOP_GAP },
    border_color = matugen.colors.primary
}))

--------------------
-- other floating --
--------------------

-- Picture-in-picture
hl.window_rule({
    match = { title = "^(Picture[ -]in[ -][Pp]icture)$" },
    float = true,
    animation = "slide",
    size = { "520", "320" },
    move = { "monitor_w - 520", "monitor_h - window_h" },
    pin = true,
    no_initial_focus = true
})

-- Waydroid
hl.window_rule({
    match = { class = "^([Ww]aydroid.*)$" },
    float = true,
    animation = "slide",
    size = { "450", "900" },
    center = true,
    pin = true
})

-- Waydroid input should be ignored
hl.window_rule({
    match = { class = "^([Ww]aydroid\\.InputMethod)$" },
    workspace = "special:magic silent",
    no_initial_focus = true,
    no_focus = true
})

-- show me the key
hl.window_rule({
    match = { class = "^(one.alynx.showmethekey)$" },
    match = { title = "^(Floating Window - Show Me The Key)$" },
    float = true,
    size = { "monitor_w * 0.5", "monitor_h * 0.1" },
    move = { "monitor_w * 0.2", TOP_GAP },
    pin = true,
    focus_on_activate = false,
    no_focus = true
})

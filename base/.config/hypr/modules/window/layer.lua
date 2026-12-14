-- Layer rules (Penpot 10 / Background Materials + utility overlays)

-- Kamimusubi Quickshell surfaces (24px blur, 68%+ opaque surfaces)
for _, namespace in ipairs({
    "kamimusubi-bar",
    "kamimusubi-panel",
    "kamimusubi-osd",
    "kamimusubi-launcher",
    "kamimusubi-clipboard",
    "kamimusubi-emoji",
    "kamimusubi-wallpaper",
    "kamimusubi-notifications",
}) do
    hl.layer_rule({
        match = { namespace = "^" .. namespace .. "$" },
        blur = true,
        blur_popups = true,
        ignore_alpha = 0.5,
    })
end

-- Utility overlays
hl.layer_rule({
    match = { namespace = "hyprcrop-freeze" },
    blur = true,
    blur_popups = true,
    ignore_alpha = 0.58,
})

-- Disable xray across all layers
hl.layer_rule({
    match = { namespace = ".*" },
    xray = false,
})

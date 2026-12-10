-- Layer rules (Penpot 10 / Background Materials + utility overlays)
local kamimusubi_layer = require("modules.window.kamimusubi-layer")

kamimusubi_layer.apply(hl)

for _, namespace in ipairs({
    "rofi",
    "logout_dialog",
    "hyprcrop-freeze",
}) do
    hl.layer_rule({
        match = { namespace = namespace },
        blur = true,
        blur_popups = true,
        ignore_alpha = 0.58,
    })
end

-- xray
hl.layer_rule({
    match = { namespace = ".*" },
    xray = false,
})

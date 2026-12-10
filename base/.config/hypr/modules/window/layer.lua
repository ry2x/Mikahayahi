-- Layer rules (Penpot 10 / Background Materials + utility overlays)
local kamimusubi_layer = require("modules.window.kamimusubi-layer")

kamimusubi_layer.apply(hl)

for _, namespace in ipairs({
    "rofi",
    "hyprcrop-freeze",
}) do
    hl.layer_rule({
        match = { namespace = namespace },
        blur = true,
        blur_popups = true,
        ignore_alpha = 0.58,
    })
end

-- Disable xray across all layers
hl.layer_rule({
    match = { namespace = ".*" },
    xray = false,
})

-- Kamimusubi Quickshell layer rules (Penpot 10 / Background Materials: 24px blur, 68%+ opaque surfaces)
-- Import into Mikahayahi's Hyprland layer rule module and call M.apply(hl).

local M = {}

M.namespaces = {
    "kamimusubi-bar",
    "kamimusubi-panel",
    "kamimusubi-osd",
    "kamimusubi-launcher",
    "kamimusubi-clipboard",
    "kamimusubi-emoji",
    "kamimusubi-wallpaper",
    "kamimusubi-notifications",
}

function M.apply(hl)
    for _, ns in ipairs(M.namespaces) do
        hl.layer_rule({
            match = { namespace = "^" .. ns .. "$" },
            blur = true,
            blur_popups = true,
            ignore_alpha = 0.5,
        })
    end
end

return M

-- Window rules for opacity settings
for _, class in ipairs({
    "^(org\\.pulseaudio\\.pavucontrol)$",
    "^(nm-connection-editor)$",
    "^(blueman-manager)$",
    "^(hyprpolkitagent)$",
    "^(org\\.freedesktop\\.impl\\.portal\\.desktop\\.gtk)$",
    "^(org\\.freedesktop\\.impl\\.portal\\.desktop\\.hyprland)$",
    "^(gcr-prompter)$",
    "^(com\\.obsproject\\.Studio)$",
}) do
    hl.window_rule({
        match = { class = class },
        opacity = "0.85 0.70 1"
    })
end

hl.window_rule({
    match = { title = "^(HyprBind.*)$" },
    opacity = "0.85 0.70 1"
})

-- VSCode
hl.window_rule({
    match = { class = "^([Cc]ode.*|com\\.microsoft\\.VSCode)$" },
    opacity = "0.95 0.95 1"
})

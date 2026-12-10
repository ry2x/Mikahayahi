-- Window rules for opacity settings
for _, class in ipairs({
    "^(org.pulseaudio.pavucontrol)$",
    "^(nm-connection-editor)$",
    "^(blueman-manager)$",
    "^(org.kde.polkit-kde-authentication-agent-1)$",
    "^(org.freedesktop.impl.portal.desktop.gtk)$",
    "^(org.freedesktop.impl.portal.desktop.hyprland)$",
    "^(gcr-prompter)$",
    "^([Rr]ofi)$",
    "^(SourceGit)$",
    "^(jetbrains-idea-ce)$",
    "^(jetbrains-rustrover)$",
    "^(jetbrains-idea)$",
    "^(com.github.tchx84.Flatseal)$",
    "^(com.obsproject.Studio)$",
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

-- Window rules for general applications

-- Prevent sleep while fullscreen & ignore app maximize requests
hl.window_rule({ match = { class = ".*" }, idle_inhibit = "fullscreen" })
hl.window_rule({ match = { class = ".*" }, suppress_event = "maximize" })

-- xwaylandvideobridge (hidden 1x1 bridge window)
hl.window_rule({
    match = { class = "^(xwaylandvideobridge)$" },
    no_anim = true,
    no_initial_focus = true,
    max_size = { "1", "1" },
    no_blur = true
})

-- Hide sensitive windows from screen sharing
hl.window_rule({
    match = { class = "^(1password)$" },
    tag = "+hide"
})
hl.window_rule({
    match = { tag = "hide" },
    no_screen_share = true
})

-- Focus urgent windows
hl.on("window.urgent",
    function(win)
        hl.dispatch(hl.dsp.focus({ window = win }))
    end
)

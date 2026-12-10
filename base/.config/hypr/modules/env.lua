-- ┏┓┳┓┓┏  ┓┏┏┓┳┓┳┏┓┳┓┓ ┏┓┏┓
-- ┣ ┃┃┃┃  ┃┃┣┫┣┫┃┣┫┣┫┃ ┣ ┗┓
-- ┗┛┛┗┗┛  ┗┛┛┗┛┗┻┛┗┻┛┗┛┗┛┗┛

local home = os.getenv("HOME") or ""
local path = os.getenv("PATH") or "/usr/local/bin:/usr/bin"
local local_bin = home .. "/.local/bin"
local session_runtime_home = os.getenv("XDG_RUNTIME_DIR")

if not string.find(":" .. path .. ":", ":" .. local_bin .. ":", 1, true) then
    path = local_bin .. ":" .. path
end

local envs = {
    -- executable search path for Hyprland children
    { "PATH",                                path },

    -- cursor
    { "HYPRCURSOR_THEME",                    "M200" },
    { "HYPRCURSOR_SIZE",                     "24" },
    { "XCURSOR_THEME",                       "M200" },
    { "XCURSOR_SIZE",                        "24" },

    -- toolkit
    { "CLUTTER_BACKEND",                     "wayland" },
    { "GDK_BACKEND",                         "wayland,x11,*" },
    { "GDK_SCALE",                           "1" },

    -- XDG
    { "XDG_CURRENT_DESKTOP",                 "Hyprland" },
    { "XDG_SESSION_DESKTOP",                 "Hyprland" },
    { "XDG_SESSION_TYPE",                    "wayland" },

    -- QT
    { "QT_AUTO_SCREEN_SCALE_FACTOR",         "1" },
    { "QT_SCALE_FACTOR",                     "1" },
    { "QT_QPA_PLATFORM",                     "wayland;xcb" },
    { "QT_QPA_PLATFORMTHEME",                "qt6ct" },
    { "QT_STYLE_OVERRIDE",                   "kvantum" },
    { "QT_WAYLAND_DISABLE_WINDOWDECORATION", "1" },
    { "QT_QUICK_CONTROLS_STYLE",             "org.hyprland.style" },

    -- Firefox / Zen
    { "MOZ_ENABLE_WAYLAND",                  "1" },

    -- Electron apps
    { "ELECTRON_OZONE_PLATFORM_HINT",        "auto" },

    -- JAVA
    { "JAVA_AWT_WM_NONREPARENTING",          "1" },

    -- Fcitx5
    { "INPUT_METHOD",                        "fcitx" },
    { "QT_IM_MODULE",                        "fcitx" },
    { "XMODIFIERS",                          "@im=fcitx" },
    { "SDL_IM_MODULE",                       "fcitx" },
    { "GLFW_IM_MODULE",                      "fcitx" },

    -- Fix AQUA under RDNA4
    { "AQ_MGPU_NO_EXPLICIT",                 "1" },

    -- ROCm/Ollama on RDNA4
    { "HIP_VISIBLE_DEVICES",                 "0" },
    { "HSA_OVERRIDE_GFX_VERSION",            "12.0.0" },

    -- Mikahayahi / Kamimusubi
    { "MIKAHAYAHI_WALLPAPER_DIR",            home .. "/Pictures/Wallpapers" },
    { "KAMIMUSUBI_DIR",                      home .. "/Profile/Kamimusubi" },
}

if session_runtime_home and session_runtime_home ~= "" then
    table.insert(envs, { "SSH_AUTH_SOCK", session_runtime_home .. "/gcr/ssh" })
end

for _, env in ipairs(envs) do
    hl.env(table.unpack(env))
end

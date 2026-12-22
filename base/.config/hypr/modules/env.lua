-- ┏┓┳┓┓┏  ┓┏┏┓┳┓┳┏┓┳┓┓ ┏┓┏┓
-- ┣ ┃┃┃┃  ┃┃┣┫┣┫┃┣┫┣┫┃ ┣ ┗┓
-- ┗┛┛┗┗┛  ┗┛┛┗┛┗┻┛┗┻┛┗┛┗┛┗┛

local envs = {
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
    { "QT_WAYLAND_DISABLE_WINDOWDECORATION", "1" },
    { "QT_QUICK_CONTROLS_STYLE",             "org.hyprland.style" },

    -- Firefox / Zen
    { "MOZ_ENABLE_WAYLAND",                  "1" },

    -- Electron apps
    { "ELECTRON_OZONE_PLATFORM_HINT",        "auto" },

    -- JAVA
    { "_JAVA_AWT_WM_NONREPARENTING",         "1" },

    -- Fcitx5
    { "INPUT_METHOD",                        "fcitx" },
    { "QT_IM_MODULE",                        "fcitx" },
    { "XMODIFIERS",                          "@im=fcitx" },
    { "SDL_IM_MODULE",                       "fcitx" },
    { "GLFW_IM_MODULE",                      "fcitx" },

    -- Fix Aquamarine under RDNA4
    { "AQ_MGPU_NO_EXPLICIT",                 "1" },

    -- ROCm / Ollama on RDNA4
    { "HIP_VISIBLE_DEVICES",                 "0" },
    { "HSA_OVERRIDE_GFX_VERSION",            "12.0.0" },
}

for _, env in ipairs(envs) do
    hl.env(table.unpack(env))
end

-- Runtime-derived environment variables
local function nonEmptyEnv(name)
    local value = os.getenv(name)
    return (value and value ~= "") and value or nil
end

local path = nonEmptyEnv("PATH") or "/usr/local/bin:/usr/bin"
local function prependPath(dir)
    if not dir or dir == "" then
        return
    end
    if not string.find(":" .. path .. ":", ":" .. dir .. ":", 1, true) then
        path = dir .. ":" .. path
    end
end

local home = nonEmptyEnv("HOME")
if home then
    prependPath(home .. "/.local/bin")
end
hl.env("PATH", path)

local runtime_dir = nonEmptyEnv("XDG_RUNTIME_DIR")
if runtime_dir then
    hl.env("SSH_AUTH_SOCK", runtime_dir .. "/gcr/ssh")
end

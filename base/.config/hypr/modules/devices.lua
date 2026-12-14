-- ┳┓┏┓┓┏┳┏┓┏┓┏┓
-- ┃┃┣ ┃┃┃┃ ┣ ┗┓
-- ┻┛┗┛┗┛┻┗┛┗┛┗┛

local keyboards = {
    { name = "keychron-keychron-k3",           kb_layout = "us", kb_model = "pc104" },
    { name = "keychron-keychron-k3-1",         kb_layout = "us", kb_model = "pc104" },
    { name = "logitech-pro-gaming-keyboard",   kb_layout = "jp", kb_model = "pc106" },
    { name = "logitech-pro-gaming-keyboard-1", kb_layout = "jp", kb_model = "pc106" },
    { name = "sonix-aula-f75max",              kb_layout = "us", kb_model = "pc104" },
    { name = "sonix-aula-f75max-keyboard",     kb_layout = "us", kb_model = "pc104" },
}

for _, keyboard in ipairs(keyboards) do
    hl.device(keyboard)
end

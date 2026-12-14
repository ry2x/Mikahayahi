# Mikahayahi CLI

Go and Cobra CLI for themes, Kamimusubi IPC, session controls, remote desktop and Arch packages. The package includes zsh completion and the `mikahayahi-theme` and `mikahayahi-remote` compatibility links.

## Build & Install (Arch PKGBUILD)

Run from the repository root.

```bash
# First install
(cd packaging/mikahayahi-cli && makepkg -si)

# Update from the Stow-linked checkout
mikahayahi pkg install cli
```

Use `mikahayahi --help` to browse commands. At login, `mikahayahi theme restore` restores the wallpaper and refreshes the theme. Use `mikahayahi theme refresh` to regenerate colors and run hooks without changing the wallpaper.

Wallpaper scans skip unreadable entries. If a scan is incomplete, `theme bake-drawing --prune` still builds usable images and leaves existing caches in place.

## Development Checks

```bash
(cd lib/mikahayahi-cli && go test ./... && go vet ./...)
python -B -m unittest discover -s tests
lua tests/keybinds.lua
(cd packaging/mikahayahi-cli && makepkg -f)
```

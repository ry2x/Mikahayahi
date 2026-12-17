# Mikahayahi CLI

Go and Cobra CLI for themes, Kamimusubi IPC, session controls, remote desktop and Arch packages.

## Build & Install (Arch PKGBUILD)

Run from the repository root.

```bash
# First install
(cd packaging/mikahayahi-cli && makepkg -si)

# Update from the Stow-linked checkout
mikahayahi pkg install cli
```

## Development Checks

```bash
(cd lib/mikahayahi-cli && go test ./... && go vet ./...)
python -B -m unittest discover -s tests
lua tests/keybinds.lua
(cd packaging/mikahayahi-cli && makepkg -f)
```

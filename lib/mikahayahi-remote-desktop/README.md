# Mikahayahi Remote Desktop

Rust display and Sunshine supervisor for the `RMT-1` virtual monitor in Hyprland, integrated with `Kamimusubi` via `mikahayahi ipc remote enter|release`.

## Build & Install (Arch PKGBUILD)

```bash
mikahayahi pkg install remote-desktop
# Cleanly uninstall:
mikahayahi pkg remove remote-desktop
```

## Development Checks

```bash
cargo fmt --manifest-path lib/mikahayahi-remote-desktop/Cargo.toml --check
cargo clippy --locked --manifest-path lib/mikahayahi-remote-desktop/Cargo.toml --all-targets -- -D warnings
cargo test --locked --manifest-path lib/mikahayahi-remote-desktop/Cargo.toml
```

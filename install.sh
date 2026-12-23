#!/usr/bin/env bash

# SPDX-FileCopyrightText: 2026 Ry2X
# SPDX-License-Identifier: GPL-3.0-or-later

set -euo pipefail

die() {
    printf 'install.sh: %s\n' "$*" >&2
    exit 1
}

dry_run=false
packages_only=false
for arg in "$@"; do
    case "$arg" in
        --dry-run) dry_run=true ;;
        --packages-only) packages_only=true ;;
        *) die "Unknown argument: $arg. Usage: ./install.sh [--dry-run] [--packages-only]" ;;
    esac
done

((EUID != 0)) || die 'Run ./install.sh as your login user. It calls sudo for package installation.'
if ! "$packages_only"; then
    [[ ${XDG_CONFIG_HOME:-$HOME/.config} == "$HOME/.config" ]] || die 'The Stow packages require XDG_CONFIG_HOME=$HOME/.config'
fi
script=$(realpath -e -- "${BASH_SOURCE[0]}")
repo=$(dirname -- "$script")
cd "$repo"
[[ -d base && -d nvim-yazi ]] || die 'Expected a full Mikahayahi checkout.'

# makepkg -s resolves the build, check and runtime dependencies of each PKGBUILD.
build_tools=(base-devel git stow)
packages=(
    cachyos/paru cachyos/sunshine cachyos/zen-browser-bin devtools kbd
    'hyprland>=0.57' hyprpm hypridle hyprlock hyprpolkitagent xdg-desktop-portal-hyprland
    qt6ct qt6-imageformats kvantum nwg-look xdg-utils libnotify gcr-4
    fcitx5 fcitx5-gtk fcitx5-qt fcitx5-configtool
    pipewire-pulse pipewire-alsa pavucontrol
    bluez bluez-utils blueman networkmanager nm-connection-editor ufw mission-center
    brightnessctl ddcutil power-profiles-daemon upower
    thunar swayimg mpv file-roller
    kitty zsh zsh-autosuggestions zsh-syntax-highlighting starship fastfetch eza bat wget
    neovim yazi ripgrep lazygit
)
paru_packages=(hyprcrop par_tui skwd-paper-bin)
local_packages=(mikahayahi-cli mikahayahi-remote-desktop)
services=(
    kamimusubi.service mikahayahi-wallpaper-restore.service cliphist.service
    fcitx5.service hypridle.service hyprpolkitagent.service
)

select_microcode() {
    local cpuinfo=$1 vendor
    if systemd-detect-virt --quiet; then
        printf '==> Skipping CPU microcode in a VM or container. Update it on the host.\n'
        return
    fi
    vendor=$(grep -m1 '^vendor_id[[:space:]]*:' "$cpuinfo" || true)
    case ${vendor##*[[:space:]]} in
        AuthenticAMD) packages+=(amd-ucode) ;;
        GenuineIntel) packages+=(intel-ucode) ;;
        *) printf 'WARNING: Unknown CPU vendor. Skipping microcode.\n' >&2 ;;
    esac
}

select_vulkan_drivers() {
    local pci=$1 device driver vendor pkg nvidia=false
    local -A selected=()
    for device in "$pci"/*; do
        [[ -r $device/class && -r $device/vendor ]] || continue
        [[ $(<"$device/class") == 0x03* ]] || continue
        driver=$(readlink "$device/driver" || true)
        driver=${driver##*/}
        case $driver in vfio-pci|pci-stub) continue ;; esac
        vendor=$(<"$device/vendor")
        case $vendor in
            0x1002) pkg=vulkan-radeon ;;
            0x8086) pkg=vulkan-intel ;;
            0x10de) nvidia=true; continue ;;
            *)
                printf 'WARNING: Unknown display vendor %s at %s. Check Vulkan support manually.\n' "$vendor" "${device##*/}" >&2
                continue
                ;;
        esac
        if [[ ! ${selected[$pkg]+set} ]]; then
            packages+=("$pkg")
            selected[$pkg]=1
        fi
    done
    if "$nvidia"; then
        printf 'WARNING: NVIDIA GPU detected. Skipping NVIDIA driver installation. Configure Vulkan manually for this GPU.\n' >&2
    elif (( ${#selected[@]} == 0 )); then
        printf 'WARNING: No supported PCI GPU detected. Check your Vulkan driver before starting Hyprland.\n' >&2
    fi
}

read_choice() {
    if ! read -r -p "$1 " REPLY; then
        # A preview without stdin can still display the default package set.
        "$dry_run" || die 'Input ended before package selection was complete.'
        REPLY=
    fi
}

confirm_package() {
    local REPLY
    while true; do
        read_choice "Install $1? [y/N]"
        case ${REPLY,,} in
            y | yes) return 0 ;;
            n | no | '') return 1 ;;
            *) printf 'Please enter y or n.\n' >&2 ;;
        esac
    done
}

select_packages() {
    local REPLY
    if confirm_package 'SKWD Drawing transitions (skwd-deck-bin and skwd-drawing-model)'; then
        paru_packages+=(skwd-deck-bin skwd-drawing-model)
    fi
    if confirm_package 'Discord'; then
        packages+=(discord)
    fi
    if confirm_package 'Sonora (sonora-bin)'; then
        paru_packages+=(sonora-bin)
    fi

    while true; do
        read_choice 'Choose Mozc: 1) fcitx5-mozc-ut  2) fcitx5-mozc-ext-neologd [1]'
        case ${REPLY,,} in
            1 | ut | fcitx5-mozc-ut | '')
                # The Fcitx5 frontend alone also accepts the standard Mozc engine.
                paru_packages+=(mozc-ut fcitx5-mozc-ut)
                return
                ;;
            2 | neologd | fcitx5-mozc-ext-neologd)
                paru_packages+=(fcitx5-mozc-ext-neologd)
                return
                ;;
            *) printf 'Please enter 1 or 2.\n' >&2 ;;
        esac
    done
}

# https://wiki.cachyos.org/features/optimized_repos/
cachyos_url=https://mirror.cachyos.org/cachyos-repo.tar.xz
# Review the script and its AWK helpers before updating the archive digest.
cachyos_sha256=5b3ba76080b570d9935e10ace5ef16f43667289b08752b03333a6546f0910020

install_cachyos_repo() (
    cd "$work"
    curl --fail --location --proto '=https' --show-error --silent "$cachyos_url" -o cachyos-repo.tar.xz
    printf '%s  cachyos-repo.tar.xz\n' "$cachyos_sha256" | sha256sum --check - ||
        die 'The CachyOS archive has changed or is corrupt. Refusing to run it.'
    tar -xJf cachyos-repo.tar.xz
    cd cachyos-repo
    sudo ./cachyos-repo.sh
    pacman-conf --repo-list | grep -Fxq cachyos || die 'The CachyOS script did not enable [cachyos].'
)

stow_dotfiles() {
    # Ignore personal ~/.stowrc options such as --adopt. Keep directories real
    # so new user files (including systemd enablement links) stay outside Git.
    HOME="$repo" stow --dir="$repo" --target="$HOME" --no-folding "$@" base nvim-yazi
}

check_desktop() {
    command -v systemctl >/dev/null || die 'Required command not found: systemctl'
    systemctl --user show-environment >/dev/null ||
        die 'Cannot reach the systemd user session. Log in normally or use --packages-only.'

    # SHELL can refer to the invoking shell rather than the one used by login.
    local account name uid home shell
    account=$(getent passwd "$EUID") || die 'Cannot look up the login account.'
    IFS=: read -r name _ uid _ _ home shell <<<"$account"
    if [[ $uid == "$EUID" && $home -ef $HOME && ( $shell == /bin/zsh || $shell == /usr/bin/zsh ) ]]; then
        autologin_user=$name
        printf '==> Enable TTY1 autologin for %s after desktop setup.\n' "$name"
    else
        printf 'WARNING: TTY1 autologin requires zsh as the login shell and the account home directory. Skipping autologin.\n' >&2
    fi
}

# Read the bundled template destinations even on a minimal Arch installation
# where Python and Matugen are not installed yet.
check_theme_outputs() {
    local line file
    local output="^[[:space:]]*output_path[[:space:]]*=[[:space:]]*['\"]~/([^'\"]+)['\"][[:space:]]*$"
    theme_conflicts=()
    while IFS= read -r line || [[ -n $line ]]; do
        [[ $line =~ ^[[:space:]]*output_path[[:space:]]*= ]] || continue
        [[ $line =~ $output ]] || die "Unsupported Matugen output: $line"
        file=${BASH_REMATCH[1]}
        [[ $file != /* && /$file/ != */../* ]] || die "Invalid Matugen path: $file"
        if [[ -L $HOME/$file || ( -e $HOME/$file && ! -f $HOME/$file ) ]]; then
            die "Matugen output is a symlink or non-regular file: $HOME/$file"
        fi
        if [[ -f $HOME/$file ]]; then
            theme_conflicts+=("$file")
        fi
    done < "$repo/base/.config/matugen/config.toml"
}

backup_theme_outputs() {
    # Refresh the list after package installation in case files appeared.
    check_theme_outputs
    if (( ${#theme_conflicts[@]} )); then
        local backup
        mkdir -p -- "$backup_root"
        backup=$(mktemp -d -- "$backup_root/matugen.XXXXXXXX")
        (cd "$HOME" && cp -a --parents -- "${theme_conflicts[@]}" "$backup/")
        printf '==> Backed up existing Matugen outputs to %s\n' "$backup"
    fi
}

setup_ufw() {
    local files loaded unit state
    local others=(firewalld.service nftables.service iptables.service ip6tables.service)
    if [[ -n ${SSH_CONNECTION:-}${SSH_CLIENT:-}${SSH_TTY:-} ]]; then
        printf 'WARNING: SSH session detected. Skipping UFW activation.\n' >&2
        return
    fi
    if ! files=$(systemctl list-unit-files --no-legend --no-pager ufw.service "${others[@]}") ||
       ! loaded=$(systemctl list-units --plain --no-legend --no-pager --state=active,activating,reloading,deactivating "${others[@]}"); then
        printf 'WARNING: Cannot inspect firewall services. Skipping UFW activation.\n' >&2
        return
    fi
    while read -r unit state _; do
        if [[ ( $unit == ufw.service && $state == masked* ) ||
              ( $unit != ufw.service && $state == enabled* ) ]]; then
            printf 'WARNING: %s is %s. Skipping UFW activation.\n' "$unit" "$state" >&2
            return
        fi
    done <<<"$files"
    if [[ -n $loaded ]]; then
        printf 'WARNING: Another firewall is running (%s). Skipping UFW activation.\n' "${loaded%% *}" >&2
        return
    fi

    printf '==> Enable and start ufw.service with existing rules. Remote access may be blocked.\n'
    if ! "$dry_run"; then
        sudo ufw enable
        sudo systemctl enable --now ufw.service
        sudo ufw status verbose
    fi
}

setup_connectivity() {
    local bluetooth_dir=$1 files loaded unit state addresses adapter
    local nm=missing bt=missing conflict= nm_state=inactive bt_state=inactive
    local units=(NetworkManager.service bluetooth.service systemd-networkd.service
        systemd-networkd.socket 'dhcpcd*.service' 'netctl*.service' 'dhclient*.service'
        'wpa_supplicant*@*.service' iwd.service connman.service)
    # Include managers scheduled for the next boot and running instances of
    # disabled templates. A D-Bus wpa_supplicant.service can be NM's backend.
    if ! files=$(systemctl list-unit-files --no-legend --no-pager "${units[@]}") ||
       ! loaded=$(systemctl list-units --plain --no-legend --no-pager --state=active,activating,reloading,deactivating,failed "${units[@]}"); then
        printf 'WARNING: Cannot inspect system services. Leaving networking and Bluetooth unchanged.\n' >&2
        return
    fi
    while read -r unit state _; do
        case $unit in
            NetworkManager.service) nm=$state ;;
            bluetooth.service) bt=$state ;;
            '') ;;
            *) case $state in disabled|masked*|static) ;; *) conflict=$unit ;; esac ;;
        esac
    done <<<"$files"
    while read -r unit _ state _; do
        case $unit in
            NetworkManager.service) nm_state=$state ;;
            bluetooth.service) bt_state=$state ;;
            '') ;;
            *) conflict=$unit ;;
        esac
    done <<<"$loaded"

    if [[ $nm == masked* ]]; then
        printf 'WARNING: NetworkManager.service is masked. Leaving it unchanged.\n' >&2
    elif [[ -n $conflict ]]; then
        printf 'WARNING: Found %s. Keeping existing networking. Kamimusubi Wi-Fi controls require NetworkManager.\n' "$conflict" >&2
    elif [[ $nm_state == active || $nm_state == activating || $nm_state == reloading ]]; then
        printf '==> Keeping existing NetworkManager configuration.\n'
    elif [[ $nm_state != inactive ]] || [[ $nm != disabled && $nm != enabled && ! ( $nm == missing && $dry_run == true ) ]] ||
         [[ -n ${SSH_CONNECTION:-}${SSH_CLIENT:-} ]] ||
         ! addresses=$(ip -o address show scope global) || [[ -n $addresses ]]; then
        printf 'WARNING: Cannot safely determine network ownership. Leaving NetworkManager unchanged.\n' >&2
    else
        printf '==> Enable and start NetworkManager.service.\n'
        "$dry_run" || sudo systemctl enable --now NetworkManager.service
    fi

    if [[ $bt == masked* ]]; then
        printf 'WARNING: bluetooth.service is masked. Leaving it unchanged.\n' >&2
        return
    fi
    for adapter in "$bluetooth_dir"/hci[0-9]*; do
        [[ -d $adapter ]] || continue
        if [[ $bt_state == failed || $bt_state == deactivating ]]; then
            printf 'WARNING: bluetooth.service is %s. Leaving it unchanged.\n' "$bt_state" >&2
        elif [[ $bt == disabled || ( $bt == missing && $dry_run == true ) ]]; then
            printf '==> Enable and start bluetooth.service.\n'
            "$dry_run" || sudo systemctl enable --now bluetooth.service
        elif [[ $bt == enabled && $bt_state == inactive ]]; then
            printf '==> Start bluetooth.service.\n'
            "$dry_run" || sudo systemctl start bluetooth.service
        else
            printf '==> Keeping existing Bluetooth configuration (%s).\n' "$bt"
        fi
        return
    done
    printf '==> No Bluetooth adapter detected. Skipping bluetooth.service.\n'
}

setup_desktop() {
    backup_theme_outputs
    stow_dotfiles
    if [[ -n $autologin_user ]]; then
        [[ $HOME/.zshenv -ef $repo/base/.zshenv &&
           $HOME/.config/zsh/.zprofile -ef $repo/base/.config/zsh/.zprofile ]] ||
            die 'The TTY1 startup files were not linked. Refusing to enable autologin.'
    fi
    kamimusubi init-config

    # Hyprland imports its palette before the user can select a wallpaper.
    # Stage the templates so existing colors and unrelated app configs survive.
    local file
    local theme_files=(
        .config/hypr/matugen/matugen-hyprland.lua
        .config/hypr/hyprlock/matugen/matugen-hyprlock.conf
        .config/kitty/matugen/colors-matugen.conf
        .cache/kamimusubi/theme.json
    )
    for file in "${theme_files[@]}"; do
        if [[ ! -e $HOME/$file && ! -L $HOME/$file ]]; then
            if [[ ! -d $work/theme ]]; then
                matugen -q -c "$repo/base/.config/matugen/config.toml" --prefix "$work/theme" color hex '#89b4fa' -m dark
            fi
            install -Dm644 "$work/theme$HOME/$file" "$HOME/$file"
        fi
    done

    systemctl --user daemon-reload
    systemctl --user enable "${services[@]}"
    setup_ufw
    setup_connectivity /sys/class/bluetooth
}

upstream=https://github.com/ry2x/Kamimusubi.git
for cmd in pacman pacman-conf makepkg sudo systemd-detect-virt readlink; do
    command -v "$cmd" >/dev/null || die "Required command not found: $cmd"
done
for pkg in "${local_packages[@]}" mikahayahi-system; do
    [[ -f packaging/$pkg/PKGBUILD ]] || die "Missing PKGBUILD for $pkg"
done

repos=$(pacman-conf --repo-list) || die 'Could not read pacman repositories.'
add_cachyos=false
if grep -Fxq cachyos <<<"$repos"; then
    printf '==> Using the configured [cachyos] repository.\n'
else
    add_cachyos=true
    for cmd in curl tar sha256sum; do
        command -v "$cmd" >/dev/null || die "Required command not found: $cmd"
    done
    printf '==> Download and verify %s, then run sudo ./cachyos-repo.sh\n' "$cachyos_url"
    printf 'WARNING: CachyOS installs its pacman build, changes /etc/pacman.conf and runs a system upgrade.\n'
fi
select_microcode /proc/cpuinfo
select_vulkan_drivers /sys/bus/pci/devices
select_packages
printf '==> Install via pacman: %s %s\n' "${build_tools[*]}" "${packages[*]}"
printf '==> Install via paru: %s\n' "${paru_packages[*]}"
printf '==> Build and install with dependencies: kamimusubi (%s) %s mikahayahi-system\n' "$upstream" "${local_packages[*]}"
autologin_user=
check_stow_later=false
if "$packages_only"; then
    printf '==> Skipping desktop setup and TTY1 autologin activation.\n'
    source "$repo/packaging/mikahayahi-system/autologin.sh"
    dropin=etc/systemd/system/getty@tty1.service.d/autologin.conf
    autologin_user=$(managed_autologin_user "/$dropin" "$repo/system/$dropin")
    if [[ -n $autologin_user ]]; then
        printf '==> Keeping the existing TTY1 autologin for %s.\n' "$autologin_user"
    fi
else
    check_desktop
    backup_root=${XDG_STATE_HOME:-$HOME/.local/state}/mikahayahi/backups
    check_theme_outputs
    if (( ${#theme_conflicts[@]} )); then
        printf '==> Matugen will replace these files at login. The installer will back them up under %s:\n' "$backup_root"
        printf '    %s\n' "${theme_conflicts[@]}"
    fi
    printf '==> Link base and nvim-yazi into %s, initialize Kamimusubi and missing theme files\n' "$HOME"
    printf '==> Enable for the next graphical session: %s\n' "${services[*]}"
    if "$dry_run"; then
        setup_ufw
        setup_connectivity /sys/class/bluetooth
    fi
    if command -v stow >/dev/null; then
        stow_dotfiles --simulate || die 'Resolve the Stow conflicts above and run again.'
    else
        check_stow_later=true
        printf '==> Check for dotfile conflicts after installing Stow.\n'
    fi
fi
if "$dry_run"; then
    exit 0
fi

work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
sudo -v
# The official script uses GCC for AMD CPU detection.
sudo pacman -S "${build_tools[@]}"
if "$check_stow_later"; then
    stow_dotfiles --simulate || die 'Resolve the Stow conflicts above and run again.'
fi
if "$add_cachyos"; then
    install_cachyos_repo
fi
sudo pacman -S "${packages[@]}"
paru -S "${paru_packages[@]}"

git clone --depth 1 "$upstream" "$work/Kamimusubi"
(cd "$work/Kamimusubi/packaging/kamimusubi" && makepkg -sif)
for pkg in "${local_packages[@]}"; do
    (cd "packaging/$pkg" && makepkg -sif)
done
if ! "$packages_only"; then
    setup_desktop
fi
# Configure autologin last, after all requested setup steps have succeeded.
(cd packaging/mikahayahi-system && MIKAHAYAHI_AUTOLOGIN_USER="$autologin_user" makepkg -sif)

if "$packages_only"; then
    printf 'Package installation complete. Skipped desktop setup.\n'
else
    printf '%s\n' 'Mikahayahi installed. Review your monitor settings before starting Hyprland.' \
        'The first Hyprland session will choose a wallpaper and initialize the theme automatically.'
fi

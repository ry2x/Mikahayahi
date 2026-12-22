# SPDX-License-Identifier: GPL-3.0-or-later

# Omitting a packaged drop-in removes it on upgrade. Only reproduce an exact
# match for our template, never infer a login account from the build user.
managed_autologin_user() {
    local path=$1 template=$2 user
    [[ -f $path ]] || return 0
    [[ $(pacman -Qqo "$path") == mikahayahi-system ]] || return 0
    user=$(sed -nE 's/^ExecStart=.* --autologin ([a-z_][a-z0-9_-]*) .*/\1/p' "$path")
    if [[ ! -L $path && $user =~ ^[a-z_][a-z0-9_-]*$ && $user != root ]] &&
        sed "s/@USER@/$user/g" "$template" | cmp -s - "$path"; then
        printf '%s\n' "$user"
    else
        printf 'Cannot safely reproduce the customized autologin drop-in: %s\n' "$path" >&2
        return 1
    fi
}

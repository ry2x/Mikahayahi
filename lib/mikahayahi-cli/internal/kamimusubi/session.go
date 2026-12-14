// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package kamimusubi

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
)

func localDir() string { return paths.Env("KAMIMUSUBI_DIR", paths.Home("Profile/Kamimusubi")) }
func IPC(args ...string) *exec.Cmd {
	if process.Available("kamimusubi") {
		return exec.Command("kamimusubi", append([]string{"ipc"}, args...)...)
	}
	return exec.Command("qs", append([]string{"ipc", "-p", localDir(), "call"}, args...)...)
}

func Shell(action string, args []string) error {
	if process.Available("kamimusubi") {
		return process.Exec(exec.Command("kamimusubi", append([]string{action}, args...)...))
	}
	switch action {
	case "reload":
		return process.Exec(IPC("shell", "reload"))
	case "restart":
		return process.Exec(exec.Command("systemctl", "--user", "restart", "kamimusubi.service"))
	case "status":
		return process.Exec(exec.Command("systemctl", "--user", "status", "kamimusubi.service", "--no-pager"))
	}
	return fmt.Errorf("install the kamimusubi package to use \"shell %s\"", action)
}

func Lock() error {
	// The chosen locker owns its fallback and timeout handling. Never retry
	// an accepted but unconfirmed lock through IPC.
	if process.Available("kamimusubi") {
		return process.Exec(exec.Command("kamimusubi", "lock"))
	}
	script := filepath.Join(localDir(), "scripts/launch-lock.sh")
	if paths.File(script) {
		return process.Exec(exec.Command("bash", script, localDir()))
	}
	if !process.Available("hyprlock") {
		return fmt.Errorf("no session locker is installed")
	}
	if exec.Command("pidof", "hyprlock").Run() == nil {
		return process.Status(2)
	}
	return process.Exec(exec.Command("hyprlock"))
}

func Suspend() error {
	data, err := IPC("caffeine", "status").Output()
	state := strings.TrimSpace(string(data))
	if err != nil || state == "" {
		data, _ = os.ReadFile(filepath.Join(paths.Runtime(), "kamimusubi/caffeine-mode"))
		state = strings.TrimSpace(string(data))
	}
	notify := func(args ...string) {
		_ = exec.Command("notify-send", append([]string{"-a", "Mikahayahi", "-i", "system-suspend"}, args...)...).Run()
	}
	if state == "active" || state == "remote" {
		notify("Suspend prevented", "Caffeine ("+state+") is active in Kamimusubi.")
		return nil
	}
	notify("Suspending", "Requesting system suspend.")
	err = process.Run(exec.Command("systemctl", "suspend"))
	if err != nil {
		notify("-u", "critical", "Suspend failed", "systemctl suspend failed: "+err.Error())
	}
	return err
}

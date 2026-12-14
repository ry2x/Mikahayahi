// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package remote

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/kamimusubi"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
)

const service = "mikahayahi-sunshine.service"

var Actions = map[string]string{
	"start":           "Start Sunshine in standby mode",
	"stop":            "Stop Sunshine and restore local displays",
	"status":          "Show standby or streaming state",
	"restore":         "Restore displays without stopping Sunshine",
	"prepare":         "",
	"serve":           "",
	"enter":           "",
	"release":         "",
	"sync":            "",
	"wake":            "",
	"idle-off":        "",
	"idle-dim":        "",
	"idle-brightness": "",
	"idle-suspend":    "",
	"remove-output":   "",
}

func Known(action string) bool { _, ok := Actions[action]; return ok }

func controller() string {
	if p := os.Getenv("REMOTE_DESKTOP_BIN"); p != "" {
		return p
	}
	if p, err := exec.LookPath("mikahayahi-remote-desktop"); err == nil {
		return p
	}
	return filepath.Join(paths.Env("XDG_DATA_HOME", paths.Home(".local/share")), "ryprland-remote-desktop/ryprland-remote-desktop")
}

func Run(action string) error {
	notify := func(name string) { _ = kamimusubi.IPC("remote", name).Run() }
	switch action {
	case "start":
		if err := process.Run(exec.Command("systemctl", "--user", "import-environment", "WAYLAND_DISPLAY", "HYPRLAND_INSTANCE_SIGNATURE", "XDG_CURRENT_DESKTOP")); err != nil {
			return err
		}
		if err := process.Run(exec.Command("systemctl", "--user", "start", service)); err != nil {
			return err
		}
		fmt.Println("Remote desktop is ready in standby mode.")
		return nil
	case "stop":
		_ = process.Run(exec.Command("systemctl", "--user", "stop", service))
		notify("release")
	}
	binary := controller()
	if !process.Available(binary) {
		if action == "wake" || strings.HasPrefix(action, "idle-") {
			runtime, instance := os.Getenv("XDG_RUNTIME_DIR"), os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
			_, err := os.Stat(filepath.Join(runtime, "mikahayahi-remote-desktop-"+instance, "state.json"))
			if runtime == "" || instance == "" || os.IsNotExist(err) {
				return localIdle(action)
			}
		}
		return fmt.Errorf("remote desktop controller is unavailable. Run: mikahayahi pkg install remote-desktop")
	}
	bin, err := paths.BinDir()
	if err != nil {
		return err
	}
	cmd := func(name string) *exec.Cmd {
		c := exec.Command(binary, "--"+name)
		c.Env = append(os.Environ(), "REMOTE_DESKTOP_HOOK="+filepath.Join(bin, "mikahayahi-remote"))
		return c
	}
	switch action {
	case "stop":
		if err := process.Run(cmd("restore")); err != nil {
			return err
		}
		if err := process.Run(cmd("remove-output")); err != nil {
			return err
		}
		fmt.Println("Remote desktop stopped; local displays restored.")
		return nil
	case "enter":
		if err := process.Run(cmd("enter")); err != nil {
			return err
		}
		notify("enter")
		return nil
	case "release", "restore":
		notify("release")
	}
	return process.Exec(cmd(action))
}

func localIdle(action string) error {
	switch action {
	case "idle-dim":
		return process.Exec(kamimusubi.IPC("brightness", "dim"))
	case "idle-brightness":
		return process.Exec(kamimusubi.IPC("brightness", "restore"))
	case "idle-suspend":
		return kamimusubi.Suspend()
	}
	power := "disable"
	if action == "wake" {
		power = "enable"
	}
	c := exec.Command("hyprctl", "eval", "hl.dispatch(hl.dsp.dpms({ action = '"+power+"' }))")
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "ok" {
		return fmt.Errorf("Hyprland DPMS failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

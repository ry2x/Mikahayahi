// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package kamimusubi

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
)

func StartRecord(id string) error {
	c := IPC("launcher", "record", id)
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// Reap the intermediate child before replacing this process with the app.
// The app never inherits an IPC child or waits for Kamimusubi to respond.
func record(id string) {
	_ = exec.Command("/proc/self/exe", "__record-launch", id).Run()
}

func Launch(id string, args []string) error {
	path, err := exec.LookPath(args[0])
	if err != nil {
		return process.Status(127)
	}
	record(id)
	err = syscall.Exec(path, args, os.Environ())
	if err == syscall.ENOEXEC {
		// Bash's exec builtin also accepts executable text without a shebang.
		// Pass the file and arguments separately, never as a shell command.
		return process.Exec(exec.Command("/usr/bin/bash", append([]string{"--", path}, args[1:]...)...))
	}
	fmt.Fprintf(os.Stderr, "mikahayahi: cannot execute %s: %v\n", path, err)
	return process.Status(126)
}

func Browser() error {
	c := exec.Command("xdg-settings", "get", "default-web-browser")
	c.Stderr = os.Stderr
	data, err := c.Output()
	if err != nil {
		return err
	}
	id := strings.TrimSpace(string(data))
	if id == "" {
		return fmt.Errorf("no default browser configured")
	}
	if err = process.Run(exec.Command("gtk-launch", id)); err != nil {
		return err
	}
	record(id)
	return nil
}

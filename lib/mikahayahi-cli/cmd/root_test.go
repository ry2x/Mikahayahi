// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestArguments(t *testing.T) {
	for _, pair := range [][2]string{
		{"/usr/bin/mikahayahi-remote --status", "remote status"},
		{"mikahayahi remote -s", "remote start"},
		{"mikahayahi remote -t", "remote stop"},
		{"mikahayahi-remote --enter", "remote enter"},
		{"mikahayahi-theme bake-drawing --force", "theme bake-drawing --force"},
		{"mikahayahi ipc custom target --start", "ipc custom target --start"},
		{"mikahayahi launch app binary --help --stop", "launch app binary --help --stop"},
	} {
		if got := arguments(strings.Fields(pair[0])); !slices.Equal(got, strings.Fields(pair[1])) {
			t.Errorf("%s: got %q", pair[0], got)
		}
	}
}

func TestIPCCompletion(t *testing.T) {
	c := ipcCmd()
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "audio"}, {[]string{"audio"}, "micMute"}, {[]string{"panel", "toggle"}, "control-center"},
	} {
		choices, directive := c.ValidArgsFunction(c, tc.args, "")
		if directive != cobra.ShellCompDirectiveNoFileComp || !slices.Contains(choices, tc.want) {
			t.Errorf("%v: got %v", tc.args, choices)
		}
	}
	if err := c.Args(c, []string{"future", "action"}); err != nil {
		t.Fatal(err)
	}
}

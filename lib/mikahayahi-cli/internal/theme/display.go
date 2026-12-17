// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
)

var effects = strings.Fields(`photo-cutout slat-turn crop-relay sunlit-arcade paper-heart
 sand-mobius sand-donut sand-galaxy sand-bloom sand-maelstrom
 sand-murmuration sand-globe sand-helix sand-tornado
 ink-splash voronoi-shatter plasma-flow chromatic-bloom smoke
 heat-melt inkwell-drop zoom-blur-pull soft-warp-fade mosaic-tumble
 pixelfade-wave glitch pixelate iris morph crosswarp perlin directional-wipe fade`)

func (t *Theme) skwd(args ...string) *exec.Cmd {
	c := exec.Command("skwd-paper-v2", args...)
	if paths.File(t.palette) {
		c.Env = append(os.Environ(), "SKWD_PAPER_PALETTE="+t.palette)
	}
	return c
}

// Restore skips transitions at login. A failed skwd apply must not prevent
// palette generation and hooks from running.
func (t *Theme) Restore() error {
	return t.withLock(func(wp string) error {
		firstLogin := wp == ""
		if firstLogin {
			var err error
			wp, err = t.initialWallpaper("/usr/share/hypr")
			if err != nil {
				return fail("%v", err)
			}
		}
		if process.Available("skwd-paper-v2") {
			if paths.File(wp) {
				cmd := exec.Command("skwd-paper-v2", "apply", "*", wp, "--replace-all")
				cmd.Stderr = os.Stderr
				_ = cmd.Run()
			}
		} else if err := restoreAwww(wp, firstLogin); err != nil {
			return err
		}
		return t.refreshLocked(wp)
	})
}

func restoreAwww(wp string, firstLogin bool) error {
	// The daemon starts alongside the restore service. Try restore even if
	// it never answered a readiness probe.
	if process.Available("awww") {
		for range 30 {
			if exec.Command("awww", "query").Run() == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	if firstLogin {
		return process.Run(exec.Command("awww", "img", wp, "--transition-type", "none"))
	}
	return process.Run(exec.Command("awww", "restore"))
}

func (t *Theme) display(wp, prev string) {
	if !process.Available("skwd-paper-v2") {
		_ = exec.Command("awww", "img", wp, "--transition-type", "grow", "--transition-pos", "0.5,0.5", "--transition-fps", "60", "--transition-duration", "0.8").Run()
		return
	}
	if prev == wp || !paths.File(prev) {
		prev = ""
	}
	effect, duration := t.effect, t.duration
	if effect == "drawing" || effect == "drawing-rainbow" {
		if t.draw(wp, prev) {
			return
		}
		effect = "ink-splash"
	}
	if effect == "random" {
		effect = effects[rand.IntN(len(effects))]
	}
	if duration == 0 {
		switch effect {
		case "photo-cutout", "slat-turn", "crop-relay", "sunlit-arcade", "paper-heart", "none": // native duration
		default:
			if strings.HasPrefix(effect, "sand-") {
				duration = 1800
			} else {
				duration = 1400
			}
		}
	}
	args := []string{"apply", "*", wp, "--replace-all"}
	if effect != "none" {
		args = append(args, "--transition", "--effect", effect)
		if prev != "" {
			args = append(args, "--transition-from", prev)
		}
		if duration >= 50 && duration <= 10000 {
			args = append(args, "--duration-ms", strconv.Itoa(duration))
		}
	}
	_ = t.skwd(args...).Run()
}

func (t *Theme) draw(wp, prev string) bool {
	if !t.canDraw() {
		return false
	}
	sha, err := checksum(wp)
	if err != nil {
		return false
	}
	artifact, _, err := t.prepare(context.Background(), wp, sha, false)
	if err != nil {
		return false
	}
	out, err := exec.Command("skwd-paper-v2", "outputs").Output()
	var outputs []struct{ Name string }
	if err != nil || json.Unmarshal(out, &outputs) != nil {
		return false
	}
	ink := "plain"
	if t.effect == "drawing-rainbow" {
		ink = "rainbow"
	}
	transition := map[string]any{
		"effect": "drawing",
		"drawing": map[string]any{
			"artifact": artifact,
			"ink":      ink,
			"colours":  map[string][]int{"paper": {241, 238, 229}, "ink": {0, 0, 0}},
		},
	}
	if prev != "" {
		transition["from"] = prev
	}
	if t.duration >= 50 && t.duration <= 20000 {
		transition["duration_ms"] = t.duration
	}
	var assignments []map[string]any
	for _, output := range outputs {
		if output.Name == "" {
			continue
		}
		assignments = append(assignments, map[string]any{
			"outputs":    []string{output.Name},
			"source":     map[string]string{"kind": "static", "path": wp},
			"transition": transition,
		})
	}
	if len(assignments) == 0 {
		return false
	}
	data, err := json.Marshal(map[string]any{"replace_all": true, "assignments": assignments})
	if err != nil {
		return false
	}
	c := t.skwd("apply", "--manifest", "-")
	c.Stdin = bytes.NewReader(data)
	return c.Run() == nil
}

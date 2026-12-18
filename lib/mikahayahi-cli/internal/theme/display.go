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
		sel := t.selection(wp)
		if sel.Kind != "static" {
			return t.restoreMotion(sel)
		}
		wp = sel.Source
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

func (t *Theme) display(next, prev selection, drawSource string) error {
	if !process.Available("skwd-paper-v2") {
		if next.Kind != "static" {
			return fail("Video and Wallpaper Engine playback require skwd-paper-v2")
		}
		return exec.Command("awww", "img", next.Source, "--transition-type", "grow", "--transition-pos", "0.5,0.5", "--transition-fps", "60", "--transition-duration", "0.8").Run()
	}
	prevFrom := prev.Poster
	if prev.Source == next.Source || !paths.File(prevFrom) {
		prevFrom = ""
	}
	effect, duration := t.effect, t.duration
	if effect == "drawing" || effect == "drawing-rainbow" {
		if drawSource == "" {
			drawSource = next.Poster
		}
		if t.draw(next, prevFrom, drawSource) {
			return nil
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
	args := []string{"apply", "*", next.Source}
	if next.Kind != "static" {
		args = append(args, "--kind", next.Kind, "--mute", "true")
	}
	args = append(args, "--replace-all")
	if effect != "none" {
		args = append(args, "--transition", "--effect", effect)
		if prevFrom != "" {
			args = append(args, "--transition-from", prevFrom)
		}
		if duration >= 50 && duration <= 10000 {
			args = append(args, "--duration-ms", strconv.Itoa(duration))
		}
	}
	cmd := t.skwd(args...)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (t *Theme) draw(next selection, prevFrom, drawSource string) bool {
	if !t.canDraw() || drawSource == "" {
		return false
	}
	if resolved, err := canonical(drawSource); err == nil {
		drawSource = resolved
	}
	sha, err := checksum(drawSource)
	if err != nil {
		return false
	}
	artifact, _, err := t.prepare(context.Background(), drawSource, sha, false)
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
	if next.Kind != "static" {
		transition["drawing_source"] = drawSource
	}
	if prevFrom != "" {
		transition["from"] = prevFrom
	}
	if t.duration >= 50 && t.duration <= 20000 {
		transition["duration_ms"] = t.duration
	}
	var assignments []map[string]any
	for _, output := range outputs {
		if output.Name == "" {
			continue
		}
		assignment := map[string]any{
			"outputs":    []string{output.Name},
			"source":     map[string]string{"kind": next.Kind, "path": next.Source},
			"transition": transition,
		}
		if next.Kind != "static" {
			assignment["mute"] = true
		}
		assignments = append(assignments, assignment)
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
	c.Stderr = os.Stderr
	return c.Run() == nil
}

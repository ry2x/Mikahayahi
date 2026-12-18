// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package wallpaper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
	"golang.org/x/image/webp"
)

func cacheDir() string {
	return filepath.Join(paths.Env("XDG_CACHE_HOME", paths.Home(".cache")), "mikahayahi/wallpapers")
}
func (i Item) cache(ext string) string { return filepath.Join(cacheDir(), i.key+ext) }
func ready(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular() && st.Size() > 0
}
func (i *Item) cached() {
	i.Thumbnail = nil
	i.Poster = nil
	if file := i.cache(".webp"); ready(file) {
		i.Thumbnail = &file
	}
	if file := i.cache(".png"); i.Kind == "static" {
		src := i.Source
		i.Poster = &src
	} else if ready(file) {
		i.Poster = &file
	}
}

func (i Item) hasImage(poster bool) bool {
	if poster {
		return i.Poster != nil
	}
	return i.Thumbnail != nil
}

// Worker reuses a single offscreen renderer across requests in one CLI batch.
type Worker struct {
	cmd    *exec.Cmd
	input  io.WriteCloser
	output *json.Decoder
}

func (w *Worker) Close() {
	if w.cmd != nil {
		w.input.Close()
		_ = w.cmd.Process.Kill()
		_ = w.cmd.Wait()
		*w = Worker{}
	}
}

func (w *Worker) start() error {
	cmd := exec.Command("skwd-paper-v2", "capture-scenes")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	w.cmd = cmd
	w.input = in
	w.output = json.NewDecoder(out)
	return nil
}

func (w *Worker) capture(source, dest string) error {
	if w.cmd == nil {
		if err := w.start(); err != nil {
			return err
		}
	}
	proc := w.cmd.Process
	timer := time.AfterFunc(30*time.Second, func() { _ = proc.Kill() })
	defer timer.Stop()
	err := json.NewEncoder(w.input).Encode(map[string]string{"source": source, "destination": dest})
	var reply struct {
		Source string
		Error  json.RawMessage
	}
	if err == nil {
		err = w.output.Decode(&reply)
	}
	if err == nil && (reply.Source != source || string(reply.Error) != "null") {
		err = fmt.Errorf("capture failed for %s: %s", source, reply.Error)
	}
	if err != nil {
		w.Close()
		return err
	}
	return validate(dest, true)
}

func validate(path string, poster bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if poster {
		_, err = png.Decode(f)
	} else {
		_, err = webp.Decode(f)
	}
	return err
}

func convert(source, dest string, poster bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	args := []string{source, "-s", "520x320", "--smartcrop", "attention", "-o", dest + "[Q=84,strip]"}
	if poster {
		args = []string{source, "-s", "1920x1080", "-o", dest}
	}
	if err := exec.CommandContext(ctx, "vipsthumbnail", args...).Run(); err != nil {
		if poster {
			return fmt.Errorf("preview conversion: %v", err)
		}
		if err := exec.CommandContext(ctx, "vipsthumbnail", source, "-s", "520x320", "-o", dest+"[Q=84,strip]").Run(); err != nil {
			return fmt.Errorf("thumbnail conversion: %v", err)
		}
	}
	return validate(dest, poster)
}

func (w *Worker) generate(i *Item, tmp string, poster bool) error {
	if poster {
		if err := w.capture(i.Source, tmp); err != nil {
			if i.preview == "" {
				return err
			}
			if e := convert(i.preview, tmp, true); e != nil {
				return errors.Join(err, e)
			}
		}
	} else {
		if i.ProjectType == "scene" && i.preview != "" {
			if err := convert(i.preview, tmp, false); err == nil {
				return nil
			}
		}
		if i.Poster == nil {
			if err := w.publish(i, true); err != nil {
				return err
			}
		}
		return convert(*i.Poster, tmp, false)
	}
	return nil
}

// A poster is uncropped and can survive a cleared cache once selected.
// A scene's bundled preview may supply its card without capturing the scene.
func (w *Worker) publish(i *Item, poster bool) error {
	ext := ".webp"
	if poster {
		ext = ".png"
	}
	tmp, err := os.CreateTemp(cacheDir(), ".render-*"+ext)
	if err != nil {
		return err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	if err = w.generate(i, tmp.Name(), poster); err != nil {
		return err
	}
	if !i.Unchanged() {
		return fmt.Errorf("source changed while rendering %s", i.Source)
	}
	if err = os.Rename(tmp.Name(), i.cache(ext)); err != nil {
		return err
	}
	i.cached()
	if !i.hasImage(poster) {
		return fmt.Errorf("cache disappeared while rendering %s", i.Source)
	}
	return nil
}

func (i Item) Unchanged() bool {
	current, err := Resolve(i.Source)
	return err == nil && current.key == i.key
}

func (w *Worker) Ensure(i *Item, poster bool) error {
	if i.hasImage(poster) {
		return nil
	}
	if err := os.MkdirAll(cacheDir(), 0700); err != nil {
		return err
	}
	// Serialize expensive decodes across selectors. Never take the theme lock here.
	lock, err := os.OpenFile(filepath.Join(cacheDir(), "lock"), os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	i.cached()
	if i.hasImage(poster) {
		return nil
	}
	failed := i.cache(".failed")
	if !poster {
		if st, err := os.Stat(failed); err == nil && time.Since(st.ModTime()) < 15*time.Second {
			return fmt.Errorf("thumbnail failed recently, retry in a few seconds")
		}
	}
	err = w.publish(i, poster)
	if !poster && err != nil {
		_ = os.WriteFile(failed, nil, 0600)
	}
	return err
}

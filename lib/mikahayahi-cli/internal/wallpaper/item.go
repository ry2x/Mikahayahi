// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

// Package wallpaper resolves media without starting a renderer or downloading files.
package wallpaper

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/paths"
)

var Images = []string{"png", "jpg", "jpeg", "webp", "jxl"}
var Videos = []string{"mp4", "webm", "mkv", "mov"}

type Item struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Kind        string  `json:"kind"`
	ProjectType string  `json:"projectType,omitempty"`
	Source      string  `json:"source"`
	Thumbnail   *string `json:"thumbnail"`
	Poster      *string `json:"poster"`
	preview     string
	inputs      []string
	key         string
}

// Revision covers the project, its dependencies and the media used for capture.
func (i Item) Revision() string { return i.key }

func WorkshopDir() string {
	return filepath.Join(paths.Env("XDG_DATA_HOME", paths.Home(".local/share")), "mikahayahi/wallpapers/workshop")
}

// Follow links before cleaning "..", including in user-supplied roots.
func Canonical(path string) (string, error) {
	real, err := filepath.EvalSymlinks(paths.ExpandHome(path))
	if err != nil {
		return "", err
	}
	return filepath.Abs(real)
}

func numericID(value string) (string, error) {
	n, err := strconv.ParseUint(value, 10, 64)
	if err != nil || n == 0 {
		return "", fmt.Errorf("invalid Workshop ID %q", value)
	}
	return strconv.FormatUint(n, 10), nil
}

func fileKind(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
	if slices.Contains(Images, ext) {
		return "static"
	}
	if slices.Contains(Videos, ext) {
		return "video"
	}
	return ""
}

func Resolve(input string) (Item, error) {
	if raw, ok := strings.CutPrefix(input, "workshop:"); ok {
		id, err := numericID(raw)
		if err != nil {
			return Item{}, err
		}
		input = filepath.Join(WorkshopDir(), id)
	}
	source, err := Canonical(input)
	if err != nil {
		return Item{}, err
	}
	if strings.ContainsAny(source, "\r\n") {
		return Item{}, fmt.Errorf("line break in wallpaper path")
	}
	info, err := os.Stat(source)
	if err != nil {
		return Item{}, err
	}
	item := Item{ID: source, Title: filepath.Base(source), Source: source}
	if info.IsDir() {
		item.Kind = "we"
		if id, err := numericID(item.Title); err == nil && id == item.Title {
			if root, err := Canonical(WorkshopDir()); err == nil && filepath.Dir(source) == root {
				item.ID = "workshop:" + id
			}
		}
		if err := item.project(); err != nil {
			return Item{}, fmt.Errorf("%s: %w", source, err)
		}
	} else {
		item.Kind = fileKind(source)
		if !info.Mode().IsRegular() || item.Kind == "" {
			return Item{}, fmt.Errorf("unsupported wallpaper: %s", source)
		}
		item.inputs = []string{source}
	}
	hash := sha256.New()
	fmt.Fprintf(hash, "v1:%s\x00", source)
	for _, path := range item.inputs {
		st, err := os.Stat(path)
		if err != nil {
			return Item{}, err
		}
		fmt.Fprintf(hash, "%s\x00%d:%d\n", path, st.Size(), st.ModTime().UnixNano())
	}
	item.key = fmt.Sprintf("%x", hash.Sum(nil))
	item.cached()
	return item, nil
}

func projectFile(root, name string) (string, error) {
	if filepath.IsLocal(name) && !slices.Contains(strings.Split(name, "/"), "..") {
		path, err := Canonical(filepath.Join(root, name))
		if err == nil && strings.HasPrefix(path, root+"/") && paths.File(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("missing or unsafe project file %q", name)
}

type project struct {
	Title, Type, File, Preview string
	Dependency                 json.RawMessage
	Preset                     map[string]json.RawMessage
}

func readProject(root string) (project, string, error) {
	var p project
	path, err := projectFile(root, "project.json")
	if err != nil {
		return p, "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return p, "", err
	}
	defer f.Close()
	const limit = 16 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return p, "", err
	}
	if len(data) > limit {
		return p, "", fmt.Errorf("project.json exceeds 16 MiB")
	}
	err = json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &p)
	return p, path, err
}

func (i *Item) project() error {
	dir := i.Source
	seen := map[string]bool{}
	for {
		if len(seen) >= 32 || seen[dir] {
			return fmt.Errorf("cyclic or too deep preset dependency")
		}
		seen[dir] = true
		p, meta, err := readProject(dir)
		if err != nil {
			return err
		}
		i.inputs = append(i.inputs, meta)
		if dir == i.Source && p.Title != "" {
			i.Title = p.Title
		}
		if i.preview == "" {
			for _, name := range []string{p.Preview, "preview.jpg", "preview.png", "preview.gif", "preview.webp", "preview.jpeg"} {
				ext := strings.ToLower(filepath.Ext(name))
				if fileKind(name) != "static" && ext != ".gif" {
					continue
				}
				if path, err := projectFile(dir, name); err == nil {
					i.preview = path
					i.inputs = append(i.inputs, path)
					break
				}
			}
		}
		if len(p.Dependency) > 0 || p.Preset != nil {
			id, err := numericID(strings.Trim(string(p.Dependency), `"`))
			if err != nil || p.Preset == nil {
				return fmt.Errorf("invalid preset dependency")
			}
			path := filepath.Join(filepath.Dir(i.Source), id)
			next, err := Canonical(path)
			if err != nil || next != path {
				return fmt.Errorf("missing or unsafe Workshop dependency %s", id)
			}
			dir = next
			continue
		}
		i.ProjectType = strings.ToLower(p.Type)
		switch i.ProjectType {
		case "video":
		case "scene":
			p.File = "scene.pkg"
			if !paths.File(filepath.Join(dir, p.File)) {
				p.File = "gifscene.pkg"
			}
		default:
			return fmt.Errorf("unsupported Wallpaper Engine type %q", p.Type)
		}
		media, err := projectFile(dir, p.File)
		if err != nil {
			return err
		}
		i.inputs = append(i.inputs, media)
		return nil
	}
}

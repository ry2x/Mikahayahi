// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package wallpaper

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Scan keeps the spelling of symlink paths for the legacy Drawing command.
type Scan struct {
	Root       string
	Files      []string
	Incomplete bool
}

func ScanDirectory(root string, imagesOnly bool) (Scan, error) {
	real, err := Canonical(root)
	if err != nil {
		return Scan{}, err
	}
	scan := Scan{Root: real}
	active := map[string]bool{}
	// A broad library root (such as $HOME) may include our own generated
	// images or a download still in progress. Ignore them even via symlinks.
	cache, _ := Canonical(cacheDir())
	staging, _ := Canonical(filepath.Join(filepath.Dir(WorkshopDir()), ".workshop-staging"))
	skip := func(err error) {
		scan.Incomplete = true
		fmt.Fprintln(os.Stderr, "mikahayahi: skipping wallpaper entry:", err)
	}
	var walk func(string) error
	walk = func(path string) error {
		dir, err := Canonical(path)
		if err != nil {
			return err
		}
		if active[dir] {
			return fmt.Errorf("directory cycle at %s", path)
		}
		if dir == cache || dir == staging {
			return nil
		}
		if _, err := os.Lstat(filepath.Join(dir, "project.json")); err == nil {
			if !imagesOnly {
				scan.Files = append(scan.Files, path)
			}
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		active[dir] = true
		defer delete(active, dir)
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			file := filepath.Join(path, entry.Name())
			info, err := os.Stat(file)
			if err != nil {
				skip(err)
				continue
			}
			if info.IsDir() {
				if err := walk(file); err != nil {
					skip(err)
				}
			} else if k := fileKind(file); info.Mode().IsRegular() && (k == "static" || k == "video" && !imagesOnly) {
				scan.Files = append(scan.Files, file)
			}
		}
		return nil
	}
	err = walk(real)
	slices.Sort(scan.Files)
	return scan, err
}

func List(dir string) ([]Item, error) {
	items := []Item{}
	seen := map[string]bool{}
	add := func(path string) {
		item, err := Resolve(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "mikahayahi: skipping wallpaper:", err)
			return
		}
		if !seen[item.ID] {
			items = append(items, item)
			seen[item.ID] = true
		}
	}
	scan, localErr := ScanDirectory(dir, false)
	for _, path := range scan.Files {
		add(path)
	}
	entries, err := os.ReadDir(WorkshopDir())
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, entry := range entries {
		if _, err := numericID(entry.Name()); err == nil && entry.IsDir() {
			add("workshop:" + entry.Name())
		}
	}
	if localErr != nil && !os.IsNotExist(localErr) {
		if len(items) == 0 {
			return nil, localErr
		}
		fmt.Fprintln(os.Stderr, "mikahayahi:", localErr)
	}
	return items, nil
}

func Add(dir, input string, link bool) (Item, error) {
	item, err := Resolve(input)
	if err != nil {
		return Item{}, err
	}
	if item.Kind == "we" && !link {
		return Item{}, fmt.Errorf("use --link for Wallpaper Engine directories")
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return Item{}, err
	}
	root, err := Canonical(dir)
	if err != nil {
		return Item{}, err
	}
	if item.Kind == "we" && (root == item.Source || strings.HasPrefix(root, item.Source+"/")) {
		return Item{}, fmt.Errorf("cannot link a project into itself")
	}
	dst := filepath.Join(root, filepath.Base(item.Source))
	if info, err := os.Stat(dst); err == nil {
		if src, err := os.Stat(item.Source); err == nil && os.SameFile(info, src) {
			return item, nil
		}
	}
	if link {
		err = os.Symlink(item.Source, dst)
	} else {
		err = copyFile(item.Source, dst)
	}
	if err != nil {
		return Item{}, err
	}
	return Resolve(dst)
}

// Link the completed temporary file without overwriting a concurrent import.
func copyFile(source, dest string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dest), ".import-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	_, err = io.Copy(out, in)
	if err = errors.Join(err, out.Close()); err != nil {
		return err
	}
	return os.Link(out.Name(), dest)
}

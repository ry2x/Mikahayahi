// SPDX-FileCopyrightText: 2026 Ry2X
// SPDX-License-Identifier: GPL-3.0-or-later

package wallpaper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/ry2x/Mikahayahi/lib/mikahayahi-cli/internal/process"
	"golang.org/x/sys/unix"
)

const (
	workshopAppID        = "431960"
	maxSteamOutputBytes  = 1 << 20
	maxWorkshopTreeDepth = 64
)

var (
	workshopTimeout   = 10 * time.Minute
	workshopRenameat2 = unix.Renameat2
	workshopResolve   = Resolve
)

// ParseWorkshopID extracts and normalizes a Wallpaper Engine Workshop item ID
// from a positive uint64 decimal string or a Steam Community Workshop URL.
func ParseWorkshopID(input string) (string, error) {
	if input == "" || strings.ContainsAny(input, " \t\r\n") {
		return "", fmt.Errorf("invalid Workshop URL or ID")
	}
	if !strings.Contains(input, "://") {
		return numericID(input)
	}
	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("invalid Workshop URL: %w", err)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", fmt.Errorf("unsupported Workshop URL scheme %q", u.Scheme)
	}
	if u.User != nil {
		return "", fmt.Errorf("Workshop URL must not contain credentials")
	}
	if strings.ToLower(u.Host) != "steamcommunity.com" {
		return "", fmt.Errorf("unsupported Workshop URL host %q", u.Host)
	}
	switch u.EscapedPath() {
	case "/sharedfiles/filedetails", "/sharedfiles/filedetails/",
		"/workshop/filedetails", "/workshop/filedetails/":
	default:
		return "", fmt.Errorf("unsupported Workshop URL path %q", u.EscapedPath())
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", fmt.Errorf("invalid Workshop URL query: %w", err)
	}
	var ids, appids []string
	for key, values := range query {
		switch strings.ToLower(key) {
		case "id":
			ids = append(ids, values...)
		case "appid":
			appids = append(appids, values...)
		}
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("Workshop URL is missing an id parameter")
	}
	if len(ids) > 1 {
		return "", fmt.Errorf("Workshop URL contains duplicate id parameters")
	}
	if len(appids) > 1 {
		return "", fmt.Errorf("Workshop URL contains duplicate appid parameters")
	}
	if len(appids) == 1 && appids[0] != workshopAppID {
		return "", fmt.Errorf("Workshop URL appid must be %s", workshopAppID)
	}
	return numericID(ids[0])
}

func parseUpdateID(input string) (string, error) {
	if raw, ok := strings.CutPrefix(input, "workshop:"); ok {
		return numericID(raw)
	}
	return numericID(input)
}

// ParseWorkshopRef accepts a positive numeric Workshop ID or a "workshop:<ID>" reference.
func ParseWorkshopRef(input string) (string, error) {
	return parseUpdateID(input)
}

func resolveSteamUser(user string) (string, error) {
	if user == "" {
		user = os.Getenv("MIKAHAYAHI_STEAM_USER")
	}
	if user == "" {
		return "", fmt.Errorf("Steam account name is required (use --user or MIKAHAYAHI_STEAM_USER)")
	}
	if strings.EqualFold(user, "anonymous") {
		return "", fmt.Errorf("anonymous Steam login is not supported; use an account that owns Wallpaper Engine")
	}
	if !validSteamUser(user) {
		return "", fmt.Errorf("invalid Steam account name (pass a username only, without passwords or spaces)")
	}
	return user, nil
}

func validSteamUser(user string) bool {
	if len(user) == 0 || len(user) > 64 {
		return false
	}
	for i := 0; i < len(user); i++ {
		b := user[i]
		isAlphaNum := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
		if i == 0 {
			if !isAlphaNum && b != '_' {
				return false
			}
			continue
		}
		if !isAlphaNum && b != '_' && b != '-' && b != '.' && b != '@' {
			return false
		}
	}
	return true
}

func FetchWorkshop(input, user string) (Item, error) {
	id, err := ParseWorkshopID(input)
	if err != nil {
		return Item{}, err
	}
	return withWorkshopLock(func(workshopRoot string) (Item, error) {
		dst := filepath.Join(workshopRoot, id)
		if st, err := os.Lstat(dst); err == nil {
			if !st.IsDir() {
				return Item{}, fmt.Errorf("existing Workshop path %s is not a directory", dst)
			}
			item, err := Resolve("workshop:" + id)
			if err != nil {
				return Item{}, fmt.Errorf("existing Workshop item %s is invalid: %w", id, err)
			}
			if item.ID != "workshop:"+id {
				return Item{}, fmt.Errorf("existing Workshop item %s resolved unexpectedly", id)
			}
			return item, nil
		} else if !os.IsNotExist(err) {
			return Item{}, err
		}

		account, err := resolveSteamUser(user)
		if err != nil {
			return Item{}, err
		}
		return stageWorkshopDownload(id, account, workshopRoot, func(stagedItem string, _ func()) (Item, error) {
			if err := workshopRenameat2(unix.AT_FDCWD, stagedItem, unix.AT_FDCWD, dst, unix.RENAME_NOREPLACE); err != nil {
				return Item{}, fmt.Errorf("publish Workshop item %s: %w", id, err)
			}
			return workshopResolve("workshop:" + id)
		})
	})
}

func UpdateWorkshop(input, user string) (Item, error) {
	id, err := parseUpdateID(input)
	if err != nil {
		return Item{}, err
	}
	return withWorkshopLock(func(workshopRoot string) (Item, error) {
		dst := filepath.Join(workshopRoot, id)
		st, err := os.Lstat(dst)
		if err != nil {
			if os.IsNotExist(err) {
				return Item{}, fmt.Errorf("Workshop item %s is not downloaded; use fetch first", id)
			}
			return Item{}, err
		}
		if !st.IsDir() {
			return Item{}, fmt.Errorf("existing Workshop path %s is not a directory", dst)
		}
		account, err := resolveSteamUser(user)
		if err != nil {
			return Item{}, err
		}
		return stageWorkshopDownload(id, account, workshopRoot, func(stagedItem string, preserveStage func()) (Item, error) {
			if err := workshopRenameat2(unix.AT_FDCWD, stagedItem, unix.AT_FDCWD, dst, unix.RENAME_EXCHANGE); err != nil {
				return Item{}, fmt.Errorf("replace Workshop item %s: %w", id, err)
			}
			item, err := workshopResolve("workshop:" + id)
			if err != nil {
				if rollbackErr := workshopRenameat2(unix.AT_FDCWD, dst, unix.AT_FDCWD, stagedItem, unix.RENAME_EXCHANGE); rollbackErr != nil {
					preserveStage()
					return Item{}, fmt.Errorf("verify updated Workshop item %s failed (%w) and rollback failed (%v); previous version preserved at %s", id, err, rollbackErr, stagedItem)
				}
				return Item{}, fmt.Errorf("verify updated Workshop item %s: %w", id, err)
			}
			return item, nil
		})
	})
}

// RemoveWorkshop deletes a downloaded Workshop item and its cached thumbnails/poster.
// It refuses to remove an item that another downloaded Workshop preset depends on.
func RemoveWorkshop(input string) (string, error) {
	id, err := parseUpdateID(input)
	if err != nil {
		return "", err
	}
	err = withWorkshopDirLock(func(workshopRoot string) error {
		dst := filepath.Join(workshopRoot, id)
		st, err := os.Lstat(dst)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("Workshop item %s is not downloaded", id)
			}
			return err
		}
		if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
			return fmt.Errorf("existing Workshop path %s is not a directory", dst)
		}
		if dep, err := findWorkshopDependent(workshopRoot, id); err != nil {
			return err
		} else if dep != "" {
			return fmt.Errorf("cannot remove Workshop item %s: required by Workshop preset %s", id, dep)
		}

		// Snapshot cache paths before deleting the source directory.
		var cacheFiles []string
		if item, err := Resolve("workshop:" + id); err == nil && item.key != "" {
			cacheFiles = []string{
				item.cache(".webp"),
				item.cache(".png"),
				item.cache(".failed"),
			}
		}

		removeTree(dst)
		if _, err := os.Lstat(dst); err == nil {
			return fmt.Errorf("failed to remove Workshop item %s", id)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("verify removal of Workshop item %s: %w", id, err)
		}

		for _, file := range cacheFiles {
			_ = os.Remove(file)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return "workshop:" + id, nil
}

func findWorkshopDependent(workshopRoot, targetID string) (string, error) {
	entries, err := os.ReadDir(workshopRoot)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == targetID || !entry.IsDir() {
			continue
		}
		if _, err := numericID(name); err != nil {
			continue
		}
		dir := filepath.Join(workshopRoot, name)
		st, err := os.Lstat(dir)
		if err != nil || st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
			continue
		}
		p, _, err := readProject(dir)
		if err != nil || (len(p.Dependency) == 0 && p.Preset == nil) {
			continue
		}
		depID, err := numericID(strings.Trim(string(p.Dependency), `"`))
		if err == nil && depID == targetID {
			return name, nil
		}
	}
	return "", nil
}

// Serialize SteamCMD downloads and removals with a dedicated lock outside the theme and cache locks.
func withWorkshopDirLock(fn func(workshopRoot string) error) error {
	dir := WorkshopDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	root, err := Canonical(dir)
	if err != nil {
		return err
	}
	if strings.ContainsAny(root, "\r\n") {
		return fmt.Errorf("line break in Workshop directory path")
	}
	lockPath := filepath.Join(filepath.Dir(root), "workshop.lock")
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return fn(root)
}

func withWorkshopLock(fn func(workshopRoot string) (Item, error)) (Item, error) {
	var item Item
	err := withWorkshopDirLock(func(workshopRoot string) error {
		var err error
		item, err = fn(workshopRoot)
		return err
	})
	return item, err
}

func stageWorkshopDownload(id, user, workshopRoot string, publish func(stagedItem string, preserveStage func()) (Item, error)) (Item, error) {
	if !process.Available("steamcmd") {
		return Item{}, fmt.Errorf("required command not found: steamcmd")
	}
	stageParent := filepath.Join(filepath.Dir(workshopRoot), ".workshop-staging")
	if err := os.MkdirAll(stageParent, 0700); err != nil {
		return Item{}, err
	}
	st, err := os.Lstat(stageParent)
	if err != nil {
		return Item{}, err
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
		return Item{}, fmt.Errorf("unsafe Workshop staging directory")
	}
	stage, err := os.MkdirTemp(stageParent, "item-"+id+"-*")
	if err != nil {
		return Item{}, err
	}
	keepStage := false
	defer func() {
		if !keepStage {
			removeTree(stage)
		}
	}()
	stage, err = filepath.Abs(stage)
	if err != nil {
		return Item{}, err
	}
	if err := runSteamCMD(id, user, stage); err != nil {
		return Item{}, err
	}
	stagedItem, err := validateStagedWorkshop(id, stage, workshopRoot)
	if err != nil {
		return Item{}, err
	}
	return publish(stagedItem, func() { keepStage = true })
}

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if rem := b.max - b.buf.Len(); rem > 0 {
		if len(p) > rem {
			p = p[:rem]
		}
		b.buf.Write(p)
	}
	return n, nil
}

func runSteamCMD(id, user, stage string) error {
	ctx, cancel := context.WithTimeout(context.Background(), workshopTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "steamcmd",
		"+force_install_dir", stage,
		"+login", user,
		"+workshop_download_item", workshopAppID, id,
		"+quit",
	)
	cmd.Stdin = nil
	out := &limitedBuffer{max: maxSteamOutputBytes}
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 5 * time.Second

	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("steamcmd timed out while downloading Workshop item %s", id)
	}
	return classifySteamCMDResult(id, err, out.buf.String())
}

func classifySteamCMDResult(id string, runErr error, output string) error {
	lower := strings.ToLower(output)
	var exitErr *exec.ExitError
	exitCode := 0
	if errors.As(runErr, &exitErr) {
		exitCode = exitErr.ExitCode()
	}
	if isSteamAuthFailure(lower, exitCode) {
		return fmt.Errorf("Steam login failed or session expired; run `steamcmd +login <user> +quit` in a terminal to sign in again")
	}
	if isSteamDownloadFailure(lower) {
		return fmt.Errorf("steamcmd failed to download Workshop item %s", id)
	}
	if runErr != nil {
		if exitCode > 0 {
			return fmt.Errorf("steamcmd failed to download Workshop item %s (exit status %d)", id, exitCode)
		}
		return fmt.Errorf("steamcmd failed to download Workshop item %s", id)
	}
	return nil
}

func isSteamAuthFailure(lower string, exitCode int) bool {
	if exitCode == 5 {
		return true
	}
	for _, marker := range []string{
		"invalid password",
		"account logon denied",
		"two-factor code",
		"steam guard code",
		"steam guard mobile",
		"enter steam guard",
		"no cached credentials",
		"cached credentials not found",
		"cached credentials expired",
		"cached credentials failed",
		"invalid cached credentials",
		"login failure",
		"logon denied",
		"not logged on",
		"failed with result code 5",
		"password:",
		"enter password",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	for _, line := range strings.Split(lower, "\n") {
		if strings.Contains(line, "logging in user") && strings.Contains(line, "failed") {
			return true
		}
		if strings.Contains(line, "cached credentials") &&
			(strings.Contains(line, "failed") || strings.Contains(line, "expired") ||
				strings.Contains(line, "missing") || strings.Contains(line, "invalid") ||
				strings.Contains(line, "denied") || strings.Contains(line, "error")) {
			return true
		}
	}
	return false
}

func isSteamDownloadFailure(lower string) bool {
	for _, marker := range []string{
		"error! download item",
		"failed (access denied)",
		"failed (file not found)",
		"failed (timeout)",
		"failed (failure)",
		"failed (no connection)",
		"failed (rate limit exceeded)",
		"failed (service unavailable)",
		"failed (disk full)",
	} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func validateStagedWorkshop(id, stage, workshopRoot string) (string, error) {
	cur := stage
	for _, part := range []string{"steamapps", "workshop", "content", workshopAppID, id} {
		cur = filepath.Join(cur, part)
		st, err := os.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return "", fmt.Errorf("downloaded Workshop item %s was not found in staging", id)
			}
			return "", err
		}
		if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
			return "", fmt.Errorf("unsafe path in staged Workshop item %s", id)
		}
	}
	if err := validateStagedTree(cur, 0); err != nil {
		return "", fmt.Errorf("invalid Workshop item %s: %w", id, err)
	}
	if err := validateStagedProject(id, cur, workshopRoot); err != nil {
		return "", fmt.Errorf("invalid Workshop item %s: %w", id, err)
	}
	return cur, nil
}

func validateStagedTree(dir string, depth int) error {
	if depth > maxWorkshopTreeDepth {
		return fmt.Errorf("directory nesting too deep")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "\r\n") {
			return fmt.Errorf("unsafe entry name %q", name)
		}
		path := filepath.Join(dir, name)
		st, err := os.Lstat(path)
		if err != nil {
			return err
		}
		mode := st.Mode()
		if mode&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink not allowed: %s", name)
		}
		if mode.IsDir() {
			if err := validateStagedTree(path, depth+1); err != nil {
				return err
			}
			continue
		}
		if !mode.IsRegular() {
			return fmt.Errorf("unsupported file type: %s", name)
		}
	}
	return nil
}

func validateStagedProject(id, stagedItem, workshopRoot string) error {
	p, _, err := readProject(stagedItem)
	if err != nil {
		return err
	}
	if p.Preview != "" && (!filepath.IsLocal(p.Preview) || slices.Contains(strings.Split(p.Preview, "/"), "..")) {
		return fmt.Errorf("unsafe preview path %q", p.Preview)
	}
	if len(p.Dependency) == 0 && p.Preset == nil {
		check := Item{Source: stagedItem}
		if err := check.project(); err != nil {
			return err
		}
		if len(check.inputs) == 0 {
			return fmt.Errorf("missing project media file")
		}
		media := check.inputs[len(check.inputs)-1]
		st, err := os.Stat(media)
		if err != nil {
			return err
		}
		if st.Size() == 0 {
			return fmt.Errorf("empty project media file %q", filepath.Base(media))
		}
		return nil
	}
	depID, err := numericID(strings.Trim(string(p.Dependency), `"`))
	if err != nil || p.Preset == nil {
		return fmt.Errorf("invalid preset dependency")
	}
	seen := map[string]bool{id: true}
	for {
		if len(seen) >= 32 || seen[depID] {
			return fmt.Errorf("cyclic or too deep preset dependency")
		}
		seen[depID] = true
		depPath := filepath.Join(workshopRoot, depID)
		next, err := Canonical(depPath)
		if err != nil || next != depPath {
			return fmt.Errorf("missing or unsafe Workshop dependency %s", depID)
		}
		dp, _, err := readProject(next)
		if err != nil {
			return fmt.Errorf("invalid Workshop dependency %s: %w", depID, err)
		}
		if len(dp.Dependency) > 0 || dp.Preset != nil {
			nextID, err := numericID(strings.Trim(string(dp.Dependency), `"`))
			if err != nil || dp.Preset == nil {
				return fmt.Errorf("invalid preset dependency in %s", depID)
			}
			depID = nextID
			continue
		}
		check := Item{Source: next}
		return check.project()
	}
}

func removeTree(root string) {
	if err := os.RemoveAll(root); err == nil {
		return
	}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(path, 0700)
		}
		return nil
	})
	_ = os.RemoveAll(root)
}

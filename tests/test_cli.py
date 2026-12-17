"""Black-box contracts for the package and its compatibility entry points."""
import fcntl
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time
import unittest

from cli_bin import CLI, HOOK, THEME


class CliTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.log = self.home / "calls"
        self.env = dict(HOME=tmp.name, PATH=tmp.name, XDG_RUNTIME_DIR=str(self.home / "runtime"))
        self.stub("kamimusubi")

    def stub(self, name, body=""):
        exe = self.home / name
        exe.write_text(f'#!/bin/sh\necho "{name} $*" >> "$HOME/calls"\n{body}\n')
        exe.chmod(0o755)

    def invoke(self, *args, code=0):
        p = subprocess.run(args, cwd=self.home, env=self.env, text=True,
                           timeout=5, capture_output=True)
        self.assertEqual(p.returncode, code, (args, p.stdout, p.stderr))
        return p.stdout

    def test_aliases(self):
        self.assertEqual(self.invoke(THEME, "status"), self.invoke(CLI, "theme", "status"))
        self.stub("mikahayahi-remote-desktop", 'echo "$REMOTE_DESKTOP_HOOK"; exit 7')
        for args in [(HOOK, "--status"), (CLI, "remote", "--status"), (CLI, "remote", "status")]:
            self.assertEqual(self.invoke(*args, code=7).strip(), str(HOOK))
        self.assertEqual(self.log.read_text().splitlines(), ["mikahayahi-remote-desktop --status"] * 3)

    def test_remote_sequence(self):
        self.stub("systemctl")
        self.stub("mikahayahi-remote-desktop")
        self.invoke(HOOK, "-s")
        self.invoke(CLI, "remote", "enter")
        self.invoke(HOOK, "--release")
        self.invoke(CLI, "remote", "stop")
        self.assertEqual(self.log.read_text().splitlines(), [
            "systemctl --user import-environment WAYLAND_DISPLAY HYPRLAND_INSTANCE_SIGNATURE XDG_CURRENT_DESKTOP",
            "systemctl --user start mikahayahi-sunshine.service",
            "mikahayahi-remote-desktop --enter", "kamimusubi ipc remote enter",
            "kamimusubi ipc remote release", "mikahayahi-remote-desktop --release",
            "systemctl --user stop mikahayahi-sunshine.service", "kamimusubi ipc remote release",
            "mikahayahi-remote-desktop --restore", "mikahayahi-remote-desktop --remove-output",
        ])

    def test_passthrough(self):
        self.stub("kamimusubi", 'printf "%s\\n" "$@"')
        args = ["ipc", "new-target", "action", "--help", "--", "two words", "$HOME"]
        self.assertEqual(self.invoke(CLI, *args).splitlines(), args)
        self.assertEqual(self.invoke(CLI, "shell", "dev", "two words").splitlines(), ["dev", "two words"])

    def test_cleanup_preview_finds_packaged_helper(self):
        (self.home / "bash").symlink_to("/usr/bin/bash")
        legacy = self.home / ".cache/rystal-shell"
        legacy.mkdir(parents=True)
        output = self.invoke(CLI, "cleanup-legacy")
        self.assertIn(f"[would remove] {legacy}", output)
        self.assertTrue(legacy.is_dir())

    def test_completion(self):
        for args, expected in [
            (["theme", ""], {"set", "random", "restore", "refresh", "status", "bake-drawing"}),
            (["remote", ""], {"start", "stop", "restore", "status"}),
            (["ipc", "audio", ""], {"up", "down", "mute", "micMute"}),
            (["pkg", "install", ""], {"cli", "system", "remote-desktop", "all"}),
            (["theme", "set", ""], {"png", "jpg", "jpeg", "jxl", "webp"}),
            (["theme", "bake-drawing", "--"], {"--force", "--prune", "--help"}),
        ]:
            output = self.invoke(CLI, "__complete", *args).splitlines()
            self.assertEqual({line.split("\t")[0] for line in output[:-1]}, expected)
        self.assertEqual(self.invoke(CLI, "__complete", "shell", "dev", "").strip(), ":16")
        self.assertFalse(self.log.exists())

    def test_cli_removal_protects_older_autologin_installations(self):
        self.stub("pacman")
        self.stub("sudo")
        for target in ("cli", "mikahayahi-cli"):
            self.invoke(CLI, "pkg", "remove", target, code=1)
        self.assertEqual(self.log.read_text().splitlines(), ["pacman -Qq mikahayahi-system"] * 2)
        self.stub("pacman", 'test "$2" = mikahayahi-cli')
        self.invoke(CLI, "pkg", "remove", "cli")
        self.assertEqual(self.log.read_text().splitlines()[-1], "sudo pacman -Rns mikahayahi-cli")

    def test_pkg(self):
        self.stub("pacman", 'echo "Version : 1"')
        self.stub("sudo")
        self.stub("makepkg", 'echo "$PWD" >> "$HOME/calls"')
        self.invoke(CLI, "pkg", "status", "cli")
        self.invoke(CLI, "pkg", "remove", "all")
        self.invoke(CLI, "pkg", "install", "unknown", code=1)
        self.invoke(CLI, "pkg", "install", "cli", code=1)
        folder = self.home / "source tree/packaging/mikahayahi-cli"
        folder.mkdir(parents=True)
        (folder / "PKGBUILD").touch()
        self.env["MIKAHAYAHI_REPO"] = str(folder.parents[1])
        self.invoke(CLI, "pkg", "install", "cli")
        self.assertEqual(self.log.read_text().splitlines(), [
            "pacman -Qi mikahayahi-cli", "pacman -Qq mikahayahi-remote-desktop",
            "pacman -Qq mikahayahi-system", "sudo pacman -Rns mikahayahi-remote-desktop mikahayahi-system",
            "makepkg -sif", str(folder),
        ])

    def test_symlink_before_parent_in_set_and_bake(self):
        directory = self.home / "images"
        (directory / "nested").mkdir(parents=True)
        (self.home / "link").symlink_to("images/nested")
        (self.home / "pic.png").write_bytes(b"wrong")
        wp = directory / "pic.png"
        wp.write_bytes(b"intended")
        self.stub("matugen")
        self.invoke(CLI, "theme", "set", "link/../pic.png")
        self.assertEqual(self.invoke(CLI, "theme", "status"), f"mode=dark\nwallpaper={wp}\n")
        self.env["SKWD_DRAWING_HOME"] = str(self.home)
        (self.home / "pack.json").touch()
        self.stub("skwd-wall-draw", 'echo "{}" > "$6/manifest.json"')
        for path in ("images", "link/..", "~/link/.."):
            self.invoke(CLI, "theme", "bake-drawing", "--prune", path)
            cache = self.home / ".cache/kamimusubi/skwd-drawing"
            self.assertEqual([p.name for p in cache.iterdir()], [hashlib.sha256(b"intended").hexdigest()])

    def test_partial_scan_keeps_usable_images_and_skips_pruning(self):
        directory = self.home / "images"
        directory.mkdir()
        (directory / "loop").symlink_to("loop")
        wp = directory / "usable.png"
        wp.touch()
        self.env.update(MIKAHAYAHI_WALLPAPER_DIR=str(directory), SKWD_DRAWING_HOME=str(self.home))
        self.stub("matugen")
        self.stub("skwd-wall-draw", 'echo "{}" > "$6/manifest.json"')
        (self.home / "pack.json").touch()
        stale = self.home / ".cache/kamimusubi/skwd-drawing" / ("a" * 64)
        stale.mkdir(parents=True)
        self.invoke(CLI, "theme", "random")
        self.assertIn(str(wp), self.invoke(CLI, "theme", "status"))
        self.assertIn("1 generated", self.invoke(CLI, "theme", "bake-drawing", "--prune"))
        self.assertTrue(stale.is_dir())
        self.invoke(CLI, "theme", "bake-drawing", "missing", code=1)

    def test_restore_serializes_display_and_theme_updates(self):
        a, b = self.home / "a.jpg", self.home / "b.jpg"
        a.touch()
        b.touch()
        state = self.home / ".local/state/mikahayahi/theme/current-wallpaper"
        state.parent.mkdir(parents=True)
        state.write_text(f"{a}\n")
        self.stub("matugen", 'echo "$2" > "$HOME/palette"')
        self.stub("skwd-paper-v2", """
if [ "$3" = "$HOME/a.jpg" ]; then
    : > "$HOME/ready"
    i=0
    while [ "$i" -lt 300 ] && [ ! -f "$HOME/resume" ]; do
        i=$((i + 1))
        /usr/bin/sleep 0.01
    done
fi
echo "$3" > "$HOME/display"
""")
        with subprocess.Popen([CLI, "theme", "restore"], env=self.env) as restore:
            try:
                for _ in range(200):
                    if (self.home / "ready").exists():
                        break
                    time.sleep(0.01)
                self.assertTrue((self.home / "ready").exists())
                lock = self.home / f"runtime/mikahayahi-theme-{os.getuid()}/lock"
                with lock.open() as f, self.assertRaises(BlockingIOError):
                    fcntl.flock(f, fcntl.LOCK_EX | fcntl.LOCK_NB)
                change = subprocess.Popen([CLI, "theme", "set", b], env=self.env)
            finally:
                (self.home / "resume").touch()
            with change:
                self.assertEqual(restore.wait(timeout=4), 0)
                self.assertEqual(change.wait(timeout=4), 0)
        for file in (state, self.home / "display", self.home / "palette"):
            self.assertEqual(file.read_text(), f"{b}\n")

    def test_first_restore_initializes_once_from_configured_directory(self):
        config = self.home / "settings.json"
        self.env["KAMIMUSUBI_CONFIG"] = str(config)
        config.write_text('{"wallpaper":{"directory":"~/my images"}}')
        wp = self.home / "my images/nested/photo.JPG"
        wp.parent.mkdir(parents=True)
        wp.touch()
        self.stub("skwd-paper-v2")
        self.stub("matugen")
        hooks = self.home / ".config/mikahayahi/theme-hooks.d"
        hooks.mkdir(parents=True)
        hook = hooks / "launcher"
        hook.write_text('#!/bin/sh\necho "$THEME_WALLPAPER" >> "$HOME/calls"\n')
        hook.chmod(0o755)
        self.invoke(CLI, "theme", "restore")
        self.assertEqual((self.home / ".local/share/bg").resolve(), wp)
        self.assertIn(f"wallpaper={wp}\n", self.invoke(CLI, "theme", "status"))
        config.write_text('{"wallpaper":{"directory":"~/other"}}')
        (self.home / "other").mkdir()
        (self.home / "other/new.png").touch()
        self.invoke(CLI, "theme", "restore")
        self.assertEqual(self.log.read_text().splitlines(), [
            f"skwd-paper-v2 apply * {wp} --replace-all",
            f"matugen image {wp} -m dark --source-color-index 0",
            str(wp),
        ] * 2)

    def test_first_restore_retries_after_failed_palette(self):
        self.env["MIKAHAYAHI_WALLPAPER_DIR"] = str(self.home)
        wp = self.home / "first.png"
        wp.touch()
        self.stub("awww")
        self.stub("matugen", "exit 1")
        self.invoke(CLI, "theme", "restore", code=1)
        self.assertFalse((self.home / ".local/share/bg").is_symlink())
        self.assertFalse((self.home / ".local/state/mikahayahi/theme/current-wallpaper").exists())
        self.stub("matugen")
        self.invoke(CLI, "theme", "restore")
        self.assertIn(f"awww img {wp} --transition-type none", self.log.read_text().splitlines())
        self.assertEqual((self.home / ".local/share/bg").resolve(), wp)

    def test_restore_skwd_without_transition(self):
        wp = self.home / "saved image.png"
        wp.touch()
        self.env["XDG_STATE_HOME"] = str(self.home / "state")
        state = self.home / "state/mikahayahi/theme/current-wallpaper"
        state.parent.mkdir(parents=True)
        state.write_text(f"{wp}\n")
        self.stub("skwd-paper-v2", "exit 1")
        self.stub("awww")
        self.stub("matugen")
        self.invoke(CLI, "theme", "restore")
        self.assertEqual(self.log.read_text().splitlines(), [
            f"skwd-paper-v2 apply * {wp} --replace-all",
            f"matugen image {wp} -m dark --source-color-index 0",
        ])

    def test_restore_awww_waits_and_uses_background_link(self):
        wp = self.home / "wallpaper.jpg"
        wp.touch()
        link = self.home / ".local/share/bg"
        link.parent.mkdir(parents=True)
        link.symlink_to(wp)
        self.stub("matugen")
        self.stub("awww", """
if [ "$1" = query ] && [ ! -f "$HOME/ready" ]; then
    : > "$HOME/ready"
    exit 1
fi""")
        self.invoke(CLI, "theme", "restore")
        self.assertEqual(self.log.read_text().splitlines(), [
            "awww query", "awww query", "awww restore",
            f"matugen image {wp} -m dark --source-color-index 0",
        ])

    def test_restore_awww_failure_stops_refresh(self):
        wp = self.home / "saved.png"
        wp.touch()
        state = self.home / ".local/state/mikahayahi/theme/current-wallpaper"
        state.parent.mkdir(parents=True)
        state.write_text(f"{wp}\n")
        self.stub("awww", 'if [ "$1" = restore ]; then exit 7; fi')
        self.stub("matugen")
        self.invoke(CLI, "theme", "restore", code=7)
        self.assertEqual(self.log.read_text().splitlines(), ["awww query", "awww restore"])

    def test_drawing_transition(self):
        self.stub("matugen")
        self.stub("skwd-wall-draw", 'echo "{}" > "$6/manifest.json"')
        self.stub("skwd-paper-v2", """
if [ "$1" = outputs ]; then
    echo '[{"name":"DP-1"},{"name":"DP-2"}]'
else
    /usr/bin/cat > "$HOME/request"
fi""")
        self.env["SKWD_DRAWING_HOME"] = str(self.home)
        (self.home / "pack.json").touch()
        state = self.home / "runtime/kamimusubi/wallpaper-transition.json"
        state.parent.mkdir(parents=True)
        state.write_text('{"transition":"drawing-rainbow","durationMs":12000}')
        wp = self.home / "日本語 image.png"
        wp.touch()
        self.invoke(THEME, "set", wp)
        payload = json.loads((self.home / "request").read_text())
        self.assertTrue(payload["replace_all"])
        self.assertEqual([row["outputs"] for row in payload["assignments"]], [["DP-1"], ["DP-2"]])
        transition = payload["assignments"][0]["transition"]
        self.assertEqual(transition["drawing"]["ink"], "rainbow")
        self.assertEqual(transition["duration_ms"], 12000)
        (self.home / "pack.json").unlink()
        self.invoke(CLI, "theme", "set", wp)
        self.assertIn("--effect ink-splash", self.log.read_text())

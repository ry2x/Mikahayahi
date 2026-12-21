"""Test the launcher bridge without invoking real apps or a desktop session."""
import os
from pathlib import Path
import subprocess
import tempfile
import time
import unittest


from cli_bin import CLI


class KeybindLaunchTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(tmp.name)
        self.env = {"HOME": tmp.name, "PATH": tmp.name + os.pathsep + os.defpath}
        self.log = self.base / "history"
        self.stub("kamimusubi", 'echo "$*" >> "$HOME/history"')
        self.stub("example", """printf '%s\\n' "$@" > "$HOME/args" """)
        self.stub("xdg-settings", 'echo "$*" >> "$HOME/lookups"; echo org.example.Browser.desktop')
        self.stub("gtk-launch", 'echo "$*" > "$HOME/browser"; exit "${BROWSER_STATUS:-0}"')

    def stub(self, name, body):
        path = self.base / name
        path.write_text("#!/bin/sh\n" + body + "\n")
        path.chmod(0o755)

    def launch(self, *args, **settings):
        return subprocess.run([CLI, "launch", *args], env=self.env | settings, cwd=self.base,
                              capture_output=True, timeout=3).returncode

    def check_record(self, desktop_id):
        for _ in range(100):
            if self.log.exists() and self.log.stat().st_size:
                break
            time.sleep(0.01)
        self.assertEqual(self.log.read_text(), f"ipc launcher record {desktop_id}\n")

    def test_pass_arguments_and_record_once(self):
        self.assertEqual(self.launch("kitty", "example", "--title", "a b", "$HOME"), 0)
        self.assertEqual((self.base / "args").read_text(), "--title\na b\n$HOME\n")
        self.check_record("kitty")

    def test_executable_text_without_shebang(self):
        script = self.base / "plain text"
        script.write_text('printf "%s\\n" "$@" > "$HOME/args"\nexit 23\n')
        script.chmod(0o755)
        self.assertEqual(self.launch("plain", "./plain text", "--title", "a b", "$HOME"), 23)
        self.assertEqual((self.base / "args").read_text(), "--title\na b\n$HOME\n")
        self.check_record("plain")

    def test_missing_script_interpreter(self):
        (self.base / "example").write_text("#!/nonexistent/mikahayahi-interpreter\n")
        self.assertEqual(self.launch("bad", "example"), 126)

    def test_browser_uses_one_lookup(self):
        self.assertEqual(self.launch("--browser"), 0)
        self.assertEqual((self.base / "lookups").read_text(), "get default-web-browser\n")
        self.assertEqual((self.base / "browser").read_text(), "org.example.Browser.desktop\n")
        self.check_record("org.example.Browser.desktop")

    def test_missing_executable_and_failed_browser_do_not_count(self):
        self.assertEqual(self.launch("nothing", "nonexistent-keybind-command"), 127)
        self.assertEqual(self.launch("--browser", BROWSER_STATUS="1"), 1)
        self.assertFalse(self.log.exists())

    def test_ipc_failure_does_not_block_launch(self):
        self.stub("kamimusubi", "exit 1")
        self.assertEqual(self.launch("kitty", "example", "offline"), 0)
        self.assertEqual((self.base / "args").read_text(), "offline\n")

    def test_discord_tray_activation_and_fallback(self):
        script = Path(__file__).resolve().parents[1] / "base/.config/hypr/scripts/show-discord.sh"
        self.stub("mikahayahi", 'echo "mikahayahi $*"')
        self.stub("busctl", """
            case "$*" in
                *" list") echo "org.kde.StatusNotifierItem-12-1 12 sonora"
                          echo "$TRAY" ;;
                *" call "*) echo "$*"; exit "$STATUS" ;;
                *) exit 1 ;;
            esac
        """)
        tray = "org.kde.StatusNotifierItem-42-2 42 discord-phoenix"
        activate = ("--user --timeout=1s call org.kde.StatusNotifierItem-42-2 "
                    "/StatusNotifierItem org.kde.StatusNotifierItem Activate ii 0 0")
        launch = "mikahayahi launch discord discord"
        for item, status, expected in [
            (tray, "0", [activate]),
            ("", "0", [launch]),
            (tray, "1", [activate, launch]),
        ]:
            with self.subTest(item=item, status=status):
                result = subprocess.run([script], env=dict(self.env, TRAY=item, STATUS=status),
                                        capture_output=True, text=True, check=True, timeout=3)
                self.assertEqual(result.stdout.splitlines(), expected)

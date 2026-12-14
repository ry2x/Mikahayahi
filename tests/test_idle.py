"""Verify the hypridle actions and mikahayahi suspend without changing display power or suspending."""
from pathlib import Path
import subprocess
import tempfile
import unittest

BASE = Path(__file__).resolve().parents[1] / "base"
HOOK = BASE / ".local/bin/mikahayahi-remote"
MIKAHAYAHI = BASE / ".local/bin/mikahayahi"
ACTIONS = ["--idle-dim", "--idle-brightness", "--idle-off", "--wake", "--idle-suspend"]


class IdleTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.runtime = self.home / "runtime"
        self.runtime.mkdir()
        self.log = self.home / "calls"
        self.env = dict(HOME=tmp.name, XDG_RUNTIME_DIR=str(self.runtime), HYPRLAND_INSTANCE_SIGNATURE="test",
                        PATH=tmp.name, REMOTE_DESKTOP_BIN=str(self.home / "controller"))
        for name in ("bash", "dirname", "readlink", "tr"):
            (self.home / name).symlink_to("/usr/bin/" + name)
        (self.home / "mikahayahi").symlink_to(MIKAHAYAHI)
        self.stub("kamimusubi", 'if [[ $1 == ipc && $2 == caffeine && $3 == status ]]; then echo "${CAFFEINE:-inactive}"; fi')
        self.stub("systemctl", 'exit "${SYSTEMCTL_STATUS:-0}"')
        self.stub("notify-send")
        self.stub("hyprctl", 'echo "${REPLY:-ok}"')

    def stub(self, name, body=""):
        path = self.home / name
        path.write_text(f'#!/bin/bash\necho "{name} $*" >> "$HOME/calls"\n{body}\n')
        path.chmod(0o755)

    def invoke(self, action, code=0, **env):
        proc = subprocess.run([HOOK, action], env=self.env | env, cwd=self.home,
                              capture_output=True, text=True, timeout=3)
        self.assertEqual(proc.returncode, code, proc.stderr)

    def test_local_hooks(self):
        for action in ACTIONS:
            self.invoke(action)
        lines = self.log.read_text().splitlines()
        self.assertEqual(lines[:5], [
            "kamimusubi ipc brightness dim",
            "kamimusubi ipc brightness restore",
            "hyprctl eval hl.dispatch(hl.dsp.dpms({ action = 'disable' }))",
            "hyprctl eval hl.dispatch(hl.dsp.dpms({ action = 'enable' }))",
            "kamimusubi ipc caffeine status",
        ])
        self.assertEqual(lines[-1], "systemctl suspend")

    def test_caffeine_prevents_automatic_suspend(self):
        for mode in ("active", "remote"):
            self.invoke("--idle-suspend", CAFFEINE=mode)
        self.assertNotIn("systemctl suspend", self.log.read_text())

    def test_suspend_falls_back_to_runtime_caffeine_state(self):
        state = self.runtime / "kamimusubi/caffeine-mode"
        state.parent.mkdir(parents=True)
        state.write_text("remote\n")
        self.stub("kamimusubi", "exit 1")
        self.invoke("--idle-suspend")
        self.assertNotIn("systemctl suspend", self.log.read_text())

    def test_suspend_failure_propagates_status(self):
        self.invoke("--idle-suspend", code=1, SYSTEMCTL_STATUS="1")
        lines = self.log.read_text().splitlines()
        self.assertIn("systemctl suspend", lines)
        self.assertTrue(any("Suspend failed" in line for line in lines))

    def test_installed_controller_owns_idle_policy_even_on_error(self):
        self.stub("controller", 'exit "${STATUS:-0}"')
        for action in ACTIONS:
            self.invoke(action)
        self.invoke("--idle-suspend", code=1, STATUS="1")
        self.assertEqual(self.log.read_text().splitlines(),
                         ["controller " + action for action in ACTIONS + ["--idle-suspend"]])

    def test_existing_remote_session_disables_local_fallback(self):
        state = self.runtime / "mikahayahi-remote-desktop-test/state.json"
        state.parent.mkdir()
        state.write_text("{}")
        for action in ACTIONS:
            self.invoke(action, code=1)
        self.assertFalse(self.log.exists())

    def test_failures_are_reported(self):
        self.invoke("--status", code=1)
        self.invoke("--wake", code=1, REPLY="Lua error")

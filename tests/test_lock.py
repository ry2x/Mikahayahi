"""Exercise lock delegation with no desktop access."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

CLI = Path(__file__).resolve().parents[1] / "base/.local/bin/mikahayahi"


class LockTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.env = dict(HOME=tmp.name, PATH=tmp.name)
        for name in ("bash", "dirname", "readlink"):
            (self.home / name).symlink_to("/usr/bin/" + name)
        self.stub("pidof", "exit 1")
        self.stub("qs", 'echo ipc >> "$HOME/calls"')
        self.stub("hyprlock", 'echo fallback >> "$HOME/calls"')

    def stub(self, name, body):
        path = self.home / name
        path.write_text("#!/bin/bash\n" + body + "\n")
        path.chmod(0o755)

    def check_lock(self, result, expected):
        proc = subprocess.run([CLI, "lock"], env=self.env, cwd=self.home, timeout=3)
        self.assertEqual(proc.returncode, result)
        self.assertEqual((self.home / "calls").read_text().splitlines(), [expected])
        (self.home / "calls").unlink()

    def test_cli_result_is_final(self):
        for code in (0, 1, 2):
            self.stub("kamimusubi", f'echo "$*" >> "$HOME/calls"; exit {code}')
            self.check_lock(code, "lock")

    def test_local_checkout_owns_its_fallback(self):
        (self.home / "scripts").mkdir()
        self.env["KAMIMUSUBI_DIR"] = str(self.home)
        self.stub("scripts/launch-lock.sh", 'echo local >> "$HOME/calls"; exit 2')
        self.check_lock(2, "local")

    def test_no_kamimusubi(self):
        self.check_lock(0, "fallback")

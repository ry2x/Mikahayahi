"""Test local upgrades without touching the machine's login configuration."""
from pathlib import Path
import subprocess
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]
PACKAGE = ROOT / "packaging/mikahayahi-system"
DROPIN = "etc/systemd/system/getty@tty1.service.d/autologin.conf"


class SystemPackageTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.previous = self.root / "previous.conf"
        self.contents = (ROOT / "system" / DROPIN).read_text().replace("@USER@", "previous")
        self.previous.write_text(self.contents)
        self.pkgbuild = self.root / "PKGBUILD"
        self.pkgbuild.write_text((PACKAGE / "PKGBUILD").read_text().replace(
            '"/$_dropin"', '"$PWD/previous.conf"'))

    def build(self, *, install=True, owner="mikahayahi-system", user=None, code=0):
        env = dict(startdir=str(PACKAGE), INSTALL=str(int(install)), owner=owner,
                   pkgdir=str(self.root / "pkg"), PATH="/usr/bin")
        if user is not None:
            env["MIKAHAYAHI_AUTOLOGIN_USER"] = user
        result = subprocess.run(["bash", "-ec", """
            pacman() { [[ $1 == -Qqo && $2 == "$PWD/previous.conf" ]] && echo "$owner"; }
            source ./PKGBUILD
            package
            printf '%s' "${backup[0]-}"
        """], cwd=self.root, env=env, text=True, capture_output=True)
        self.assertEqual(result.returncode, code, result.stderr)
        return result.stdout

    def test_local_install_preserves_packaged_account(self):
        self.assertEqual(self.build(), DROPIN)
        self.assertEqual((self.root / "pkg" / DROPIN).read_text(), self.contents)

    def test_no_implicit_activation(self):
        for options in (dict(owner="other"), dict(install=False), dict(user="")):
            self.assertEqual(self.build(**options), "")
            self.assertFalse((self.root / "pkg" / DROPIN).exists())
        self.previous.unlink()
        self.assertEqual(self.build(), "")
        self.assertFalse((self.root / "pkg" / DROPIN).exists())

    def test_customized_or_root_dropin_stops_upgrade(self):
        for content in (self.contents + "# edited\n", self.contents.replace("previous", "root")):
            self.previous.write_text(content)
            self.build(code=1)
            self.assertFalse((self.root / "pkg").exists())

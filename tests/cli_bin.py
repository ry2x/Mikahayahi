"""Build a private copy for CLI tests unless makepkg supplies one."""
import os
from pathlib import Path
import subprocess
import tempfile

if "MIKAHAYAHI_TEST_BINDIR" in os.environ:
    bindir = Path(os.environ["MIKAHAYAHI_TEST_BINDIR"]).resolve()
else:
    build = tempfile.TemporaryDirectory()
    bindir = Path(build.name) / "bin"
    module = Path(__file__).resolve().parents[1] / "lib/mikahayahi-cli"
    helper = bindir.parent / "lib/mikahayahi/cleanup-ryprland-legacy.sh"
    helper.parent.mkdir(parents=True)
    helper.symlink_to(module.parents[1] / "scripts" / helper.name)
    subprocess.run(["go", "build", "-mod=readonly", "-o", bindir / "mikahayahi", "."],
                   cwd=module, check=True)
    for alias in ("mikahayahi-remote", "mikahayahi-theme"):
        (bindir / alias).symlink_to("mikahayahi")

CLI = bindir / "mikahayahi"
HOOK = bindir / "mikahayahi-remote"
THEME = bindir / "mikahayahi-theme"

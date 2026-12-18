"""Workshop CLI tests using an isolated environment and fake steamcmd."""
import json
from pathlib import Path
import subprocess
import tempfile
import unittest

from cli_bin import CLI


class WorkshopTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.bin = self.home / "bin"
        self.bin.mkdir()
        (self.home / "Pictures/Wallpapers").mkdir(parents=True)
        # Sentinel user Steam library that must never be modified.
        self.steam_lib = self.home / ".local/share/Steam/steamapps/workshop/content/431960"
        self.steam_lib.mkdir(parents=True)
        (self.steam_lib / "sentinel.txt").write_text("untouched")

        self.data = self.home / "data"
        self.cache = self.home / "cache"
        self.state = self.home / "state"
        self.workshop_dir = self.data / "mikahayahi/wallpapers/workshop"
        self.staging_dir = self.data / "mikahayahi/wallpapers/.workshop-staging"
        self.calls = self.home / "steamcmd-calls.jsonl"
        self.env = dict(
            HOME=str(self.home),
            PATH=str(self.bin),
            XDG_RUNTIME_DIR=str(self.home / "run"),
            XDG_STATE_HOME=str(self.state),
            XDG_DATA_HOME=str(self.data),
            XDG_CACHE_HOME=str(self.cache),
        )

    def stub(self, name, script):
        path = self.bin / name
        path.write_text(script)
        path.chmod(0o755)
        return path

    def stub_vipsthumbnail(self):
        self.stub("vipsthumbnail", r'''#!/usr/bin/python3
import base64, sys
from pathlib import Path
Path(sys.argv[-1].split("[")[0]).write_bytes(base64.b64decode(
    "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"))
''')

    def stub_steamcmd(self, body):
        script = f"""#!/usr/bin/python3
import json, os, sys
from pathlib import Path
home = Path(os.environ["HOME"])
stdin_data = sys.stdin.read()
entry = dict(argv=sys.argv[1:], stdin_eof=(stdin_data == ""))
with (home / "steamcmd-calls.jsonl").open("a") as log:
    log.write(json.dumps(entry) + "\\n")
argv = sys.argv[1:]
stage = Path(argv[1]) if len(argv) > 1 else Path(".")
user = argv[3] if len(argv) > 3 else ""
item_id = argv[6] if len(argv) > 6 else ""
dst = stage / "steamapps/workshop/content/431960" / item_id
{body}
"""
        return self.stub("steamcmd", script)

    def invoke(self, *args, ok=True, extra_env=None):
        env = dict(self.env)
        if extra_env:
            env.update(extra_env)
        p = subprocess.run([CLI, "wallpaper", *args], env=env, cwd=self.home,
                           capture_output=True, text=True, timeout=10)
        self.assertEqual(p.returncode == 0, ok, (args, p.stdout, p.stderr))
        return p

    def read_calls(self):
        if not self.calls.exists():
            return []
        return [json.loads(line) for line in self.calls.read_text().splitlines()]

    def assert_steam_library_untouched(self):
        entries = sorted(p.name for p in self.steam_lib.iterdir())
        self.assertEqual(entries, ["sentinel.txt"])
        self.assertEqual((self.steam_lib / "sentinel.txt").read_text(), "untouched")

    def assert_staging_clean(self):
        if self.staging_dir.exists():
            self.assertEqual(list(self.staging_dir.iterdir()), [])

    def test_fetch_success_warms_thumbnail_and_repeat_fetch_needs_no_login(self):
        self.stub_vipsthumbnail()
        self.stub_steamcmd("""
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="scene", title="Rainy Shrine", preview="preview.png")))
(dst / "scene.pkg").write_bytes(b"scene-v1")
(dst / "preview.png").write_bytes(b"preview-bytes")
""")
        url = "https://steamcommunity.com/sharedfiles/filedetails/?id=1234567890&searchtext=shrine"
        res = self.invoke("workshop", "fetch", url, extra_env=dict(MIKAHAYAHI_STEAM_USER="alice"))
        self.assertEqual(res.stdout.strip(), "workshop:1234567890")
        self.assertEqual(res.stderr, "")

        calls = self.read_calls()
        self.assertEqual(len(calls), 1)
        argv = calls[0]["argv"]
        self.assertTrue(calls[0]["stdin_eof"])
        self.assertEqual(argv[0], "+force_install_dir")
        stage = Path(argv[1])
        self.assertTrue(stage.is_absolute())
        self.assertFalse(stage.is_relative_to(self.workshop_dir))
        self.assertEqual(argv[2:], ["+login", "alice", "+workshop_download_item", "431960", "1234567890", "+quit"])

        items = json.loads(self.invoke("list", "--json").stdout)
        self.assertEqual(len(items), 1)
        self.assertEqual(items[0]["id"], "workshop:1234567890")
        self.assertEqual(items[0]["title"], "Rainy Shrine")
        self.assertEqual(items[0]["kind"], "we")
        self.assertEqual(items[0]["projectType"], "scene")
        self.assertIsNotNone(items[0]["thumbnail"])
        self.assertTrue(Path(items[0]["thumbnail"]).is_file())
        self.assertFalse((self.state / "mikahayahi/wallpaper/current.json").exists())
        self.assert_staging_clean()
        self.assert_steam_library_untouched()

        # Repeat fetch by numeric ID without login and without steamcmd on PATH.
        (self.bin / "steamcmd").unlink()
        again = self.invoke("workshop", "fetch", "1234567890")
        self.assertEqual(again.stdout.strip(), "workshop:1234567890")
        self.assertEqual(len(self.read_calls()), 1)

        # Without vipsthumbnail, fetch still succeeds and warns on stderr.
        (self.bin / "vipsthumbnail").unlink()
        self.stub_steamcmd("""
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="scene", title="No Thumb", preview="preview.png")))
(dst / "scene.pkg").write_bytes(b"scene-2")
(dst / "preview.png").write_bytes(b"preview-bytes")
""")
        warn = self.invoke("workshop", "fetch", "--user", "alice", "2222")
        self.assertEqual(warn.stdout.strip(), "workshop:2222")
        self.assertIn("thumbnail unavailable", warn.stderr)

    def test_bad_urls_ids_and_unsafe_usernames(self):
        self.stub_steamcmd("raise SystemExit(99)")
        bad_targets = [
            "0",
            "-42",
            "18446744073709551616",
            "workshop:123",
            "https://evil.example/sharedfiles/filedetails/?id=123",
            "https://steamcommunity.com.evil.example/sharedfiles/filedetails/?id=123",
            "https://steamcommunity.com:443/sharedfiles/filedetails/?id=123",
            "https://user:pw@steamcommunity.com/sharedfiles/filedetails/?id=123",
            "https://steamcommunity.com/sharedfiles/filedetails/?id=123&id=456",
            "https://steamcommunity.com/sharedfiles/filedetails/?id=123&ID=123",
            "https://steamcommunity.com/sharedfiles/filedetails/?id=123&appid=730",
            "https://steamcommunity.com/sharedfiles/filedetails/?id=123&appid=431960&appid=431960",
            "https://steamcommunity.com/app/431960/workshop/?id=123",
            "steam://url/CommunityFilePage/123",
        ]
        for target in bad_targets:
            self.invoke("workshop", "fetch", "--user", "alice", target, ok=False)

        # Missing or unsafe account names must fail without invoking steamcmd or leaking input.
        self.invoke("workshop", "fetch", "12345", ok=False)
        for bad_user in ("anonymous", "alice mysecretpw", "alice:mysecretpw", "+quit", "-flag"):
            res = self.invoke("workshop", "fetch", "--user", bad_user, "12345", ok=False)
            self.assertNotIn("mysecretpw", res.stdout + res.stderr)

        self.assertEqual(self.read_calls(), [])
        self.assert_steam_library_untouched()

    def test_login_and_download_failures_omit_raw_logs(self):
        # Auth failure with exit 0 and noisy output.
        self.stub_steamcmd("""
print("Logging in user 'alice' to Steam Public...FAILED (Invalid Password)")
print("RAW_STEAM_LOG_MARKER_SECRET", file=sys.stderr)
sys.exit(0)
""")
        res = self.invoke("workshop", "fetch", "--user", "alice", "7001", ok=False)
        combined = res.stdout + res.stderr
        self.assertIn("steamcmd +login", combined)
        self.assertNotIn("RAW_STEAM_LOG_MARKER_SECRET", combined)
        self.assertNotIn("alice", combined)
        self.assertFalse((self.workshop_dir / "7001").exists())
        self.assert_staging_clean()

        # Download failure with exit 0.
        self.stub_steamcmd("""
print("Logging in user 'alice' to Steam Public...OK")
print("ERROR! Download item 7002 failed (Timeout).")
print("RAW_DOWNLOAD_LOG_SECRET")
sys.exit(0)
""")
        res = self.invoke("workshop", "fetch", "--user", "alice", "7002", ok=False)
        self.assertNotIn("RAW_DOWNLOAD_LOG_SECRET", res.stdout + res.stderr)
        self.assertFalse((self.workshop_dir / "7002").exists())
        self.assert_staging_clean()

        # Non-zero exit without auth banner.
        self.stub_steamcmd("""
print("RAW_CRASH_OUTPUT_SECRET", file=sys.stderr)
sys.exit(10)
""")
        res = self.invoke("workshop", "fetch", "--user", "alice", "7003", ok=False)
        self.assertNotIn("RAW_CRASH_OUTPUT_SECRET", res.stdout + res.stderr)
        self.assertFalse((self.workshop_dir / "7003").exists())
        self.assert_staging_clean()

    def test_invalid_content_and_preset_dependencies(self):
        # Unsupported project type and symlink inside item.
        for item_id, body in (
            ("8001", """
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="web", file="index.html")))
(dst / "index.html").write_text("<html></html>")
"""),
            ("8002", """
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="scene", title="Symlinked")))
(dst / "scene.pkg").write_bytes(b"pkg")
(dst / "escape").symlink_to(home)
"""),
        ):
            self.stub_steamcmd(body)
            self.invoke("workshop", "fetch", "--user", "alice", item_id, ok=False)
            self.assertFalse((self.workshop_dir / item_id).exists())
            self.assert_staging_clean()

        # Preset requires already-downloaded dependency and reports missing dependency ID.
        self.stub_steamcmd("""
dst.mkdir(parents=True)
if item_id == "9001":
    (dst / "project.json").write_text(json.dumps(dict(type="scene", title="Base")))
    (dst / "scene.pkg").write_bytes(b"base-pkg")
elif item_id == "9002":
    (dst / "project.json").write_text(json.dumps(dict(title="Preset", dependency="9001", preset={})))
""")
        missing = self.invoke("workshop", "fetch", "--user", "alice", "9002", ok=False)
        self.assertIn("9001", missing.stderr)
        self.assertFalse((self.workshop_dir / "9002").exists())

        self.invoke("workshop", "fetch", "--user", "alice", "9001")
        preset = self.invoke("workshop", "fetch", "--user", "alice", "9002")
        self.assertEqual(preset.stdout.strip(), "workshop:9002")
        items = json.loads(self.invoke("list", "--json").stdout)
        self.assertEqual({i["id"] for i in items}, {"workshop:9001", "workshop:9002"})

    def test_update_failed_preserves_prior_and_success_replaces_atomically(self):
        self.stub_vipsthumbnail()
        # Updating an uninstalled item fails.
        self.stub_steamcmd("raise SystemExit(99)")
        self.invoke("workshop", "update", "--user", "alice", "5555", ok=False)
        self.assertEqual(self.read_calls(), [])

        # Fetch v1.
        self.stub_steamcmd("""
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="scene", title="River v1", preview="preview.png")))
(dst / "scene.pkg").write_bytes(b"pkg-v1")
(dst / "preview.png").write_bytes(b"img-v1")
""")
        self.invoke("workshop", "fetch", "--user", "alice", "5555")
        installed = self.workshop_dir / "5555"
        self.assertEqual((installed / "scene.pkg").read_bytes(), b"pkg-v1")

        # Failed updates (auth error, invalid content, symlink) must keep v1 intact.
        for bad_body in (
            'print("Steam Guard code required"); sys.exit(5)',
            'dst.mkdir(parents=True); (dst / "project.json").write_text("{broken")',
            """
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="scene", title="Bad")))
(dst / "scene.pkg").write_bytes(b"pkg-bad")
(dst / "badlink").symlink_to(home)
""",
        ):
            self.stub_steamcmd(bad_body)
            self.invoke("workshop", "update", "--user", "alice", "5555", ok=False)
            self.assertEqual((installed / "scene.pkg").read_bytes(), b"pkg-v1")
            self.assertEqual(json.loads((installed / "project.json").read_text())["title"], "River v1")
            self.assert_staging_clean()

        # Successful update replaces v1 with v2 atomically.
        self.stub_steamcmd("""
dst.mkdir(parents=True)
(dst / "project.json").write_text(json.dumps(dict(type="scene", title="River v2", preview="preview.png")))
(dst / "scene.pkg").write_bytes(b"pkg-v2")
(dst / "preview.png").write_bytes(b"img-v2")
""")
        res = self.invoke("workshop", "update", "--user", "bob", "5555")
        self.assertEqual(res.stdout.strip(), "workshop:5555")
        self.assertEqual((installed / "scene.pkg").read_bytes(), b"pkg-v2")
        items = json.loads(self.invoke("list", "--json").stdout)
        self.assertEqual(len(items), 1)
        self.assertEqual(items[0]["title"], "River v2")
        self.assert_staging_clean()
        self.assert_steam_library_untouched()

    def test_remove_workshop_blocks_active_and_dependents_and_cleans_caches(self):
        self.stub_vipsthumbnail()
        self.stub("skwd-paper-v2", r'''#!/usr/bin/python3
import base64, json, sys
from pathlib import Path
if sys.argv[1] == "capture-scenes":
    for line in sys.stdin:
        req = json.loads(line)
        Path(req["destination"]).write_bytes(base64.b64decode(
            "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="))
        print(json.dumps(dict(source=req["source"], error=None)), flush=True)
''')
        self.stub("matugen", '#!/bin/sh\ntest -f "$2"\n')
        self.stub_steamcmd("""
dst.mkdir(parents=True)
if item_id == "8101":
    (dst / "project.json").write_text(json.dumps(dict(type="scene", title="Base Scene", preview="preview.png")))
    (dst / "scene.pkg").write_bytes(b"base-pkg")
    (dst / "preview.png").write_bytes(b"preview")
elif item_id == "8102":
    (dst / "project.json").write_text(json.dumps(dict(title="Dependent Preset", dependency="8101", preset={})))
""")
        self.invoke("workshop", "fetch", "--user", "alice", "8101")
        self.invoke("workshop", "fetch", "--user", "alice", "8102")

        # Invalid or missing IDs fail cleanly.
        for bad in ("0", "../8101", "999999", "workshop:abc"):
            self.invoke("workshop", "remove", bad, ok=False)

        # Cannot remove a base item while a downloaded preset depends on it.
        blocked_dep = self.invoke("workshop", "remove", "8101", ok=False)
        self.assertIn("8102", blocked_dep.stderr)
        self.assertTrue((self.workshop_dir / "8101").is_dir())

        # Remove the dependent preset using the rm alias and workshop: prefix.
        removed_preset = self.invoke("workshop", "rm", "workshop:8102")
        self.assertEqual(removed_preset.stdout.strip(), "workshop:8102")
        self.assertFalse((self.workshop_dir / "8102").exists())

        # Activate 8101; removing the currently active item must be refused.
        self.invoke("set", "workshop:8101")
        blocked_active = self.invoke("workshop", "remove", "8101", ok=False)
        self.assertIn("currently active", blocked_active.stderr)
        self.assertTrue((self.workshop_dir / "8101").is_dir())

        # Switch to a static wallpaper, then remove 8101 and verify caches are cleaned.
        static_img = self.home / "Pictures/Wallpapers/plain.png"
        static_img.write_bytes(b"img")
        self.invoke("set", str(static_img))

        items_before = {i["id"]: i for i in json.loads(self.invoke("list", "--json").stdout)}
        thumb_path = Path(items_before["workshop:8101"]["thumbnail"])
        poster_path = Path(items_before["workshop:8101"]["poster"])
        self.assertTrue(thumb_path.is_file())
        self.assertTrue(poster_path.is_file())

        removed_base = self.invoke("workshop", "remove", "8101")
        self.assertEqual(removed_base.stdout.strip(), "workshop:8101")
        self.assertFalse((self.workshop_dir / "8101").exists())
        self.assertFalse(thumb_path.exists())
        self.assertFalse(poster_path.exists())
        remaining = [i["id"] for i in json.loads(self.invoke("list", "--json").stdout)]
        self.assertNotIn("workshop:8101", remaining)
        self.assert_steam_library_untouched()


if __name__ == "__main__":
    unittest.main()

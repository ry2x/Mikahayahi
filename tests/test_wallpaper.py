"""The wallpaper CLI must work without touching a running desktop or Steam."""
import json
from pathlib import Path
import subprocess
import tempfile
import unittest

from cli_bin import CLI, THEME


class WallpaperTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.library = self.home / "Pictures/Wallpapers"
        self.library.mkdir(parents=True)
        self.env = dict(HOME=tmp.name, PATH=tmp.name, XDG_RUNTIME_DIR=tmp.name,
                        XDG_STATE_HOME=str(self.home / "state"),
                        XDG_DATA_HOME=str(self.home / "data"))
        self.log = self.home / "calls"
        self.state = self.home / "state/mikahayahi/wallpaper/current.json"

    def stub(self, name, script):
        path = self.home / name
        path.write_text(script)
        path.chmod(0o755)

    def invoke(self, *args, ok=True, stdin=None, prefix=(CLI, "wallpaper")):
        p = subprocess.run([*prefix, *args], env=self.env, cwd=self.home, input=stdin,
                           capture_output=True, text=True, timeout=8)
        self.assertEqual(p.returncode == 0, ok, (args, p.stdout, p.stderr))
        return p.stdout

    def items(self):
        return json.loads(self.invoke("list", "--json"))

    def test_add_and_list(self):
        img = self.home / "夜 空.JPG"
        img.write_bytes(b"image")
        self.invoke("add", img)
        dst = self.library / img.name
        self.assertEqual(dst.read_bytes(), b"image")
        img.write_bytes(b"different")
        self.invoke("add", img, ok=False)
        self.assertEqual(dst.read_bytes(), b"image")
        self.invoke("add", dst)
        video = self.home / "loop.mp4"
        video.touch()
        self.invoke("add", "--link", video)
        (self.library / "other.mp4").symlink_to(video)
        (self.library / "cycle").symlink_to(self.library)
        self.stub("skwd-paper-v2", '#!/bin/sh\n: > "$HOME/calls"\n')
        self.stub("vipsthumbnail", '#!/bin/sh\n: > "$HOME/calls"\n')
        items = self.items()
        self.assertEqual({i["id"] for i in items}, {str(video), str(dst)})
        self.assertTrue(all(i["thumbnail"] is None for i in items))
        self.assertFalse(self.log.exists())
        self.assertFalse(self.state.exists())

    def test_project_is_one_item_and_paths_are_confined(self):
        project = self.library / "scene"
        project.mkdir()
        (project / "preview.jpg").touch()
        (project / "video.mp4").touch()
        meta = project / "project.json"
        meta.write_text('{"type":"video","file":"video.mp4","title":"test"}')
        item, = self.items()
        self.assertEqual((item["source"], item["kind"], item["projectType"]),
                         (str(project), "we", "video"))
        external = self.home / "external.mp4"
        external.touch()
        (project / "escape.mp4").symlink_to(external)
        for file in ("escape.mp4", "../../external.mp4", str(external)):
            meta.write_text(json.dumps(dict(type="video", file=file)))
            self.assertEqual(self.items(), [])
        for doc in ("{", '{"type":"application"}', '{"type":"web"}'):
            meta.write_text(doc)
            self.assertEqual(self.items(), [])

    def test_workshop_preset_and_cycle(self):
        root = self.home / "data/mikahayahi/wallpapers/workshop"
        (root / "10").mkdir(parents=True)
        (root / "11").mkdir()
        (root / "10/project.json").write_text('{"dependency":"11","preset":{}}')
        meta = root / "11/project.json"
        meta.write_text('{"type":"scene"}')
        (root / "11/scene.pkg").touch()
        self.assertEqual([i["id"] for i in self.items()], ["workshop:10", "workshop:11"])
        meta.write_text('{"dependency":10,"preset":{}}')
        self.assertEqual(self.items(), [])

    def test_library_excludes_generated_files_and_partial_downloads(self):
        cache = self.home / ".cache/mikahayahi/wallpapers"
        staging = self.home / "data/mikahayahi/wallpapers/.workshop-staging"
        for directory in (cache, staging):
            directory.mkdir(parents=True)
            (directory / "partial.png").touch()
            (self.library / directory.name).symlink_to(directory)
        (self.library / "photo.png").touch()
        self.assertEqual([i["title"] for i in self.items()], ["photo.png"])

    def renderer(self):
        self.stub("skwd-paper-v2", r'''#!/usr/bin/python3
import base64, json, os, sys
from pathlib import Path
home = Path(os.environ["HOME"])
with (home / "calls").open("a") as log:
    print(" ".join(sys.argv[1:]), file=log)
if sys.argv[1] == "capture-scenes":
    for line in sys.stdin:
        req = json.loads(line)
        src = req["source"]
        if src.endswith("bad.mp4"):
            print(json.dumps(dict(source=src, error="decode failed")), flush=True)
            break
        Path(req["destination"]).write_bytes(base64.b64decode(
            "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="))
        print(json.dumps(dict(source=src, error=None)), flush=True)
if sys.argv[1] == "apply":
    if sys.argv[3].endswith("reject.mp4"):
        sys.exit(1)
    (home / "display").write_text(sys.argv[3])
if sys.argv[1] == "status":
    path = (home / "display").read_text()
    print(json.dumps(dict(result=dict(assignments=[dict(outputs=["DP-1"],source=dict(path=path))]))))
''')
        self.stub("matugen", '#!/bin/sh\necho "palette $2" >> "$HOME/calls"\ntest -f "$2"\n')

    def test_capture_failure_and_cache_invalidation(self):
        self.renderer()
        self.stub("vipsthumbnail", r'''#!/usr/bin/python3
import base64, sys
from pathlib import Path
Path(sys.argv[-1].split("[")[0]).write_bytes(base64.b64decode(
    "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"))
''')
        paths = [self.library / name for name in ("bad.mp4", "ok.mp4", "third.mp4")]
        for path in paths:
            path.touch()
        batch = "\n".join(json.dumps(str(p)) for p in paths)
        output = self.invoke("thumbs", "--stdin", "--jsonl", stdin=batch, ok=False)
        bad, second, third = map(json.loads, output.splitlines())
        self.assertIn("decode failed", bad["error"])
        self.assertIsNone(bad["poster"])
        self.assertIsNone(second["error"])
        self.assertTrue(Path(third["thumbnail"]).is_file())
        self.assertEqual(self.log.read_text().count("capture-scenes"), 2)
        self.invoke("thumbs", paths[1])
        self.assertEqual(self.log.read_text().count("capture-scenes"), 2)
        paths[1].write_bytes(b"changed")
        changed = next(i for i in self.items() if i["id"] == str(paths[1]))
        self.assertIsNone(changed["poster"])
        self.assertIsNone(changed["thumbnail"])

    def test_video_selection_refresh_and_offline_restore(self):
        self.renderer()
        src = self.library / "wave.mp4"
        src.touch()
        self.invoke("set", src, prefix=(THEME,))
        saved = json.loads(self.state.read_text())
        poster = Path(saved["poster"])
        self.assertTrue(poster.is_relative_to(self.home / "state"))
        self.assertEqual(saved["source"], str(src))
        self.assertEqual((self.home / ".local/share/bg").resolve(), poster)
        self.assertIn(f"apply * {src} --kind video --mute true", self.log.read_text())
        self.assertIn(f"palette {poster}", self.log.read_text())
        for f in (self.home / ".cache/mikahayahi/wallpapers").glob("*.png"):
            f.unlink()
        self.log.write_text("")
        self.invoke("refresh", prefix=(THEME,))
        self.assertEqual(self.log.read_text(), f"palette {poster}\n")
        self.invoke("restore", prefix=(THEME,))
        self.assertEqual((self.home / "display").read_text(), str(src))
        src.unlink()
        self.invoke("restore", prefix=(THEME,))
        self.assertEqual((self.home / "display").read_text(), str(poster))
        status = json.loads(self.invoke("status", "--json"))
        self.assertTrue(status["fallback"])
        self.assertEqual(status["saved"], saved)

    def test_failed_apply_keeps_previous_selection(self):
        self.renderer()
        original = self.library / "a.png"
        original.touch()
        self.invoke("set", original)
        saved = self.state.read_text()
        for name in ("reject.mp4", "fail-palette.webm"):
            if name.endswith(".webm"):
                self.stub("matugen", '#!/bin/sh\n[ "$2" = "$HOME/Pictures/Wallpapers/a.png" ]\n')
            video = self.library / name
            video.touch()
            self.invoke("set", video, ok=False)
            self.assertEqual(self.state.read_text(), saved)
            self.assertEqual((self.home / "display").read_text(), str(original))
            self.assertEqual((self.home / ".local/share/bg").resolve(), original)
            self.assertFalse(list(self.state.parent.glob("poster-*")))

    def test_workshop_selection_and_update(self):
        self.renderer()
        self.stub("steamcmd", r'''#!/bin/sh
set -eu
dir="$2/steamapps/workshop/content/431960/$7"
/usr/bin/mkdir -p "$dir"
printf '{"type":"video","file":"loop.mp4"}' > "$dir/project.json"
/usr/bin/cp "$HOME/revision" "$dir/loop.mp4"
''')
        revision = self.home / "revision"
        revision.write_text("one")
        item = self.invoke("workshop", "fetch", "--user", "test", "145").strip()
        self.assertEqual(item, "workshop:145")
        self.invoke("set", item)
        saved = json.loads(self.state.read_text())
        self.assertEqual(saved["id"], item)
        self.assertIn(f"apply * {saved['source']} --kind we --mute true", self.log.read_text())
        revision.write_text("longer second version")
        self.invoke("workshop", "update", "--user", "test", "145")
        self.assertEqual(json.loads(self.state.read_text()), saved)
        self.invoke("restore", prefix=(THEME,))
        restored = json.loads(self.state.read_text())
        self.assertEqual(restored["id"], item)
        self.assertNotEqual(restored["poster"], saved["poster"])
        self.assertFalse(Path(saved["poster"]).exists())
        self.assertTrue(Path(restored["poster"]).is_file())

    def test_random_by_kind_and_exclusion_from_legacy_picker(self):
        self.renderer()
        img = self.library / "landscape.jpg"
        video = self.library / "night.mp4"
        img.touch()
        video.touch()
        self.invoke("random", "--kind", "video")
        self.assertEqual(json.loads(self.state.read_text())["source"], str(video))
        self.invoke("random", prefix=(THEME,))
        self.assertEqual(json.loads(self.state.read_text())["source"], str(img))
        self.invoke("random", "--kind", "all")
        self.assertEqual(json.loads(self.state.read_text())["source"], str(video))
        self.invoke("random", "--kind", "unknown", ok=False)

    def test_static_renderer_failure_does_not_replace_palette(self):
        self.renderer()
        original = self.library / "a.jpg"
        original.touch()
        self.invoke("set", original)
        saved = self.state.read_bytes()
        self.log.write_text("")
        self.stub("skwd-paper-v2", "#!/bin/sh\nexit 1\n")
        next_image = self.library / "b.png"
        next_image.touch()
        self.invoke("set", next_image, ok=False)
        self.assertEqual(self.log.read_text(), "")
        self.assertEqual(self.state.read_bytes(), saved)
        self.assertEqual((self.home / ".local/share/bg").resolve(), original)

    def test_drawing_transition_for_video_and_workshop_and_bake(self):
        cfg = self.home / "kamimusubi.json"
        cfg.write_text(json.dumps(dict(wallpaper=dict(transition="drawing-rainbow", transitionDurationMs=4200))))
        self.env["KAMIMUSUBI_CONFIG"] = str(cfg)
        self.env["SKWD_DRAWING_HOME"] = str(self.home / "draw-model")
        (self.home / "draw-model").mkdir()
        (self.home / "draw-model/pack.json").write_text("{}")

        manifests_log = self.home / "manifests.jsonl"
        self.stub("skwd-wall-draw", r'''#!/usr/bin/python3
import json, sys
from pathlib import Path
src = sys.argv[sys.argv.index("--input") + 1]
out = Path(sys.argv[sys.argv.index("--output") + 1])
out.mkdir(parents=True, exist_ok=True)
(out / "manifest.json").write_text(json.dumps(dict(source=dict(path=src))))
''')
        self.stub("skwd-paper-v2", r'''#!/usr/bin/python3
import base64, json, os, sys
from pathlib import Path
home = Path(os.environ["HOME"])
with (home / "calls").open("a") as log:
    print(" ".join(sys.argv[1:]), file=log)
if sys.argv[1] == "outputs":
    print(json.dumps([dict(name="DP-1"), dict(name="HDMI-A-1")]))
elif sys.argv[1] == "capture-scenes":
    for line in sys.stdin:
        req = json.loads(line)
        Path(req["destination"]).write_bytes(base64.b64decode(
            "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="))
        print(json.dumps(dict(source=req["source"], error=None)), flush=True)
elif sys.argv[1] == "apply":
    if "--manifest" in sys.argv:
        data = json.loads(sys.stdin.read())
        with (home / "manifests.jsonl").open("a") as mf:
            mf.write(json.dumps(data) + "\n")
        (home / "display").write_text(data["assignments"][0]["source"]["path"])
    else:
        (home / "display").write_text(sys.argv[3])
''')
        self.stub("matugen", '#!/bin/sh\ntest -f "$2"\n')

        img = self.library / "still.png"
        img.write_bytes(b"still-image")
        vid = self.library / "loop.mp4"
        vid.write_bytes(b"video-bytes")
        ws = self.home / "data/mikahayahi/wallpapers/workshop/3460973721"
        ws.mkdir(parents=True)
        (ws / "project.json").write_text(json.dumps(dict(type="scene", title="WS Scene")))
        (ws / "scene.pkg").write_bytes(b"scene-bytes")

        # Bake Drawing cache across static, video and Workshop items and prune stale entries.
        stale = self.home / ".cache/kamimusubi/skwd-drawing" / ("a" * 64)
        stale.mkdir(parents=True)
        (stale / "manifest.json").write_text("{}")
        bake_out = self.invoke("bake-drawing", "--prune", prefix=(THEME,))
        self.assertIn("3 generated", bake_out)
        self.assertIn("1 pruned", bake_out)
        self.assertFalse(stale.exists())

        # Apply static -> Workshop WE with drawing-rainbow: manifest must use kind=we, mute=true, drawing_source=<cached poster>.
        self.invoke("set", str(img))
        self.invoke("set", "workshop:3460973721")
        # Apply Workshop WE -> static: from must use the previous WE poster.
        self.invoke("set", str(img))

        manifests = [json.loads(line) for line in manifests_log.read_text().splitlines()]
        self.assertEqual(len(manifests), 3)

        we_apply = manifests[1]
        self.assertTrue(we_apply["replace_all"])
        self.assertEqual([a["outputs"] for a in we_apply["assignments"]], [["DP-1"], ["HDMI-A-1"]])
        first = we_apply["assignments"][0]
        self.assertEqual(first["source"], dict(kind="we", path=str(ws)))
        self.assertTrue(first["mute"])
        tr = first["transition"]
        self.assertEqual(tr["effect"], "drawing")
        self.assertEqual(tr["drawing"]["ink"], "rainbow")
        self.assertEqual(tr["duration_ms"], 4200)
        self.assertEqual(tr["from"], str(img))
        self.assertTrue(Path(tr["drawing_source"]).is_relative_to(self.home / ".cache/mikahayahi/wallpapers"))
        self.assertTrue(Path(tr["drawing"]["artifact"]).is_file())

        back_to_static = manifests[2]["assignments"][0]
        self.assertEqual(back_to_static["source"], dict(kind="static", path=str(img)))
        self.assertNotIn("drawing_source", back_to_static["transition"])
        self.assertTrue(Path(back_to_static["transition"]["from"]).is_relative_to(self.home / "state/mikahayahi/wallpaper"))

        # If Drawing preparation fails, fallback to ink-splash must preserve --kind and --mute for videos.
        self.stub("skwd-wall-draw", "#!/bin/sh\nexit 1\n")
        for cache_dir in (self.home / ".cache/kamimusubi/skwd-drawing").iterdir():
            for child in cache_dir.iterdir():
                child.unlink()
            cache_dir.rmdir()
        self.log.write_text("")
        self.invoke("set", str(vid))
        self.assertIn(f"apply * {vid} --kind video --mute true --replace-all --transition --effect ink-splash --transition-from {img}", self.log.read_text())

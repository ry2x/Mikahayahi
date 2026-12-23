"""Exercise the TTY1 boot watchdog guard and Hyprland autostart clear logic."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

REPO = Path(__file__).resolve().parents[1]
ZPROFILE = REPO / "base/.config/zsh/.zprofile"
AUTOSTART = REPO / "base/.config/hypr/modules/autostart.lua"


class BootGuardTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.state = self.home / "state"
        self.flag = self.state / "mikahayahi/hypr-starting"
        self.bin = self.home / "bin"
        self.bin.mkdir()
        for name in ("date", "mkdir", "rm", "sh", "sync"):
            (self.bin / name).symlink_to("/usr/bin/" + name)
        self.stub("start-hyprland", 'echo started >> "$HOME/started"')
        self.stub("vlock", 'echo "$@" >> "$HOME/auth"; exit "${AUTH_STATUS:-0}"')
        self.env = {
            "HOME": str(self.home),
            "XDG_CONFIG_HOME": str(REPO / "base/.config"),
            "XDG_STATE_HOME": str(self.state),
            "PATH": str(self.bin),
        }

    def stub(self, name, body):
        path = self.bin / name
        path.write_text("#!/bin/sh\n" + body + "\n")
        path.chmod(0o755)

    def run_zprofile(self, **extra_env):
        env = self.env | extra_env
        return subprocess.run(
            ["/usr/bin/zsh", "-f", "-c", f'source "{ZPROFILE}"'],
            env=env,
            cwd=self.home,
            capture_output=True,
            text=True,
            timeout=3,
        )

    def load_autostart_commands(self):
        lua_code = (
            f"package.path = '{AUTOSTART.parents[1]}/?.lua;' .. package.path; "
            "local cmds = {}; "
            "hl = { "
            "  on = function(ev, fn) if ev == 'hyprland.start' then fn() end end, "
            "  exec_cmd = function(cmd) table.insert(cmds, cmd) end "
            "}; "
            f"dofile({str(AUTOSTART)!r}); "
            "for _, c in ipairs(cmds) do print(c) end"
        )
        proc = subprocess.run(
            ["/usr/bin/lua", "-e", lua_code],
            capture_output=True,
            text=True,
            timeout=3,
            check=True,
        )
        return proc.stdout.splitlines()

    def test_tty1_normal_boot_creates_flag_and_starts_hyprland(self):
        proc = self.run_zprofile(XDG_VTNR="1")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertTrue(self.flag.is_file())
        self.assertTrue(self.flag.read_text().strip())
        self.assertFalse((self.home / "auth").exists())
        self.assertEqual((self.home / "started").read_text(), "started\n")

    def test_tty1_existing_flag_skips_autostart_for_recovery(self):
        self.flag.parent.mkdir(parents=True)
        self.flag.write_text("2026-12-13T00:00:00+09:00\n")
        proc = self.run_zprofile(XDG_VTNR="1")
        self.assertEqual(proc.returncode, 0)
        self.assertFalse((self.home / "started").exists())
        self.assertTrue(self.flag.is_file())
        self.assertIn("Autostart skipped for recovery", proc.stderr)
        self.assertIn(str(self.flag), proc.stderr)
        self.assertEqual((self.home / "auth").read_text(), "--current\n")

    def test_recovery_cannot_continue_without_authentication(self):
        self.flag.parent.mkdir(parents=True)
        self.flag.touch()
        for status in ("1", "130"):
            proc = self.run_zprofile(XDG_VTNR="1", AUTH_STATUS=status)
            self.assertNotEqual(proc.returncode, 0)
        (self.bin / "vlock").unlink()
        self.assertNotEqual(self.run_zprofile(XDG_VTNR="1").returncode, 0)
        self.assertFalse((self.home / "started").exists())

    def test_unwritable_watchdog_requires_authentication(self):
        self.state.touch()
        proc = self.run_zprofile(XDG_VTNR="1", AUTH_STATUS="1")
        self.assertNotEqual(proc.returncode, 0)
        self.assertEqual((self.home / "auth").read_text(), "--current\n")

    def test_non_tty1_and_gui_sessions_are_skipped(self):
        for env in (
            {},
            {"XDG_VTNR": "2"},
            {"XDG_VTNR": "1", "DISPLAY": ":0"},
            {"XDG_VTNR": "1", "WAYLAND_DISPLAY": "wayland-1"},
        ):
            proc = self.run_zprofile(**env)
            self.assertEqual(proc.returncode, 0, proc.stderr)
            self.assertFalse(self.flag.exists())
            self.assertFalse((self.home / "started").exists())
            self.assertFalse((self.home / "auth").exists())

    def test_missing_start_hyprland_does_not_create_flag(self):
        (self.bin / "start-hyprland").unlink()
        proc = self.run_zprofile(XDG_VTNR="1")
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertFalse(self.flag.exists())
        self.assertEqual((self.home / "auth").read_text(), "--current\n")

    def test_autostart_and_idle_select_one_locker(self):
        lock = self.load_autostart_commands()[0]
        idle = (AUTOSTART.parents[1] / "hypridle.conf").read_text().splitlines()
        self.assertIn("lock_cmd = " + lock, [line.strip() for line in idle])
        self.stub("hyprlock", 'echo hyprlock >> "$HOME/locks"')
        for name, expected, status in [
            (None, "hyprlock", 0),
            ("kamimusubi", "kamimusubi lock", 0),
            ("mikahayahi", "mikahayahi lock", 2),
        ]:
            if name:
                self.stub(name, f'echo "{name} $*" >> "$HOME/locks"; exit {status}')
            proc = subprocess.run(["/usr/bin/sh", "-c", lock], env=self.env, timeout=3)
            self.assertEqual(proc.returncode, status)
            log = self.home / "locks"
            self.assertEqual(log.read_text().splitlines(), [expected])
            log.unlink()

    def test_autostart_skips_unavailable_discord(self):
        cmd = next(c for c in self.load_autostart_commands() if "discord" in c)
        subprocess.run(["/usr/bin/sh", "-c", cmd], env=self.env, check=True, timeout=3)
        self.stub("discord", 'echo "$*" > "$HOME/discord-args"')
        subprocess.run(["/usr/bin/sh", "-c", cmd], env=self.env, check=True, timeout=3)
        self.assertEqual((self.home / "discord-args").read_text().strip(), "--start-minimized")

    def test_autostart_discord_uses_oncord_directly_for_wrapper(self):
        cmd = next(c for c in self.load_autostart_commands() if "discord" in c)
        self.stub(
            "discord",
            '# oncord-launcher: opens Discord with oncord.\necho "wrapper $*" > "$HOME/discord-args"',
        )
        self.stub("oncord", 'echo "$*" > "$HOME/oncord-args"')
        subprocess.run(["/usr/bin/sh", "-c", cmd], env=self.env, check=True, timeout=3)
        self.assertEqual((self.home / "oncord-args").read_text().strip(), "--start-minimized")
        self.assertFalse((self.home / "discord-args").exists())

    def test_autostart_clears_watchdog_when_alive(self):
        cmds = self.load_autostart_commands()
        watchdog_cmd = next(c for c in cmds if "clear-boot-watchdog.sh" in c)

        self.stub("sleep", 'echo "$1" > "$HOME/slept"; exit "${SLEEP_STATUS:-0}"')
        self.stub("hyprctl", 'exit "${HYPRCTL_STATUS:-0}"')
        self.flag.parent.mkdir(parents=True)
        self.flag.write_text("ts\n")

        # Failing sleep keeps flag and returns non-zero
        proc = subprocess.run(
            ["/usr/bin/sh", "-c", watchdog_cmd],
            env=self.env | {"HYPRLAND_INSTANCE_SIGNATURE": "sig", "SLEEP_STATUS": "1"},
            timeout=3,
        )
        self.assertNotEqual(proc.returncode, 0)
        self.assertTrue(self.flag.exists())

        # Missing signature keeps flag
        subprocess.run(["/usr/bin/sh", "-c", watchdog_cmd], env=self.env, timeout=3)
        self.assertEqual((self.home / "slept").read_text().strip(), "15")
        self.assertTrue(self.flag.exists())

        # Dead Hyprland keeps flag
        subprocess.run(
            ["/usr/bin/sh", "-c", watchdog_cmd],
            env=self.env | {"HYPRLAND_INSTANCE_SIGNATURE": "sig", "HYPRCTL_STATUS": "1"},
            timeout=3,
        )
        self.assertTrue(self.flag.exists())

        # Live Hyprland clears flag
        proc = subprocess.run(
            ["/usr/bin/sh", "-c", watchdog_cmd],
            env=self.env | {"HYPRLAND_INSTANCE_SIGNATURE": "sig", "HYPRCTL_STATUS": "0"},
            timeout=3,
        )
        self.assertEqual(proc.returncode, 0)
        self.assertFalse(self.flag.exists())

    def test_autostart_starts_session_services_in_order(self):
        cmd = next(c for c in self.load_autostart_commands() if "start-session.sh" in c)
        self.stub(
            "systemctl",
            'echo "systemctl $*" >> "$HOME/session-calls"; '
            '[ "$2" = "start" ] && [ "$3" = "gcr-ssh-agent.socket" ] && exit 1; exit 0',
        )
        self.stub("dbus-update-activation-environment", 'echo "dbus $1 $2" >> "$HOME/session-calls"')
        self.stub("mikahayahi", 'echo "mikahayahi $*" >> "$HOME/session-calls"')

        proc = subprocess.run(["/usr/bin/sh", "-c", cmd], env=self.env, timeout=3)
        self.assertEqual(proc.returncode, 0)
        self.assertEqual(
            (self.home / "session-calls").read_text().splitlines(),
            [
                "systemctl --user start gcr-ssh-agent.socket",
                "dbus --systemd WAYLAND_DISPLAY",
                "systemctl --user start hyprland-session.target",
                "mikahayahi remote start",
            ],
        )

    def test_autostart_session_stops_on_dbus_or_target_failure(self):
        cmd = next(c for c in self.load_autostart_commands() if "start-session.sh" in c)
        self.stub(
            "systemctl",
            'echo "systemctl $*" >> "$HOME/session-calls"; '
            '[ "$3" = "hyprland-session.target" ] && exit "${TARGET_STATUS:-0}"; exit 0',
        )
        self.stub(
            "dbus-update-activation-environment",
            'echo "dbus" >> "$HOME/session-calls"; exit "${DBUS_STATUS:-0}"',
        )
        self.stub("mikahayahi", 'echo "mikahayahi $*" >> "$HOME/session-calls"')

        for overrides in ({"DBUS_STATUS": "1"}, {"TARGET_STATUS": "1"}):
            calls = self.home / "session-calls"
            if calls.exists():
                calls.unlink()
            proc = subprocess.run(["/usr/bin/sh", "-c", cmd], env=self.env | overrides, timeout=3)
            self.assertNotEqual(proc.returncode, 0)
            self.assertNotIn("mikahayahi remote start", calls.read_text().splitlines())

    def test_autostart_scripts_fallback_to_home_config_with_spaces(self):
        lock = self.load_autostart_commands()[0]
        spaced_home = self.home / "user home"
        (spaced_home / ".config").mkdir(parents=True)
        (spaced_home / ".config/hypr").symlink_to(REPO / "base/.config/hypr")
        self.stub("hyprlock", 'echo hyprlock >> "$HOME/locks"')
        env = {k: v for k, v in self.env.items() if k != "XDG_CONFIG_HOME"} | {"HOME": str(spaced_home)}
        proc = subprocess.run(["/usr/bin/sh", "-c", lock], env=env, timeout=3)
        self.assertEqual(proc.returncode, 0)
        self.assertEqual((spaced_home / "locks").read_text().splitlines(), ["hyprlock"])


if __name__ == "__main__":
    unittest.main()

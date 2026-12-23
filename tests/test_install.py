"""Exercise the installer without root, network access or a live desktop."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]
DESKTOP_PACKAGES = {
    "devtools", "kbd", "ufw",
    "cachyos/zen-browser-bin", "hyprpm", "qt6-imageformats",
    "fcitx5-gtk", "fcitx5-qt", "fcitx5-configtool", "pipewire-pulse", "pipewire-alsa",
    "networkmanager", "bluez", "bluez-utils", "blueman", "nm-connection-editor", "brightnessctl", "ddcutil", "power-profiles-daemon", "upower",
    "swayimg", "mpv", "file-roller", "eza", "bat", "wget", "ripgrep", "lazygit",
}


@unittest.skipIf(os.geteuid() == 0, "makepkg requires a regular user")
class InstallTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.home = self.root / "test home"
        self.home.mkdir()
        self.bin = self.root / "bin"
        self.bin.mkdir()
        self.log = self.root / "calls"
        self.log.touch()
        self.repo = self.root / "test checkout"
        for name in ("base", "nvim-yazi"):
            (self.repo / name).mkdir(parents=True)
        (self.repo / "base/.zshenv").write_text("managed")
        (self.repo / "base/.config/zsh").mkdir(parents=True)
        shutil.copy2(ROOT / "base/.config/zsh/.zprofile", self.repo / "base/.config/zsh")
        shutil.copytree(ROOT / "base/.config/systemd", self.repo / "base/.config/systemd")
        shutil.copytree(ROOT / "base/.config/matugen", self.repo / "base/.config/matugen")
        # Point only the test copy at a synthetic machine, independent of the host.
        self.cpuinfo = self.root / "cpuinfo"
        self.cpuinfo.write_text("vendor_id\t: AuthenticAMD\n")
        self.pci = self.root / "pci"
        self.pci.mkdir()
        script = self.repo / "install.sh"
        script.write_text((ROOT / "install.sh").read_text()
                          .replace("/sys/class/bluetooth", '"$TMPDIR/bluetooth"')
                          .replace("/proc/cpuinfo", '"$TMPDIR/cpuinfo"')
                          .replace('"/$dropin"', '"$TMPDIR/previous.conf"')
                          .replace("/sys/bus/pci/devices", '"$TMPDIR/pci"'))
        script.chmod(0o755)
        virt = self.bin / "systemd-detect-virt"
        virt.write_text('#!/bin/bash\n[[ ${GUEST:-0} == 1 ]]\n')
        virt.chmod(0o755)
        shutil.copy2(ROOT / ".stowrc", self.repo)
        for name in ("mikahayahi-cli", "mikahayahi-remote-desktop", "mikahayahi-system"):
            self.package(self.repo, name)
        helper = "packaging/mikahayahi-system/autologin.sh"
        shutil.copy2(ROOT / helper, self.repo / helper)
        for name in ("bash", "realpath", "readlink", "dirname", "mkdir", "mktemp", "rm",
                     "cp", "install", "grep", "sha256sum", "sed", "cmp"):
            (self.bin / name).symlink_to("/usr/bin/" + name)
        self.stub("sudo", """
if [[ $1 == ./cachyos-repo.sh ]]; then
    [[ $PWD == */cachyos-repo ]] || exit 7
    : > "$TMPDIR/configured"
fi
exit "${SUDO_STATUS:-0}" """)
        self.stub("pacman-conf", """
echo core
if [[ ${FRESH:-0} == 0 || -e $TMPDIR/configured ]]; then echo cachyos; fi""")
        self.stub("pacman", "exit 1")
        self.stub("curl", 'echo test > cachyos-repo.tar.xz')
        self.stub("tar", 'mkdir cachyos-repo')
        self.stub("git", 'mkdir -p "${!#}/packaging/kamimusubi"')
        self.stub("getent", 'echo "testuser:x:$EUID:1000::${HOME}:${LOGIN_SHELL:-/usr/bin/zsh}"')
        self.stub("makepkg", """
echo "building ${PWD##*/}" >> "$LOG"
if [[ $PWD == */mikahayahi-system ]]; then
    echo "${MIKAHAYAHI_AUTOLOGIN_USER-unset}" > "$TMPDIR/autologin"
fi
exit "${BUILD_STATUS:-0}" """)
        self.stub("systemctl", """
if [[ $* == *firewalld.service* ]]; then
    case $1 in
        list-unit-files) echo "${FIREWALL_UNITS:-}"; exit "${INSPECT_STATUS:-0}" ;;
        list-units) echo "${FIREWALL_LOADED:-}"; exit 0 ;;
    esac
fi
case $1 in
    list-unit-files) echo "${UNITS-NetworkManager.service disabled
bluetooth.service disabled}"; exit "${INSPECT_STATUS:-0}" ;;
    list-units) echo "${LOADED:-}" ;;
esac""")
        self.stub("ip", 'echo "${ADDRESSES:-}"; exit "${IP_STATUS:-0}"')
        for name in ("kamimusubi", "paru"):
            self.stub(name)

    def package(self, checkout, name):
        path = checkout / "packaging" / name / "PKGBUILD"
        path.parent.mkdir(parents=True)
        path.touch()

    def pci_device(self, vendor, driver, pci_class="0x030000"):
        device = self.pci / str(len(list(self.pci.iterdir())))
        device.mkdir()
        (device / "vendor").write_text(vendor + "\n")
        (device / "class").write_text(pci_class + "\n")
        if driver:
            (device / "driver").symlink_to("../drivers/" + driver)

    def stub(self, name, body=""):
        exe = self.bin / name
        exe.write_text(f'#!/bin/bash\necho "{name} $*" >> "$LOG"\n{body}\n')
        exe.chmod(0o755)

    def invoke(self, *args, code=0, answers="\n\n\n\n", **env):
        result = subprocess.run([self.repo / "install.sh", *args], cwd=self.root,
                                env=dict(HOME=str(self.home), PATH=str(self.bin),
                                         LOG=str(self.log), TMPDIR=str(self.root), **env),
                                input=answers, text=True, capture_output=True, timeout=10)
        self.assertEqual(result.returncode, code, (result.stdout, result.stderr))
        self.output = result.stdout
        self.errors = result.stderr
        return self.log.read_text().splitlines()

    def test_preview_does_not_install_or_clone(self):
        for args in [("--dry-run",), ("--packages-only", "--dry-run")]:
            with self.subTest(args=args):
                self.log.write_text("")
                calls = self.invoke(*args, FRESH="1", answers="")
                expected = ["pacman-conf --repo-list"]
                if "--packages-only" not in args:
                    expected += ["systemctl --user show-environment", f"getent passwd {os.geteuid()}"]
                    self.assertIn("Enable and start NetworkManager.service", self.output)
                    self.assertIn("Enable and start ufw.service", self.output)
                    self.assertIn("ufw.service", calls[-5])
                    self.assertIn("firewalld.service", calls[-4])
                    self.assertTrue(calls[-3].startswith("systemctl list-unit-files "))
                    self.assertTrue(calls[-2].startswith("systemctl list-units "))
                    self.assertEqual(calls[-1], "ip -o address show scope global")
                    calls = calls[:-5]
                self.assertEqual(calls, expected)
                self.assertIn("sudo ./cachyos-repo.sh", self.output)
                self.assertIn("cachyos/sunshine", self.output)
                self.assertLessEqual(DESKTOP_PACKAGES, set(self.output.split()))
                self.assertIn("skwd-paper-bin", self.output)
                self.assertIn("fcitx5-mozc-ut", self.output)
                self.assertIn("mikahayahi-remote-desktop", self.output)
                self.assertIn("TTY1 autologin", self.output)
                self.assertEqual("Link base" in self.output, "--packages-only" not in args)
                self.assertEqual(list(self.home.iterdir()), [])

    def prepare_desktop(self):
        self.stub("stow")
        for name in (".config/hypr/matugen/matugen-hyprland.lua",
                     ".config/hypr/hyprlock/matugen/matugen-hyprlock.conf",
                     ".config/kitty/matugen/colors-matugen.conf", ".cache/kamimusubi/theme.json"):
            file = self.home / name
            file.parent.mkdir(parents=True)
            file.touch()

    def test_full_install_enables_ufw_by_default_and_preserves_rules(self):
        self.prepare_desktop()
        for units in ("", "ufw.service disabled", "ufw.service enabled"):
            with self.subTest(units=units):
                self.log.write_text("")
                calls = self.invoke(LOGIN_SHELL="/bin/bash", FIREWALL_UNITS=units)
                self.assertEqual([c for c in calls if c.startswith("sudo ufw ") or
                                  (c.startswith("sudo systemctl ") and "ufw.service" in c)], [
                    "sudo ufw enable", "sudo systemctl enable --now ufw.service",
                    "sudo ufw status verbose",
                ])

    def test_unsafe_ufw_setup_skips_activation(self):
        self.prepare_desktop()
        for env in [
            {"SSH_CONNECTION": "remote"},
            {"FIREWALL_UNITS": "ufw.service masked"},
            {"FIREWALL_UNITS": "ip6tables.service enabled"},
            {"FIREWALL_LOADED": "nftables.service loaded active exited"},
            {"INSPECT_STATUS": "1"},
        ]:
            with self.subTest(env=env):
                self.log.write_text("")
                calls = self.invoke(LOGIN_SHELL="/bin/bash", **env)
                self.assertIn("Skipping UFW activation", self.errors)
                self.assertFalse(any(c.startswith("sudo ufw ") or
                                     (c.startswith("sudo systemctl ") and "ufw.service" in c)
                                     for c in calls))

    def test_connectivity_safeguards(self):
        (self.root / "bluetooth/hci0").mkdir(parents=True)
        self.prepare_desktop()
        nm = "sudo systemctl enable --now NetworkManager.service"
        bt = "sudo systemctl enable --now bluetooth.service"
        for env, expected in [
            ({}, [nm, bt]),
            ({"LOADED": "systemd-networkd.service loaded active running"}, [bt]),
            ({"LOADED": "dhcpcd@enp2s0.service loaded active running"}, [bt]),
            ({"UNITS": "systemd-networkd.socket enabled\nNetworkManager.service disabled\nbluetooth.service disabled"}, [bt]),
            ({"LOADED": "NetworkManager.service loaded active running"}, [bt]),
            ({"UNITS": "NetworkManager.service masked\nbluetooth.service masked-runtime"}, []),
            ({"UNITS": "NetworkManager.service enabled\nbluetooth.service enabled", "LOADED": "bluetooth.service loaded active running\nNetworkManager.service loaded active running"}, []),
            ({"LOADED": "NetworkManager.service loaded failed failed\nbluetooth.service loaded failed failed"}, []),
            ({"UNITS": "NetworkManager.service masked\nbluetooth.service enabled"}, ["sudo systemctl start bluetooth.service"]),
            ({"ADDRESSES": "2: eth0 inet 192.0.2.2/24 scope global eth0"}, [bt]),
            ({"IP_STATUS": "1"}, [bt]),
            ({"SSH_CONNECTION": "remote"}, [bt]),
            ({"INSPECT_STATUS": "1"}, []),
        ]:
            with self.subTest(env=env):
                self.log.write_text("")
                calls = self.invoke(LOGIN_SHELL="/bin/bash", **env)
                self.assertEqual([c for c in calls if c.startswith("sudo systemctl")
                                  and "ufw.service" not in c], expected)
        self.log.write_text("")
        self.invoke("--dry-run", UNITS="")
        self.assertIn("Enable and start bluetooth.service", self.output)
        self.assertNotIn("sudo systemctl", self.log.read_text())
        self.log.write_text("")
        self.assertNotIn("systemctl", " ".join(self.invoke("--packages-only")))

    def test_unsupported_options_stop_before_package_checks(self):
        for arg in ("--with-aur", "--with-remote-desktop", "--with-system",
                    "--kamimusubi-dir", "--help", "-h", "kamimusubi"):
            with self.subTest(arg=arg):
                self.assertEqual(self.invoke(arg, code=1), [])

    def test_amd_microcode_and_duplicate_gpus(self):
        self.pci_device("0x1002", "amdgpu")
        self.pci_device("0x1002", "amdgpu", "0x038000")
        self.pci_device("0x8086", "igc", "0x020000")
        self.pci_device("0x10de", "vfio-pci")
        self.invoke("--dry-run")
        calls = self.output.split()
        self.assertEqual(calls.count("vulkan-radeon"), 1)
        self.assertIn("amd-ucode", calls)
        self.assertFalse({"intel-ucode", "vulkan-intel", "nvidia-utils"} & set(calls))

    def test_intel_cpu_with_hybrid_graphics(self):
        self.cpuinfo.write_text("vendor_id\t: GenuineIntel\n")
        self.pci_device("0x8086", "i915")
        self.pci_device("0x10de", "nvidia", "0x030200")
        calls = self.invoke("--packages-only")
        packages = next(c for c in calls if c.startswith("sudo pacman -S cachyos/")).split()
        self.assertIn("WARNING: NVIDIA GPU detected", self.errors)
        self.assertLessEqual({"intel-ucode", "vulkan-intel"}, set(packages))
        self.assertNotIn("amd-ucode", packages)
        self.assertNotRegex(" ".join(calls), r"nvidia|nouveau")

    def test_nvidia_only_warns_once_without_selecting_a_driver(self):
        self.pci_device("0x10de", "nvidia")
        self.pci_device("0x10de", "nouveau")
        self.pci_device("0x10de", None)
        calls = self.invoke("--dry-run")
        self.assertNotIn("pacman -Qq", calls)
        self.assertEqual(self.errors.count("WARNING: NVIDIA GPU detected"), 1)
        self.assertNotIn("No supported PCI GPU", self.errors)
        self.assertNotRegex(self.output, r"nvidia|nouveau|vulkan-")
        self.assertIn("amd-ucode", self.output.split())

    def test_guest_skips_microcode_but_keeps_passthrough_gpu(self):
        self.pci_device("0x1002", "amdgpu")
        self.invoke("--dry-run", "--packages-only", GUEST="1")
        self.assertIn("vulkan-radeon", self.output.split())
        self.assertFalse({"amd-ucode", "intel-ucode"} & set(self.output.split()))

    def test_unknown_hardware_warns_without_guessing(self):
        self.cpuinfo.write_text("vendor_id : Unknown\n")
        self.pci_device("0x1234", None)
        self.invoke("--dry-run")
        self.assertIn("Unknown CPU vendor", self.errors)
        self.assertIn("No supported PCI GPU", self.errors)
        self.assertNotRegex(self.output, r"\b(?:amd-ucode|intel-ucode|vulkan-\w+|nvidia-utils)\b")

    def test_packages_only_installs_full_set_without_desktop_setup(self):
        self.stub("skwd-paper-v2")
        calls = self.invoke("--packages-only", MIKAHAYAHI_AUTOLOGIN_USER="unexpected")
        self.assertEqual((self.root / "autologin").read_text().strip(), "")
        self.assertEqual(calls[:3], ["pacman-conf --repo-list", "sudo -v",
                                     "sudo pacman -S base-devel git stow"])
        self.assertTrue(calls[3].startswith("sudo pacman -S cachyos/paru cachyos/sunshine "))
        self.assertLessEqual(DESKTOP_PACKAGES, set(calls[3].split()))
        self.assertNotIn("fcitx5-mozc", calls[3].split())
        self.assertNotIn("discord", calls[3].split())
        self.assertEqual(calls[4], "paru -S hyprcrop par_tui skwd-paper-bin mozc-ut fcitx5-mozc-ut")
        self.assertNotIn("--needed", " ".join(calls))
        self.assertTrue(calls[5].startswith("git clone --depth 1 https://github.com/ry2x/Kamimusubi.git "))
        self.assertEqual(calls[6:], ["makepkg -sif", "building kamimusubi",
                                     "makepkg -sif", "building mikahayahi-cli",
                                     "makepkg -sif", "building mikahayahi-remote-desktop",
                                     "makepkg -sif", "building mikahayahi-system"])
        self.assertEqual(list(self.home.iterdir()), [])

    def test_optional_packages_and_neologd(self):
        calls = self.invoke("--packages-only", answers="y\nYes\nY\n2\n")
        self.assertIn("discord", calls[3].split())
        self.assertEqual(calls[4], "paru -S hyprcrop par_tui skwd-paper-bin skwd-deck-bin "
                                   "skwd-drawing-model sonora-bin fcitx5-mozc-ext-neologd")
        self.assertNotIn("fcitx5-mozc", calls[3].split())

    def test_packages_only_preserves_previously_enabled_autologin(self):
        self.stub("pacman", '[[ $1 == -Qqo ]] && echo mikahayahi-system')
        template = Path("system/etc/systemd/system/getty@tty1.service.d/autologin.conf")
        (self.repo / template).parent.mkdir(parents=True)
        shutil.copy2(ROOT / template, self.repo / template)
        previous = self.root / "previous.conf"
        previous.write_text((ROOT / template).read_text().replace("@USER@", "previous"))
        self.invoke("--packages-only")
        self.assertEqual((self.root / "autologin").read_text().strip(), "previous")
        previous.write_text("# disabled\n")
        self.log.write_text("")
        self.assertNotIn("sudo -v", self.invoke("--packages-only", code=1))

    def test_preview_retries_invalid_input_and_keeps_choices_independent(self):
        calls = self.invoke("--dry-run", answers="oops\ny\nn\nyes\n3\n1\n")
        self.assertFalse(any(c.startswith("sudo ") for c in calls))
        self.assertIn("Please enter y or n", self.errors)
        self.assertIn("Please enter 1 or 2", self.errors)
        self.assertNotIn("discord", self.output.split())
        self.assertIn("skwd-deck-bin skwd-drawing-model sonora-bin mozc-ut fcitx5-mozc-ut", self.output)
        self.assertNotIn("fcitx5-mozc-ext-neologd", self.output)

    def test_incomplete_selection_stops_before_sudo(self):
        calls = self.invoke(answers="y\nn\n", code=1)
        self.assertEqual(calls, ["pacman-conf --repo-list"])
        self.assertIn("Input ended", self.errors)

    def test_authentication_failure_stops_install(self):
        calls = self.invoke("--packages-only", SUDO_STATUS="3", code=3)
        self.assertEqual(calls[1:], ["sudo -v"])

    def test_repo_query_failure_stops_before_sudo(self):
        self.stub("pacman-conf", "exit 2")
        calls = self.invoke("--packages-only", code=1)
        self.assertEqual(calls, ["pacman-conf --repo-list"])

    def test_fresh_arch_runs_repo_script_before_installing_sunshine(self):
        (self.bin / "sha256sum").unlink()
        self.stub("sha256sum", "read -r digest archive; [[ $archive == cachyos-repo.tar.xz ]]")
        calls = self.invoke("--packages-only", FRESH="1")
        self.assertIn("https://mirror.cachyos.org/cachyos-repo.tar.xz", calls[3])
        self.assertEqual(calls[4:8], ["sha256sum --check -", "tar -xJf cachyos-repo.tar.xz",
                                     "sudo ./cachyos-repo.sh", "pacman-conf --repo-list"])
        self.assertIn("cachyos/sunshine", calls[8])
        self.assertIn("building mikahayahi-system", calls)

    def test_invalid_archive_stops_before_extraction(self):
        calls = self.invoke("--packages-only", FRESH="1", code=1)
        self.assertTrue(calls[-1].startswith("curl "))
        self.assertFalse((self.root / "configured").exists())

    def test_no_package_install_if_repo_still_disabled(self):
        (self.bin / "sha256sum").unlink()
        self.stub("sha256sum", "read -r digest archive")
        self.stub("pacman-conf", "echo cachyos-v4")
        calls = self.invoke("--packages-only", code=1)
        self.assertEqual(calls[-2:], ["sudo ./cachyos-repo.sh", "pacman-conf --repo-list"])

    def test_build_failure_stops_install(self):
        calls = self.invoke("--packages-only", BUILD_STATUS="4", code=4)
        self.assertEqual(calls[-1], "building kamimusubi")

    @unittest.skipUnless(shutil.which("stow"), "requires GNU Stow")
    def test_stow_conflict_precedes_sudo_even_with_personal_adopt(self):
        (self.bin / "stow").symlink_to(shutil.which("stow"))
        (self.home / ".stowrc").write_text("--adopt\n")
        (self.home / ".zshenv").write_text("personal")
        calls = self.invoke(code=1)
        self.assertNotIn("sudo -v", calls)
        self.assertEqual((self.home / ".zshenv").read_text(), "personal")

    def test_missing_user_bus_stops_before_sudo(self):
        self.stub("systemctl", "exit 5")
        for args in [(), ("--dry-run",)]:
            self.log.write_text("")
            self.assertEqual(self.invoke(*args, code=1), [
                "pacman-conf --repo-list", "systemctl --user show-environment"])
            self.assertIn("systemd user session", self.errors)
            self.assertEqual(list(self.home.iterdir()), [])
        self.log.write_text("")
        self.invoke("--packages-only")

    def test_matugen_output_symlink_stops_before_sudo(self):
        css = self.home / ".config/gtk-3.0/gtk.css"
        css.parent.mkdir(parents=True)
        css.symlink_to(self.root / "personal")
        self.assertNotIn("sudo -v", self.invoke(code=1))
        self.assertIn(str(css), self.errors)
        self.assertTrue(css.is_symlink())

    def test_failed_backup_stops_before_linking_or_autologin(self):
        css = self.home / ".config/gtk-3.0/gtk.css"
        css.parent.mkdir(parents=True)
        css.write_text("personal")
        (self.bin / "cp").unlink()
        self.stub("cp", "exit 1")
        self.stub("stow")
        calls = self.invoke(code=1)
        self.assertFalse(any(c.startswith("stow ") and "--simulate" not in c for c in calls))
        self.assertNotIn("building mikahayahi-system", calls)
        self.assertEqual(css.read_text(), "personal")

    def test_missing_login_links_prevent_autologin(self):
        self.stub("stow")
        calls = self.invoke(code=1)
        self.assertIn("TTY1 startup files", self.errors)
        self.assertNotIn("building mikahayahi-system", calls)

    @unittest.skipUnless(shutil.which("stow") and shutil.which("matugen"), "requires Stow and Matugen")
    def test_theme_backup_and_non_zsh_login(self):
        for name in ("stow", "matugen"):
            (self.bin / name).symlink_to(shutil.which(name))
        paths = [".config/gtk-3.0/gtk.css", ".config/gtk-4.0/gtk.css",
                 ".config/cava/config", ".config/hyprcrop/config.toml"]
        for path in paths:
            file = self.home / path
            file.parent.mkdir(parents=True)
            file.write_text("personal " + path)
        state = self.root / "state dir"
        env = dict(XDG_STATE_HOME=str(state), LOGIN_SHELL="/bin/bash", SHELL="/bin/zsh")
        self.invoke("--dry-run", **env)
        for path in paths:
            self.assertIn(path, self.output)
        self.assertFalse(state.exists())
        self.invoke(**env)
        self.assertIn("Skipping autologin", self.errors)
        self.assertEqual((self.root / "autologin").read_text().strip(), "")
        backup, = (state / "mikahayahi/backups").iterdir()
        self.assertEqual(backup.stat().st_mode & 0o777, 0o700)
        for path in paths:
            self.assertEqual((backup / path).read_text(), "personal " + path)
            self.assertEqual((self.home / path).read_text(), "personal " + path)
        self.invoke(**env)
        self.assertEqual(len(list(backup.parent.iterdir())), 2)

    @unittest.skipUnless(shutil.which("stow") and shutil.which("matugen"), "requires Stow and Matugen")
    def test_desktop_and_reinstall(self):
        for name in ("stow", "matugen"):
            (self.bin / name).symlink_to(shutil.which(name))
        calls = self.invoke(answers="n\ny\nn\n2\n")
        self.assertEqual((self.root / "autologin").read_text().strip(), "testuser")
        packages = next(c for c in calls if c.startswith("sudo pacman -S cachyos/")).split()
        self.assertLessEqual(DESKTOP_PACKAGES, set(packages))
        self.assertIn("discord", packages)
        self.assertIn("paru -S hyprcrop par_tui skwd-paper-bin fcitx5-mozc-ext-neologd", calls)
        self.assertTrue((self.home / ".zshenv").is_symlink())
        user_units = self.home / ".config/systemd/user"
        self.assertIn("Wants=blueman-applet.service", (user_units / "hyprland-session.target.d/blueman.conf").read_text())
        self.assertIn("PartOf=hyprland-session.target", (user_units / "blueman-applet.service.d/hyprland.conf").read_text())
        self.assertIn("sudo systemctl enable --now NetworkManager.service", calls)
        calls = [c for c in calls if not c.startswith(("systemctl list-", "ip ", "sudo systemctl ", "sudo ufw "))]
        self.assertEqual(calls[-6:-3], ["building mikahayahi-remote-desktop", "kamimusubi init-config",
                                       "systemctl --user daemon-reload"])
        self.assertTrue(calls[-3].startswith("systemctl --user enable kamimusubi.service "))
        self.assertNotIn("awww-daemon.service", calls[-3])
        self.assertEqual(calls[-1], "building mikahayahi-system")
        palette = self.home / ".config/hypr/matugen/matugen-hyprland.lua"
        self.assertIn("primary =", palette.read_text())
        palette.write_text("personal")
        self.invoke()
        self.assertEqual(palette.read_text(), "personal")
        self.stub("systemctl", 'if [[ $2 == enable ]]; then exit 5; fi')
        self.log.write_text("")
        calls = self.invoke(code=5)
        self.assertNotIn("building mikahayahi-system", calls)

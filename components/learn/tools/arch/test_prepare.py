#!/usr/bin/env python3
"""Usage, argument parsing, device resolution and operation tests for prepare.sh.

prepare.sh partitions, formats and mounts disks, so no test touches a device.
Parser tests run a staged copy that stops at the "Operational Body" boundary,
so only the usage text, the argument parser and device resolution run.

Operation tests run the whole staged copy with /mnt and the cryptroot mapper
redirected into a temporary directory and every external command replaced by a
shim that only records its arguments. File commands (mktemp, cp, mv, rm, chmod)
and genfstab also act on the redirected /mnt copy so fstab handling is real;
their shims refuse any path outside that directory. Nothing is mounted,
formatted, encrypted or read from the host.

All identifiers are dummy values.
"""

import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().with_name("prepare.sh")
BOUNDARY = "# ==================== Operational Body ===================="
USAGE = "Usage: prepare.sh <y|n> --root <partition> --efi <partition>"
USAGE_DISK = "prepare.sh <y|n> --disk <disk>"
DUMMIES = "All ids above are dummies"
PROBE = 'printf "PARSED encrypt=%s root=%s boot=%s disk=%s\\n" "$encrypt" "$root" "$boot" "$disk"\n'
READLINK_OK = """#!/bin/sh
for arg do last=$arg; done
printf '%s\\n' "$last"
"""
READLINK_FAIL = """#!/bin/sh
exit 1
"""
READLINK_BY_ID = """#!/bin/sh
for arg do last=$arg; done
case $last in
  /dev/disk/by-id/disk-a) printf '%s\\n' /dev/nvme0n1 ;;
  *) exit 1 ;;
esac
"""

STAGED = ""


def setUpModule():
    global STAGED
    source = SCRIPT.read_text()
    if BOUNDARY not in source:
        raise AssertionError(f"missing boundary marker: {BOUNDARY}")
    STAGED = source.split(BOUNDARY, 1)[0] + PROBE


class PrepareTest(unittest.TestCase):
    readlink = READLINK_OK

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        bindir = Path(tmp.name) / "bin"
        bindir.mkdir()
        fake = bindir / "readlink"
        fake.write_text(self.readlink)
        fake.chmod(0o755)
        self.env = {"PATH": f"{bindir}:/usr/bin:/bin"}
        self.staged = Path(tmp.name) / "staged.sh"
        self.staged.write_text(STAGED)

    def run_prepare(self, *args, stdin=""):
        return subprocess.run(
            ["bash", str(self.staged), *args],
            input=stdin,
            capture_output=True,
            text=True,
            env=self.env,
        )

    def parsed(self, result):
        for line in result.stdout.splitlines():
            if line.startswith("PARSED "):
                return dict(item.split("=", 1) for item in line.split()[1:])
        self.fail(f"no PARSED line in stdout {result.stdout!r}")


class HelpTest(PrepareTest):
    def test_no_arguments_prints_usage(self):
        result = self.run_prepare()
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertIn(USAGE, result.stdout)
        self.assertIn(USAGE_DISK, result.stdout)
        self.assertIn(DUMMIES, result.stdout)
        self.assertNotIn("PARSED", result.stdout)

    def test_help_prints_usage(self):
        result = self.run_prepare("--help")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertIn(USAGE, result.stdout)
        self.assertIn(USAGE_DISK, result.stdout)
        self.assertNotIn("PARSED", result.stdout)

    def test_short_help_prints_usage(self):
        result = self.run_prepare("-h")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertIn(USAGE, result.stdout)


class ErrorTest(PrepareTest):
    CASES = {
        "missing y|n": ["--root", "/dev/sdz2", "--efi", "/dev/sdz1"],
        "invalid y|n": ["x", "--root", "/dev/sdz2", "--efi", "/dev/sdz1"],
        "missing partitions": ["y"],
        "missing root": ["y", "--efi", "/dev/sdz1"],
        "missing efi": ["y", "--root", "/dev/sdz2"],
        "empty root value": ["y", "--root", "", "--efi", "/dev/sdz1"],
        "missing option value": ["y", "--root"],
        "duplicate root": ["y", "--root", "/dev/sdz2", "--root", "/dev/sdz3"],
        "duplicate efi": ["y", "--root", "/dev/sdz2", "--efi", "/dev/sdz1", "--efi", "/dev/sdz1"],
        "duplicate disk": ["y", "--disk", "/dev/sdz", "--disk", "/dev/sdy"],
        "disk with root": ["y", "--disk", "/dev/sdz", "--root", "/dev/sdz2"],
        "disk with efi": ["y", "--disk", "/dev/sdz", "--efi", "/dev/sdz1"],
        "disk with partitions": [
            "y",
            "--root",
            "/dev/sdz2",
            "--efi",
            "/dev/sdz1",
            "--disk",
            "/dev/sdz",
        ],
        "unknown option": ["y", "--root", "/dev/sdz2", "--bogus", "x"],
        "extra argument": ["y", "--root", "/dev/sdz2", "n"],
        "help with other arguments": ["--help", "y"],
        "help after arguments": ["y", "--root", "/dev/sdz2", "--help"],
    }

    def test_usage_errors_exit_non_zero(self):
        for name, args in self.CASES.items():
            with self.subTest(name):
                result = self.run_prepare(*args)
                self.assertNotEqual(0, result.returncode, name)
                self.assertIn(USAGE, result.stderr, name)
                self.assertNotIn("PARSED", result.stdout, name)


class ParsedTest(PrepareTest):
    def test_direct_paths(self):
        result = self.run_prepare("n", "--root", "/dev/sdz2", "--efi", "/dev/sdz1")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(
            {"encrypt": "n", "root": "/dev/sdz2", "boot": "/dev/sdz1", "disk": ""},
            self.parsed(result),
        )

    def test_uuid_is_normalised_to_by_uuid(self):
        result = self.run_prepare(
            "y",
            "--root",
            "UUID=11111111-2222-3333-4444-555555555555",
            "--efi",
            "/dev/disk/by-uuid/1111-2222",
        )
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(
            {
                "encrypt": "y",
                "root": "/dev/disk/by-uuid/11111111-2222-3333-4444-555555555555",
                "boot": "/dev/disk/by-uuid/1111-2222",
                "disk": "",
            },
            self.parsed(result),
        )


class DiskDerivationTest(PrepareTest):
    def test_sd_disk_derives_partitions(self):
        result = self.run_prepare("y", "--disk", "/dev/sdz")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(
            {"encrypt": "y", "root": "/dev/sdz2", "boot": "/dev/sdz1", "disk": "/dev/sdz"},
            self.parsed(result),
        )

    def test_nvme_disk_uses_p_separator(self):
        result = self.run_prepare("n", "--disk", "/dev/nvme0n1")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(
            {
                "encrypt": "n",
                "root": "/dev/nvme0n1p2",
                "boot": "/dev/nvme0n1p1",
                "disk": "/dev/nvme0n1",
            },
            self.parsed(result),
        )

    def test_mmc_disk_uses_p_separator(self):
        result = self.run_prepare("n", "--disk", "/dev/mmcblk0")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(
            {
                "encrypt": "n",
                "root": "/dev/mmcblk0p2",
                "boot": "/dev/mmcblk0p1",
                "disk": "/dev/mmcblk0",
            },
            self.parsed(result),
        )


class ByIdDiskTest(PrepareTest):
    readlink = READLINK_BY_ID

    def test_by_id_disk_resolves_before_deriving_partitions(self):
        result = self.run_prepare("n", "--disk", "/dev/disk/by-id/disk-a")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(
            {
                "encrypt": "n",
                "root": "/dev/nvme0n1p2",
                "boot": "/dev/nvme0n1p1",
                "disk": "/dev/nvme0n1",
            },
            self.parsed(result),
        )


class UnresolvedTest(PrepareTest):
    readlink = READLINK_FAIL

    def test_unresolved_root_is_usage_error(self):
        result = self.run_prepare("n", "--root", "/dev/sdz2", "--efi", "/dev/sdz1")
        self.assertNotEqual(0, result.returncode)
        self.assertIn(USAGE, result.stderr)
        self.assertNotIn("PARSED", result.stdout)

    def test_unresolved_disk_is_usage_error(self):
        result = self.run_prepare("n", "--disk", "/dev/sdz")
        self.assertNotEqual(0, result.returncode)
        self.assertIn(USAGE, result.stderr)
        self.assertNotIn("PARSED", result.stdout)


# Deterministic genfstab output, and the fstab content the fixture disk starts
# with, so a replacement can be told apart from the preserved original.
GENFSTAB_TEXT = (
    "UUID=1111-2222 / btrfs rw,noatime,subvol=@ 0 0\n"
    "UUID=1111-2222 /home btrfs rw,noatime,subvol=@home 0 0\n"
)
ORIGINAL_FSTAB = "UUID=9999-8888 / btrfs rw,subvol=@ 0 0\n"

# Base command shim. MOUNTPOINT_EXIT and FAIL_CASE are substituted when the
# shim is written: the first controls the mountpoint answer, the second lets one
# command fail on matching arguments so a failure path can be exercised.
#
# genfstab writes its output before FAIL_CASE runs, so a failed generation
# still leaves a non empty temp file. File commands (mktemp, cp, mv, rm, chmod)
# are only applied to paths inside $MNT: the guard refuses anything else, so no
# real mount or host file is ever touched.
SHIM = """#!/bin/sh
printf '%s %s\\n' "${0##*/}" "$*" >> "$LOG"
guard() {
  case $1 in
    "$MNT"/*) return 0 ;;
  esac
  printf 'shim refused %s\\n' "$1" >&2
  exit 97
}
case ${0##*/} in
  genfstab) printf '%s' "$FSTAB_TEXT" ;;
esac
FAIL_CASE
case ${0##*/} in
  readlink)
    for arg do last=$arg; done
    printf '%s\\n' "$last"
    ;;
  mountpoint) exit MOUNTPOINT_EXIT ;;
  mktemp)
    guard "$1"
    exec /usr/bin/mktemp "$1"
    ;;
  cp|mv)
    for arg do last=$arg; done
    guard "$1"; guard "$last"
    exec /usr/bin/${0##*/} "$1" "$last"
    ;;
  rm)
    for arg do last=$arg; done
    guard "$last"
    exec /usr/bin/rm -f "$last"
    ;;
  chmod)
    for arg do last=$arg; done
    guard "$last"
    # Commands the script only records (the crypt keyfile) never exist here.
    [ -e "$last" ] || exit 0
    case $1 in
      --reference=*)
        guard "${1#--reference=}"
        exec /usr/bin/chmod "$1" "$last"
        ;;
      *) exec /usr/bin/chmod "$1" "$last" ;;
    esac
    ;;
esac
exit 0
"""

MOCKED = (
    "parted",
    "ping",
    "timedatectl",
    "cat",
    "mkfs.fat",
    "mkfs.btrfs",
    "cryptsetup",
    "mountpoint",
    "mount",
    "umount",
    "btrfs",
    "findmnt",
    "genfstab",
    "cp",
    "diff",
    "dd",
    "chmod",
    "mkdir",
    "readlink",
    "mktemp",
    "mv",
    "rm",
)

NO_FORMAT = (
    "mkfs.fat",
    "mkfs.btrfs",
    "btrfs",
    "genfstab",
    "cp",
    "diff",
    "dd",
    "chmod",
    "mktemp",
    "mv",
    "rm",
)


class OperationTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        root = Path(tmp.name)
        self.mnt = root / "mnt"
        self.mnt.mkdir()
        self.mapper = root / "mapper"
        self.bindir = root / "bin"
        self.bindir.mkdir()
        self.log = root / "commands.log"
        self.log.write_text("")
        self.mountpoint = 1
        self.failures = {}
        self.write_shims()
        self.staged = root / "prepare.sh"
        # Full script with /mnt and the cryptroot mapper moved into temp paths.
        self.staged.write_text(
            SCRIPT.read_text()
            .replace("/dev/mapper/cryptroot", str(self.mapper))
            .replace("/mnt", str(self.mnt))
        )
        self.env = {
            "PATH": f"{self.bindir}:/usr/bin:/bin",
            "LOG": str(self.log),
            "MNT": str(self.mnt),
            "FSTAB_TEXT": GENFSTAB_TEXT,
        }

    def write_shims(self):
        """Write one shim per mocked command, adding its configured failure case."""
        for name in MOCKED:
            pattern = self.failures.get(name)
            fail_case = "" if pattern is None else f'case "$*" in {pattern}) exit 1 ;; esac\n'
            shim = self.bindir / name
            shim.write_text(
                SHIM.replace("MOUNTPOINT_EXIT", str(self.mountpoint)).replace(
                    "FAIL_CASE", fail_case
                )
            )
            shim.chmod(0o755)

    def run_with_failures(self, *args, failures, mountpoint=1, stdin=""):
        """Run one failure subcase with fresh shims and an empty command record."""
        self.failures = failures
        self.mountpoint = mountpoint
        self.log.write_text("")
        self.write_shims()
        return self.run_prepare(*args, stdin=stdin)

    def run_prepare(self, *args, stdin=""):
        return subprocess.run(
            ["bash", str(self.staged), *args],
            input=stdin,
            capture_output=True,
            text=True,
            env=self.env,
        )

    def commands(self):
        return self.log.read_text().splitlines()

    def matching(self, name):
        return [line for line in self.commands() if line.split(" ", 1)[0] == name]

    def fstab_fixture(self):
        """Create the mounted root's etc directory with an existing fstab."""
        etc = self.mnt / "etc"
        etc.mkdir(exist_ok=True)
        fstab = etc / "fstab"
        fstab.write_text(ORIGINAL_FSTAB)
        fstab.chmod(0o600)
        return fstab

    def etc_entries(self):
        """Names in the fixture etc directory, so a leftover temp file shows up."""
        return sorted(entry.name for entry in (self.mnt / "etc").iterdir())

    def assert_not_prepared(self, result):
        names = {line.split(" ", 1)[0] for line in self.commands()}
        for name in NO_FORMAT:
            self.assertNotIn(name, names, result.stdout)
        self.assertEqual(
            [], [line for line in self.commands() if "mkpart" in line or "mklabel" in line]
        )
        self.assertEqual([], [line for line in self.matching("cryptsetup") if "luks" in line])

    def assert_mount_only(self, result, encrypted):
        """Mount-only never partitions, formats or creates directories."""
        self.assert_not_prepared(result)
        names = {line.split(" ", 1)[0] for line in self.commands()}
        self.assertNotIn("parted", names, result.stdout)
        self.assertNotIn("mkdir", names, result.stdout)
        if not encrypted:
            self.assertNotIn("cryptsetup", names, result.stdout)

    def test_mount_plain_missing(self):
        result = self.run_prepare("n", "--root", "/dev/sdz2", "--efi", "/dev/sdz1")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assert_mount_only(result, encrypted=False)
        self.assertIn("Mount Only Report", result.stdout)
        self.assertIn("Fstab: missing", result.stdout)
        self.assertNotIn("Keyfile", result.stdout)
        self.assertNotIn("(y/N)", result.stdout)
        self.assertIn(f"mount -o subvol=@ /dev/sdz2 {self.mnt}", self.commands())
        self.assertEqual([f"findmnt -R -M {self.mnt}"], self.matching("findmnt"))

    def test_mount_plain_present(self):
        (self.mnt / "etc").mkdir()
        (self.mnt / "etc" / "fstab").write_text("")
        result = self.run_prepare("n", "--root", "/dev/sdz2", "--efi", "/dev/sdz1")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assert_mount_only(result, encrypted=False)
        self.assertIn("Fstab: present", result.stdout)

    def test_mount_encrypted_missing(self):
        result = self.run_prepare("y", "--root", "/dev/sdz2", "--efi", "/dev/sdz1")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(["cryptsetup open /dev/sdz2 cryptroot"], self.matching("cryptsetup"))
        self.assertIn(f"mount -o subvol=@ {self.mapper} {self.mnt}", self.commands())
        self.assert_mount_only(result, encrypted=True)
        self.assertIn("Fstab: missing", result.stdout)
        self.assertIn("Keyfile: missing", result.stdout)
        self.assertNotIn("(y/N)", result.stdout)

    def test_mount_existing_mapping_key(self):
        self.mapper.write_text("")
        (self.mnt / "root").mkdir()
        (self.mnt / "root" / "crypt.keyfile").write_text("")
        result = self.run_prepare("y", "--root", "/dev/sdz2", "--efi", "/dev/sdz1")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual([], self.matching("cryptsetup"))
        self.assertIn(f"mount -o subvol=@ {self.mapper} {self.mnt}", self.commands())
        self.assert_mount_only(result, encrypted=True)
        self.assertIn("Keyfile: present", result.stdout)

    def test_disk_declined(self):
        result = self.run_prepare("y", "--disk", "/dev/sdz", stdin="n\nn\nn\nn\n")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assert_not_prepared(result)
        self.assertEqual(4, result.stdout.count("(y/N)"), result.stdout)
        self.assertIn("Skipping Disk Partitioning", result.stdout)
        self.assertIn("Skipping Disk Formatting", result.stdout)
        self.assertIn("Skipping Crypt File", result.stdout)
        self.assertIn("Skipping Fstab Generation", result.stdout)
        self.assertEqual(["cryptsetup open /dev/sdz2 cryptroot"], self.matching("cryptsetup"))

    def test_disk_accepted(self):
        # Mocked commands create nothing, so pre-create what the script expects
        # to already exist on the mounted root (directories, fstab).
        fstab = self.fstab_fixture()
        result = self.run_prepare("y", "--disk", "/dev/sdz", stdin="y\ny\ny\ny\n")
        self.assertEqual(0, result.returncode, result.stderr)
        self.assertEqual(4, result.stdout.count("(y/N)"), result.stdout)
        self.assertEqual(
            [
                "parted /dev/sdz print",
                "parted /dev/sdz mklabel gpt",
                "parted /dev/sdz mkpart primary fat32 1MiB 301MiB",
                "parted /dev/sdz set 1 esp on",
                "parted /dev/sdz mkpart primary btrfs 301MiB 100%",
                "parted /dev/sdz print",
            ],
            self.matching("parted"),
        )
        self.assertEqual(["mkfs.fat -F32 /dev/sdz1 -n BOOT"], self.matching("mkfs.fat"))
        self.assertEqual([f"mkfs.btrfs {self.mapper} -L ROOT"], self.matching("mkfs.btrfs"))
        self.assertEqual(
            [
                "cryptsetup luksFormat --type luks1 /dev/sdz2",
                "cryptsetup open /dev/sdz2 cryptroot",
                "cryptsetup luksAddKey /dev/sdz2 " + f"{self.mnt}/root/crypt.keyfile",
                "cryptsetup luksHeaderBackup /dev/sdz2 --header-backup-file "
                + f"{self.mnt}/root/lukshdr.img",
            ],
            self.matching("cryptsetup"),
        )
        self.assertEqual(
            [
                f"btrfs sub cr {self.mnt}/@",
                f"btrfs sub cr {self.mnt}/@home",
                f"btrfs sub cr {self.mnt}/@log",
                f"btrfs sub cr {self.mnt}/@snapshots",
            ],
            self.matching("btrfs"),
        )
        self.assertEqual(
            [
                f"mkdir -p {self.mnt}/root {self.mnt}/etc {self.mnt}/boot/efi "
                f"{self.mnt}/home {self.mnt}/var/log {self.mnt}/.snapshots"
            ],
            self.matching("mkdir"),
        )
        self.assertEqual(
            [f"dd bs=512 count=4 if=/dev/random of={self.mnt}/root/crypt.keyfile iflag=fullblock"],
            self.matching("dd"),
        )
        self.assertEqual([f"genfstab -U {self.mnt}"], self.matching("genfstab"))
        self.assertIn(f"mount -o subvol=@ {self.mapper} {self.mnt}", self.commands())

        # The replacement is complete, the original is backed up verbatim and
        # the file keeps the original mode; no temp file is left behind.
        fstab_bkp = self.mnt / "etc" / "fstab.bkp"
        self.assertEqual(ORIGINAL_FSTAB, fstab_bkp.read_text())
        self.assertEqual(GENFSTAB_TEXT, fstab.read_text())
        self.assertEqual(0o600, fstab.stat().st_mode & 0o777)
        self.assertEqual(["fstab", "fstab.bkp"], self.etc_entries())

        self.assertIn(f"chmod 000 {self.mnt}/root/crypt.keyfile", self.matching("chmod"))
        self.assertEqual([f"cp {self.mnt}/etc/fstab {self.mnt}/etc/fstab.bkp"], self.matching("cp"))
        self.assertEqual(
            [f"diff {self.mnt}/etc/fstab {self.mnt}/etc/fstab.bkp"], self.matching("diff")
        )

    def test_disk_fresh_fstab_success(self):
        # No existing fstab: nothing is backed up and the new file is 0644.
        (self.mnt / "etc").mkdir()
        result = self.run_prepare("y", "--disk", "/dev/sdz", stdin="n\nn\nn\ny\n")
        self.assertEqual(0, result.returncode, result.stderr)
        fstab = self.mnt / "etc" / "fstab"
        self.assertEqual(GENFSTAB_TEXT, fstab.read_text())
        self.assertEqual(0o644, fstab.stat().st_mode & 0o777)
        self.assertEqual([], self.matching("cp"))
        self.assertEqual([], self.matching("diff"))
        self.assertEqual(["fstab"], self.etc_entries())

    # A failed generation and a failed backup both stop the run before the
    # rename, so fstab keeps its original content and mode and the temp file is
    # discarded rather than renamed onto fstab.
    FSTAB_FAILURES = {
        "genfstab": {"genfstab": "*"},
        "backup": {"cp": "*"},
    }

    def test_disk_failed_fstab_step_keeps_fstab_and_cleans_temp(self):
        for name, failures in self.FSTAB_FAILURES.items():
            with self.subTest(name):
                fstab = self.fstab_fixture()
                result = self.run_with_failures(
                    "y", "--disk", "/dev/sdz", stdin="n\nn\nn\ny\n", failures=failures
                )
                self.assertNotEqual(0, result.returncode)
                self.assertEqual(ORIGINAL_FSTAB, fstab.read_text())
                self.assertEqual(0o600, fstab.stat().st_mode & 0o777)
                self.assertEqual([], self.matching("chmod"))
                self.assertEqual([], self.matching("mv"))
                self.assertEqual([], self.matching("diff"))
                self.assertEqual(["fstab"], self.etc_entries())

    ################## Failure Propagation #####################
    # One failing command must stop the run before any later step, so the
    # failure shims below assert both the non zero exit and the operations
    # that never ran.

    # Unlock is shared by both modes, but only --disk can have formatted root
    # beforehand, so both are exercised: the disk subcase proves a failed open
    # stops before mkfs.btrfs, which mount-only alone cannot show.
    UNLOCK_CASES = {
        "mount only": {
            "args": ("y", "--root", "/dev/sdz2", "--efi", "/dev/sdz1"),
            "stdin": "",
            "cryptsetup": ["cryptsetup open /dev/sdz2 cryptroot"],
            "mkfs.fat": [],
        },
        "disk format": {
            "args": ("y", "--disk", "/dev/sdz"),
            "stdin": "n\ny\n",
            "cryptsetup": [
                "cryptsetup luksFormat --type luks1 /dev/sdz2",
                "cryptsetup open /dev/sdz2 cryptroot",
            ],
            "mkfs.fat": ["mkfs.fat -F32 /dev/sdz1 -n BOOT"],
        },
    }

    def test_failed_unlock_stops_before_format_and_mount(self):
        for name, case in self.UNLOCK_CASES.items():
            with self.subTest(name):
                result = self.run_with_failures(
                    *case["args"], stdin=case["stdin"], failures={"cryptsetup": "open*"}
                )
                self.assertNotEqual(0, result.returncode)
                self.assertEqual(case["cryptsetup"], self.matching("cryptsetup"), result.stdout)
                self.assertEqual(case["mkfs.fat"], self.matching("mkfs.fat"))
                # Root is never formatted on a mapper that did not open.
                self.assertEqual([], self.matching("mkfs.btrfs"))
                self.assertEqual([], self.matching("btrfs"))
                self.assertEqual([], self.matching("mount"))
                self.assertEqual([], self.matching("umount"))
                self.assertEqual([], self.matching("findmnt"))
                self.assertNotIn("Mount Only Report", result.stdout)
                self.assertNotIn("Keyfile", result.stdout)
                self.assertNotIn("Fstab", result.stdout)

    def test_failed_format_mount_stops_before_subvolumes(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="n\ny\n",
            failures={"mount": f'*" {self.mnt}"'},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual([f"mount {self.mapper} {self.mnt}"], self.matching("mount"), result.stdout)
        self.assertEqual([], self.matching("btrfs"))
        self.assertEqual([], self.matching("findmnt"))
        self.assertEqual([], self.matching("dd"))
        self.assertEqual([], self.matching("chmod"))
        self.assertEqual([], self.matching("genfstab"))
        self.assertEqual([], self.matching("cp"))
        self.assertNotIn("Keyfile", result.stdout)
        self.assertNotIn("Generate Crypt File", result.stdout)
        self.assertNotIn("Generate Fstab", result.stdout)

    def test_failed_root_mount_stops_later_mounts(self):
        result = self.run_with_failures(
            "n",
            "--root",
            "/dev/sdz2",
            "--efi",
            "/dev/sdz1",
            failures={"mount": '*"subvol=@ "*'},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual(
            [f"mount -o subvol=@ /dev/sdz2 {self.mnt}"], self.matching("mount"), result.stdout
        )
        self.assertEqual([], self.matching("umount"))
        self.assertEqual([], self.matching("findmnt"))
        self.assertNotIn("Mount Only Report", result.stdout)
        self.assertNotIn("Fstab", result.stdout)

    def test_failed_child_mount_stops_later_mounts(self):
        targets = ["home", "var/log", ".snapshots", "boot/efi"]
        for index, target in enumerate(targets):
            with self.subTest(target):
                result = self.run_with_failures(
                    "n",
                    "--root",
                    "/dev/sdz2",
                    "--efi",
                    "/dev/sdz1",
                    failures={"mount": f'*"{self.mnt}/{target}"'},
                )
                self.assertNotEqual(0, result.returncode)
                self.assertEqual(
                    1,
                    len(
                        [
                            line
                            for line in self.matching("mount")
                            if line.endswith(f" {self.mnt}/{target}")
                        ]
                    ),
                    result.stdout,
                )
                for later in targets[index + 1 :]:
                    self.assertEqual(
                        [],
                        [
                            line
                            for line in self.matching("mount")
                            if line.endswith(f" {self.mnt}/{later}")
                        ],
                        result.stdout,
                    )
                self.assertEqual([], self.matching("findmnt"))
                self.assertNotIn("Mount Only Report", result.stdout)

    def test_failed_unmount_stops_before_remount(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="n\ny\n",
            mountpoint=0,
            failures={"umount": "*"},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual([f"mkfs.btrfs {self.mapper} -L ROOT"], self.matching("mkfs.btrfs"))
        self.assertEqual([f"umount {self.mnt}"], self.matching("umount"), result.stdout)
        self.assertEqual([], self.matching("mount"))
        self.assertEqual([], self.matching("findmnt"))
        self.assertEqual([], self.matching("genfstab"))
        self.assertNotIn("Keyfile", result.stdout)
        self.assertNotIn("Generate Crypt File", result.stdout)
        self.assertNotIn("Generate Fstab", result.stdout)

    def test_failed_parted_stops_before_format_and_mount(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="y\n",
            failures={"parted": "*mklabel*"},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual(
            ["parted /dev/sdz print", "parted /dev/sdz mklabel gpt"],
            self.matching("parted"),
            result.stdout,
        )
        self.assertEqual([], self.matching("mkfs.fat"))
        self.assertEqual([], self.matching("mkfs.btrfs"))
        self.assertEqual([], self.matching("cryptsetup"))
        self.assertEqual([], self.matching("mount"))
        self.assertEqual([], self.matching("btrfs"))

    def test_failed_efi_format_stops_before_luks_and_root_format(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="n\ny\n",
            failures={"mkfs.fat": "*"},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual(["mkfs.fat -F32 /dev/sdz1 -n BOOT"], self.matching("mkfs.fat"))
        self.assertEqual([], self.matching("cryptsetup"))
        self.assertEqual([], self.matching("mkfs.btrfs"))
        self.assertEqual([], self.matching("mount"))
        self.assertEqual([], self.matching("btrfs"))

    def test_failed_luks_format_stops_before_open(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="n\ny\n",
            failures={"cryptsetup": "luksFormat*"},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual(
            ["cryptsetup luksFormat --type luks1 /dev/sdz2"],
            self.matching("cryptsetup"),
            result.stdout,
        )
        self.assertEqual([], self.matching("mkfs.btrfs"))
        self.assertEqual([], self.matching("mount"))
        self.assertEqual([], self.matching("btrfs"))

    def test_failed_root_format_stops_before_mount_and_subvolumes(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="n\ny\n",
            failures={"mkfs.btrfs": "*"},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual(
            [f"mkfs.btrfs {self.mapper} -L ROOT"],
            self.matching("mkfs.btrfs"),
            result.stdout,
        )
        self.assertEqual([], self.matching("mount"))
        self.assertEqual([], self.matching("btrfs"))
        self.assertEqual([], self.matching("findmnt"))

    def test_failed_first_subvolume_stops_before_later_subvolumes_and_mounts(self):
        result = self.run_with_failures(
            "y",
            "--disk",
            "/dev/sdz",
            stdin="n\ny\n",
            failures={"btrfs": "sub*cr*"},
        )
        self.assertNotEqual(0, result.returncode)
        self.assertEqual(
            [f"btrfs sub cr {self.mnt}/@"], self.matching("btrfs"), result.stdout
        )
        self.assertEqual([f"mount {self.mapper} {self.mnt}"], self.matching("mount"))
        self.assertEqual([], self.matching("umount"))
        self.assertEqual([], self.matching("findmnt"))
        self.assertEqual([], self.matching("genfstab"))

    def test_failed_keyfile_step_stops_before_next_step(self):
        keyfile = f"{self.mnt}/root/crypt.keyfile"
        cases = {
            "dd": {
                "failures": {"dd": "*"},
                "chmod": [],
                "cryptsetup": ["cryptsetup open /dev/sdz2 cryptroot"],
            },
            "luksAddKey": {
                "failures": {"cryptsetup": "luksAddKey*"},
                "chmod": [f"chmod 000 {keyfile}"],
                "cryptsetup": [
                    "cryptsetup open /dev/sdz2 cryptroot",
                    f"cryptsetup luksAddKey /dev/sdz2 {keyfile}",
                ],
            },
        }
        for name, case in cases.items():
            with self.subTest(name):
                result = self.run_with_failures(
                    "y",
                    "--disk",
                    "/dev/sdz",
                    stdin="n\nn\ny\n",
                    failures=case["failures"],
                )
                self.assertNotEqual(0, result.returncode)
                self.assertEqual(
                    [f"dd bs=512 count=4 if=/dev/random of={keyfile} iflag=fullblock"],
                    self.matching("dd"),
                    result.stdout,
                )
                self.assertEqual(case["chmod"], self.matching("chmod"))
                self.assertEqual(case["cryptsetup"], self.matching("cryptsetup"))
                self.assertEqual(
                    [],
                    [
                        line
                        for line in self.matching("cryptsetup")
                        if "luksHeaderBackup" in line
                    ],
                )
                self.assertEqual([], self.matching("genfstab"))


class SyntaxTest(unittest.TestCase):
    def test_script_parses(self):
        result = subprocess.run(["bash", "-n", str(SCRIPT)], capture_output=True, text=True)
        self.assertEqual(0, result.returncode, result.stderr)


if __name__ == "__main__":
    unittest.main()

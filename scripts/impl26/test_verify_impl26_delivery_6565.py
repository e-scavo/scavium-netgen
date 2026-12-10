#!/usr/bin/env python3
"""Strict 6565 delivery regressions: copies across devices and sealed history."""
from contextlib import contextmanager
import errno
import io
import json
import os
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from scripts.impl26 import verify_impl26_delivery_6565 as v
from scripts.impl26 import verify_impl26_delivery_6564_1 as previous

VICTIM = "cmd/scavium-faucet/internal/funding/verify.go"


class Verify6565(unittest.TestCase):
    @contextmanager
    def shadow(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6565-fixture-") as directory:
            root = Path(directory) / "scavium-netgen"
            root.mkdir()
            v.copy_files(v.ROOT, root, v.all_verification_names(v.ROOT))
            yield root

    def reseal_entry(self, root, name):
        """Attack fixture: changing the manifest must not bypass prior history."""
        manifest = root / v.MANIFEST
        rows = manifest.read_text("utf-8").splitlines()
        key = v.core.ROOT_PART + name
        digest = v.core.sha_file(root / name)
        rows = [digest + "  " + key if line.endswith("  " + key) else line for line in rows]
        manifest.write_text("\n".join(rows) + "\n", encoding="utf-8")

    def test_exact_delivery_and_historical_replay(self):
        result = v.verify(v.ROOT)
        self.assertEqual("PASS", result["status"])
        self.assertEqual("6565", result["cut"])
        self.assertEqual("PASS", result["historical_6564_1_shadow"])
        self.assertFalse(result["hardlinks_used"])

    def test_prior_cli_delegates_to_current_sealed_cut(self):
        result = previous.verify(previous.ROOT)
        self.assertEqual("PASS", result["status"])
        self.assertEqual("6565", result["cut"])
        self.assertEqual(3, result["timeout_changes_reconciled"])

    def test_hardlinks_forbidden_entire_history(self):
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            self.assertEqual("PASS", v.verify(v.ROOT)["status"])
            link.assert_not_called()

    def test_real_cross_filesystem_history_if_available(self):
        source_device = v.ROOT.stat().st_dev
        candidates = [Path("/dev/shm"), Path("/tmp"), Path("/var/tmp")]
        alternate = next((p for p in candidates if p.is_dir()
                          and os.access(p, os.W_OK | os.X_OK)
                          and p.stat().st_dev != source_device), None)
        if alternate is None:
            self.skipTest("host offers no writable second filesystem")
        copied_between_devices = []
        original_copy = shutil.copyfile

        def tracked_copy(source, target, *args, **kwargs):
            if Path(source).stat().st_dev != Path(target).parent.stat().st_dev:
                copied_between_devices.append((source, target))
            return original_copy(source, target, *args, **kwargs)

        with tempfile.TemporaryDirectory(prefix="scavium-6565-exdev-", dir=alternate) as temp:
            with patch("tempfile.tempdir", temp), patch("shutil.copyfile", side_effect=tracked_copy):
                self.assertEqual("PASS", v.verify(v.ROOT)["status"])
        self.assertTrue(copied_between_devices, "verification must actually copy between devices")

    def test_negative_fixture_copies_are_independent(self):
        before = v.core.sha_file(v.ROOT / VICTIM)
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            with self.shadow() as root:
                source = (v.ROOT / VICTIM).stat()
                copied = (root / VICTIM).stat()
                # Stop before any write if a regression ever shares an inode.
                self.assertNotEqual((source.st_dev, source.st_ino),
                                    (copied.st_dev, copied.st_ino))
                (root / VICTIM).write_bytes(b"isolated fixture mutation")
                self.assertEqual(before, v.core.sha_file(v.ROOT / VICTIM))
            link.assert_not_called()

    def test_source_tamper_identifies_exact_file_and_hashes(self):
        with self.shadow() as root:
            before = v.core.sha_file(root / VICTIM)
            (root / VICTIM).write_bytes((root / VICTIM).read_bytes() + b"\n// changed after seal\n")
            after = v.core.sha_file(root / VICTIM)
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual({"condition": "sha256_mismatch", "path": VICTIM,
                              "expected_sha256": before, "actual_sha256": after},
                             raised.exception.details)

    def test_archived_preimage_tamper_rejected_even_after_manifest_edit(self):
        with self.shadow() as root:
            name = v.archive_name("scripts/impl26/verify_impl26_delivery_6564_1.py")
            (root / name).write_bytes((root / name).read_bytes() + b"\n# altered original\n")
            self.reseal_entry(root, name)
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("sha256_mismatch", raised.exception.details["condition"])
            self.assertEqual(name, raised.exception.details["path"])

    def test_audit_prefix_tamper_rejected_even_after_manifest_edit(self):
        with self.shadow() as root:
            audit = root / v.AUDIT
            data = bytearray(audit.read_bytes())
            data[0] ^= 1
            audit.write_bytes(data)
            self.reseal_entry(root, v.AUDIT)
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("audit_prefix_changed", raised.exception.details["condition"])

    def test_historical_manifest_tamper_rejected(self):
        with self.shadow() as root:
            path = root / v.OLD_MANIFEST
            path.write_bytes(path.read_bytes() + b"\n# changed old manifest\n")
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual(v.OLD_MANIFEST, raised.exception.details["path"])

    def test_missing_manifest_entry_rejected(self):
        with self.shadow() as root:
            path = root / v.MANIFEST
            rows = [row for row in path.read_text().splitlines()
                    if not row.endswith("  " + v.core.ROOT_PART + VICTIM)]
            path.write_text("\n".join(rows) + "\n")
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("manifest_entries_incomplete", raised.exception.details["condition"])

    def test_duplicate_manifest_entry_rejected(self):
        with self.shadow() as root:
            path = root / v.MANIFEST
            rows = path.read_text().splitlines()
            duplicate = next(row for row in rows if row and not row.startswith("#"))
            path.write_text("\n".join(rows + [duplicate]) + "\n")
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("manifest_entry_duplicate", raised.exception.details["condition"])

    def test_unexpected_manifest_path_rejected(self):
        with self.shadow() as root:
            path = root / v.MANIFEST
            path.write_text(path.read_text() + "0" * 64 + "  scavium-netgen/../outside\n")
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("manifest_entry_unexpected", raised.exception.details["condition"])

    def test_symlinked_current_file_rejected(self):
        with self.shadow() as root:
            path = root / VICTIM
            path.unlink()
            path.symlink_to(v.ROOT / VICTIM)
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("symlink_forbidden", raised.exception.details["condition"])

    def test_in_tree_symlink_directory_rejected(self):
        with self.shadow() as root:
            path = root / Path(VICTIM).parent
            moved = path.with_name(path.name + "_moved")
            path.rename(moved)
            path.symlink_to(moved, target_is_directory=True)
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("symlink_forbidden", raised.exception.details["condition"])

    def test_delta_cannot_forge_preimage(self):
        with self.shadow() as root:
            path = root / v.DELTA
            data = json.loads(path.read_text())
            name = "scripts/impl26/verify_impl26_delivery_6564_1.py"
            data["changed"][name]["previous"] = "0" * 64
            path.write_text(json.dumps(data))
            self.reseal_entry(root, v.DELTA)
            with self.assertRaises(v.IntegrityError) as raised:
                v.verify(root)
            self.assertEqual("delta_file_invalid", raised.exception.details["condition"])

    def test_cli_diagnostic_does_not_print_environment_or_raw_exception(self):
        with self.shadow() as root:
            (root / VICTIM).write_bytes(b"changed")
            output = io.StringIO()
            with patch("sys.stdout", output), patch.dict(os.environ, {"TOKEN": "NEVER_PRINT_THIS_SECRET"}):
                code = v.main(["--check-cut-6565", "--repo", str(root)])
            self.assertEqual(1, code)
            result = json.loads(output.getvalue())
            self.assertEqual("FAIL", result["status"])
            self.assertEqual(VICTIM, result["diagnostic"]["path"])
            self.assertNotIn("NEVER_PRINT_THIS_SECRET", output.getvalue())
            self.assertNotIn(str(root), output.getvalue())


if __name__ == "__main__":
    unittest.main()

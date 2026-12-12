"""6568.1 delivery regression: final bytes, immutable history and real EXDEV."""
from contextlib import contextmanager
import errno
import json
import os
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from scripts.impl26 import verify_impl26_delivery_6568_1 as v


class Verify65681(unittest.TestCase):
    @contextmanager
    def shadow(self, directory=None):
        with tempfile.TemporaryDirectory(prefix="scavium-6568.1-fixture-", dir=directory) as tmp:
            root = Path(tmp) / "scavium-netgen"
            root.mkdir()
            for name in sorted(v.all_verification_names(v.ROOT)):
                source, target = v.safe(v.ROOT, name), root / name
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, target)
            yield root

    @staticmethod
    def victim():
        return next(name for name in sorted(v.MODIFIED) if name.endswith("_test.go"))

    @staticmethod
    def reseal_entry(root, name):
        """An attack on the current manifest must not rewrite prior history."""
        path = root / v.MANIFEST
        key = "scavium-netgen/" + name
        digest = v.digest((root / name).read_bytes())
        rows = [digest + "  " + key if row.endswith("  " + key) else row
                for row in path.read_text("utf-8").splitlines()]
        path.write_text("\n".join(rows) + "\n", encoding="utf-8")

    @staticmethod
    def alternative_filesystem():
        device = v.ROOT.stat().st_dev
        return next((p for p in (Path("/dev/shm"), Path("/tmp"), Path("/var/tmp"))
                     if p.is_dir() and os.access(p, os.W_OK | os.X_OK)
                     and p.stat().st_dev != device), None)

    def test_exact_delivery_and_history(self):
        result = v.verify(v.ROOT)
        self.assertEqual("PASS", result["status"])
        self.assertEqual("6568.1", result["cut"])
        self.assertEqual("PASS", result["historical_6568_shadow"])
        self.assertEqual("PASS", result["historical_chain"])
        self.assertFalse(result["hardlinks_used"])

    def test_hardlinks_forbidden_through_whole_verification(self):
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            self.assertEqual("PASS", v.verify(v.ROOT)["status"])
            link.assert_not_called()

    def test_real_cross_filesystem_full_delivery_and_history(self):
        alternate = self.alternative_filesystem()
        if alternate is None:
            self.skipTest("host offers no writable second filesystem")
        copies = []
        original_copy = shutil.copyfile

        def copy(source, target, *args, **kwargs):
            if Path(source).stat().st_dev != Path(target).parent.stat().st_dev:
                copies.append((source, target))
            return original_copy(source, target, *args, **kwargs)

        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            with patch("shutil.copyfile", side_effect=copy):
                with self.shadow(alternate) as root:
                    self.assertNotEqual(root.stat().st_dev, v.ROOT.stat().st_dev)
                    self.assertEqual("PASS", v.verify(root)["status"])
                # Exercise the reverse direction too: source on operator disk,
                # every historical reconstruction on the independent filesystem.
                with tempfile.TemporaryDirectory(prefix="scavium-6568.1-history-", dir=alternate) as tmp:
                    with patch("tempfile.tempdir", tmp):
                        self.assertEqual("PASS", v.verify(v.ROOT)["status"])
            link.assert_not_called()
        self.assertGreater(len(copies), len(v.REQUIRED))

    def test_negative_copy_cannot_modify_operator_source(self):
        name = self.victim()
        original = v.digest((v.ROOT / name).read_bytes())
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            with self.shadow() as root:
                src, dst = (v.ROOT / name).stat(), (root / name).stat()
                self.assertNotEqual((src.st_dev, src.st_ino), (dst.st_dev, dst.st_ino))
                (root / name).write_bytes(b"isolated negative fixture")
                self.assertEqual(original, v.digest((v.ROOT / name).read_bytes()))
            link.assert_not_called()

    def test_changed_source_reports_exact_path_and_hashes(self):
        name = self.victim()
        with self.shadow() as root:
            path = root / name
            old_hash = v.digest(path.read_bytes())
            path.write_bytes(path.read_bytes() + b"\n// changed after seal\n")
            new_hash = v.digest(path.read_bytes())
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual({"condition": "sha256_mismatch", "path": name,
                              "expected_sha256": old_hash,
                              "actual_sha256": new_hash}, error.exception.details)

    def test_archived_preimage_remains_pinned_after_manifest_edit(self):
        name = v.archive_name(self.victim())
        with self.shadow() as root:
            path = root / name
            path.write_bytes(path.read_bytes() + b"\nchanged archive\n")
            self.reseal_entry(root, name)
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("sha256_mismatch", error.exception.details["condition"])
            self.assertEqual(name, error.exception.details["path"])

    def test_audit_prefix_remains_pinned_after_manifest_edit(self):
        with self.shadow() as root:
            path = root / v.AUDIT
            data = bytearray(path.read_bytes())
            data[0] ^= 1
            path.write_bytes(data)
            self.reseal_entry(root, v.AUDIT)
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("audit_history_mutated", error.exception.details["condition"])

    def test_historical_manifest_cannot_change(self):
        with self.shadow() as root:
            path = root / v.OLD_MANIFEST
            path.write_bytes(path.read_bytes() + b"\n# changed history\n")
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual(v.OLD_MANIFEST, error.exception.details["path"])

    def test_manifest_duplicate_rejected(self):
        with self.shadow() as root:
            path = root / v.MANIFEST
            row = next(x for x in path.read_text().splitlines() if x and not x.startswith("#"))
            path.write_text(path.read_text() + row + "\n")
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("manifest_duplicate", error.exception.details["condition"])

    def test_manifest_missing_entry_rejected(self):
        name = self.victim()
        with self.shadow() as root:
            path = root / v.MANIFEST
            rows = [x for x in path.read_text().splitlines()
                    if not x.endswith("  scavium-netgen/" + name)]
            path.write_text("\n".join(rows) + "\n")
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("manifest_incomplete", error.exception.details["condition"])

    def test_manifest_unexpected_path_rejected(self):
        with self.shadow() as root:
            path = root / v.MANIFEST
            path.write_text(path.read_text() + "0" * 64 + "  scavium-netgen/../outside\n")
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("manifest_extra", error.exception.details["condition"])

    def test_symlinked_source_rejected(self):
        name = self.victim()
        with self.shadow() as root:
            path = root / name
            path.unlink()
            path.symlink_to(v.ROOT / name)
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("symlink_forbidden", error.exception.details["condition"])

    def test_runtime_changes_cannot_be_authorized_by_test_cut(self):
        for name, condition in (
                ("cmd/scavium-faucet/internal/store/sqlite/store.go",
                 "production_go_change_forbidden"),
                ("cmd/scavium-faucet/migrations/999_unreviewed.sql",
                 "runtime_schema_or_dependency_change_forbidden"),
                ("go.mod", "runtime_schema_or_dependency_change_forbidden"),
                ("go.sum", "runtime_schema_or_dependency_change_forbidden")):
            with self.subTest(path=name):
                with patch.object(v, "MODIFIED", v.MODIFIED | {name}):
                    with self.assertRaises(v.IntegrityError) as error:
                        v.verify(v.ROOT)
                    self.assertEqual(condition, error.exception.details["condition"])
                    self.assertEqual(name, error.exception.details["path"])

    def test_duplicate_delta_key_rejected_after_manifest_edit(self):
        with self.shadow() as root:
            path = root / v.DELTA
            data = json.loads(path.read_text())
            path.write_text('{"cut":"6568.1",' + json.dumps(data)[1:] + "\n")
            self.reseal_entry(root, v.DELTA)
            with self.assertRaises(v.IntegrityError) as error:
                v.verify(root)
            self.assertEqual("duplicate_json_key", error.exception.details["condition"])


if __name__ == "__main__":
    unittest.main()

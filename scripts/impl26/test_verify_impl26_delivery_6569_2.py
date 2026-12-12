"""6569.2 delivery: exact preimages, immutable history and isolated negatives."""
from contextlib import contextmanager
import errno
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from scripts.impl26 import verify_impl26_delivery_6569_2 as verifier


class Verify65692(unittest.TestCase):
    @contextmanager
    def shadow(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6569.2-integrity-") as temp:
            root = Path(temp) / "scavium-netgen"
            root.mkdir()
            for name in sorted(verifier.all_verification_names(verifier.ROOT)):
                source = verifier.safe(verifier.ROOT, name)
                target = root / name
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(source, target)
            yield root

    @staticmethod
    def victim():
        return "scripts/impl26/test_focused_go_runner_6568_1.py"

    @staticmethod
    def reseal_entry(root, name):
        """Resealing the current manifest must never legitimize changed history."""
        path = root / verifier.MANIFEST
        key = "scavium-netgen/" + name
        sha = verifier.digest((root / name).read_bytes())
        rows = [sha + "  " + key if row.endswith("  " + key) else row
                for row in path.read_text("utf-8").splitlines()]
        path.write_text("\n".join(rows) + "\n", encoding="utf-8")

    def test_exact_delivery_history_and_independent_copy_without_hardlinks(self):
        name = self.victim()
        source = verifier.ROOT / name
        source_hash = verifier.digest(source.read_bytes())
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            with self.shadow() as root:
                original_stat, copy_stat = source.stat(), (root / name).stat()
                self.assertNotEqual((original_stat.st_dev, original_stat.st_ino),
                                    (copy_stat.st_dev, copy_stat.st_ino))
                result = verifier.verify(root)
                self.assertEqual("PASS", result["status"])
                self.assertEqual("6569.2", result["cut"])
                self.assertEqual(14, result["verified_files"])
                self.assertEqual("PASS", result["historical_6569_1_shadow"])
                self.assertEqual("PASS", result["historical_chain"])
                self.assertEqual("UNCHANGED", result["focused_selection_6569_1"])
                self.assertFalse(result["hardlinks_used"])
                (root / name).write_bytes(b"isolated mutation")
                self.assertEqual(source_hash, verifier.digest(source.read_bytes()))
            link.assert_not_called()

    def test_current_source_tamper_reports_path_and_hashes(self):
        name = self.victim()
        with self.shadow() as root:
            path = root / name
            old_hash = verifier.digest(path.read_bytes())
            path.write_bytes(path.read_bytes() + b"\n# changed after seal\n")
            changed_hash = verifier.digest(path.read_bytes())
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual({"condition": "sha256_mismatch", "path": name,
                              "expected_sha256": old_hash,
                              "actual_sha256": changed_hash}, error.exception.details)

    def test_archived_preimage_remains_pinned_after_reseal(self):
        name = verifier.archive_name(self.victim())
        with self.shadow() as root:
            path = root / name
            path.write_bytes(path.read_bytes() + b"\nchanged preimage\n")
            self.reseal_entry(root, name)
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("sha256_mismatch", error.exception.details["condition"])
            self.assertEqual(name, error.exception.details["path"])
            self.assertEqual(verifier.EXPECTED_ORIGINAL_SHA[self.victim()],
                             error.exception.details["expected_sha256"])

    def test_audit_prefix_remains_pinned_after_reseal(self):
        with self.shadow() as root:
            path = root / verifier.AUDIT
            data = bytearray(path.read_bytes())
            data[0] ^= 1
            path.write_bytes(data)
            self.reseal_entry(root, verifier.AUDIT)
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("audit_history_mutated", error.exception.details["condition"])

    def test_manifest_duplicate_missing_and_extra_rows_rejected(self):
        variants = ("manifest_duplicate", "manifest_incomplete", "manifest_extra")
        for condition in variants:
            with self.subTest(condition=condition), self.shadow() as root:
                path = root / verifier.MANIFEST
                rows = path.read_text("utf-8").splitlines()
                selected = next(row for row in rows if row and not row.startswith("#"))
                if condition == "manifest_duplicate":
                    rows.append(selected)
                elif condition == "manifest_incomplete":
                    rows.remove(selected)
                else:
                    rows.append("0" * 64 + "  scavium-netgen/../outside")
                path.write_text("\n".join(rows) + "\n", encoding="utf-8")
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])

    def test_previous_manifest_and_selection_cannot_change(self):
        for name in (verifier.OLD_MANIFEST, verifier.SELECTION):
            with self.subTest(path=name), self.shadow() as root:
                path = root / name
                path.write_bytes(path.read_bytes() + b"\n")
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual("sha256_mismatch", error.exception.details["condition"])
                self.assertEqual(name, error.exception.details["path"])

    def test_delta_duplicate_and_wrong_base_rejected_after_reseal(self):
        for condition in ("duplicate_json_key", "delta_history_invalid"):
            with self.subTest(condition=condition), self.shadow() as root:
                path = root / verifier.DELTA
                data = json.loads(path.read_text("utf-8"))
                if condition == "duplicate_json_key":
                    text = '{"cut":"6569.2",' + json.dumps(data)[1:]
                else:
                    data["base"] = "6569"
                    text = json.dumps(data)
                path.write_text(text + "\n", encoding="utf-8")
                self.reseal_entry(root, verifier.DELTA)
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])

    def test_symlinked_source_rejected(self):
        name = self.victim()
        with self.shadow() as root:
            path = root / name
            path.unlink()
            path.symlink_to(verifier.ROOT / name)
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("symlink_forbidden", error.exception.details["condition"])
            self.assertEqual(name, error.exception.details["path"])

    def test_runtime_migrations_and_dependencies_cannot_enter_payload(self):
        for name in ("cmd/scavium-faucet/internal/store/sqlite/store.go",
                     "cmd/scavium-faucet/migrations/999_unreviewed.sql",
                     "go.mod", "go.sum"):
            for collection in ("MODIFIED", "NEW_FILES"):
                with self.subTest(path=name, collection=collection):
                    with patch.object(verifier, collection,
                                      getattr(verifier, collection) | {name}):
                        with self.assertRaises(verifier.IntegrityError) as error:
                            verifier.verify(verifier.ROOT)
                        self.assertEqual("runtime_schema_or_dependency_change_forbidden",
                                         error.exception.details["condition"])
                        self.assertEqual(name, error.exception.details["path"])


if __name__ == "__main__":
    unittest.main()

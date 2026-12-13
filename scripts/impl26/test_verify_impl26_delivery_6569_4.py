"""6569.4 sealed delivery: full history, diagnostic negatives and actual EXDEV."""
from contextlib import contextmanager
import errno
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from scripts.impl26 import verify_impl26_delivery_6569_4 as verifier


class Verify65694(unittest.TestCase):
    @contextmanager
    def shadow(self, parent=None):
        with tempfile.TemporaryDirectory(prefix="scavium-6569.4-integrity-", dir=parent) as temp:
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
        return "cmd/scavium-faucet/internal/admin/admin.go"

    @staticmethod
    def reseal_entry(root, name):
        """Current resealing must not legitimize changed historical evidence."""
        path = root / verifier.MANIFEST
        key = "scavium-netgen/" + name
        sha = verifier.digest((root / name).read_bytes())
        rows = [sha + "  " + key if row.endswith("  " + key) else row
                for row in path.read_text("utf-8").splitlines()]
        path.write_text("\n".join(rows) + "\n", encoding="utf-8")

    def test_exact_delivery_replays_complete_history(self):
        with self.shadow() as root:
            with patch.object(verifier.previous, "verify", wraps=verifier.previous.verify) as replay:
                result = verifier.verify(root)
            replay.assert_called_once()
            self.assertNotIn("with_shadow", replay.call_args.kwargs)
            self.assertEqual("PASS", result["status"])
            self.assertEqual("6569.4", result["cut"])
            self.assertEqual(len(verifier.REQUIRED), result["verified_files"])
            self.assertEqual("PASS", result["historical_6569_3_shadow"])
            self.assertEqual("PASS", result["historical_chain"])
            self.assertFalse(result["hardlinks_used"])

    def test_current_source_tamper_reports_path_and_hashes(self):
        name = self.victim()
        with self.shadow() as root:
            path = root / name
            old_hash = verifier.digest(path.read_bytes())
            path.write_bytes(path.read_bytes() + b"\n// changed after seal\n")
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
            self.assertEqual(verifier.AUDIT, error.exception.details["path"])

    def test_audit_append_cannot_be_removed_after_reseal(self):
        with self.shadow() as root:
            path = root / verifier.AUDIT
            path.write_bytes(path.read_bytes()[:verifier.OLD_AUDIT_BYTES])
            self.reseal_entry(root, verifier.AUDIT)
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("audit_append_missing", error.exception.details["condition"])

    def test_previous_manifest_cannot_change(self):
        with self.shadow() as root:
            path = root / verifier.OLD_MANIFEST
            path.write_bytes(path.read_bytes() + b"\n")
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("sha256_mismatch", error.exception.details["condition"])
            self.assertEqual(verifier.OLD_MANIFEST, error.exception.details["path"])
            self.assertEqual(verifier.OLD_MANIFEST_SHA,
                             error.exception.details["expected_sha256"])

    def test_manifest_duplicate_missing_extra_and_malformed_rows_rejected(self):
        for condition in ("manifest_duplicate", "manifest_incomplete", "manifest_extra", "manifest_invalid"):
            with self.subTest(condition=condition), self.shadow() as root:
                path = root / verifier.MANIFEST
                rows = path.read_text("utf-8").splitlines()
                selected = next(row for row in rows if row and not row.startswith("#"))
                if condition == "manifest_duplicate":
                    rows.append(selected)
                elif condition == "manifest_incomplete":
                    rows.remove(selected)
                elif condition == "manifest_extra":
                    rows.append("0" * 64 + "  scavium-netgen/unreviewed.txt")
                else:
                    rows.append("not-a-sha256  scavium-netgen/unreviewed.txt")
                path.write_text("\n".join(rows) + "\n", encoding="utf-8")
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])

    def test_manifest_unsafe_relative_paths_rejected(self):
        for name in ("../outside", "/absolute", "cmd//double", "cmd/./dot"):
            with self.subTest(path=name), self.shadow() as root:
                path = root / verifier.MANIFEST
                path.write_text(path.read_text("utf-8") + "0" * 64 +
                                "  scavium-netgen/" + name + "\n", encoding="utf-8")
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual("invalid_relative_path", error.exception.details["condition"])

    def test_delta_invalid_json_duplicate_and_wrong_base_rejected_after_reseal(self):
        for condition in ("delta_json_invalid", "duplicate_json_key", "delta_history_invalid"):
            with self.subTest(condition=condition), self.shadow() as root:
                path = root / verifier.DELTA
                data = json.loads(path.read_text("utf-8"))
                if condition == "delta_json_invalid":
                    content = "{invalid-json"
                elif condition == "duplicate_json_key":
                    content = '{"cut":"6569.4",' + json.dumps(data)[1:]
                else:
                    data["base"] = "6569.2"
                    content = json.dumps(data)
                path.write_text(content + "\n", encoding="utf-8")
                self.reseal_entry(root, verifier.DELTA)
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])

    def test_delta_wrong_inventory_and_changed_hash_rejected_after_reseal(self):
        for condition in ("delta_fields_invalid", "delta_files_invalid", "delta_changed_invalid"):
            with self.subTest(condition=condition), self.shadow() as root:
                path = root / verifier.DELTA
                data = json.loads(path.read_text("utf-8"))
                if condition == "delta_fields_invalid":
                    data["unexpected"] = True
                elif condition == "delta_files_invalid":
                    data["new_files"].append(data["new_files"][0])
                else:
                    data["changed"][self.victim()]["current"] = "0" * 64
                path.write_text(json.dumps(data) + "\n", encoding="utf-8")
                self.reseal_entry(root, verifier.DELTA)
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])

    def test_unchanged_source_cannot_be_declared_modified(self):
        name = self.victim()
        with self.shadow() as root:
            shutil.copyfile(root / verifier.archive_name(name), root / name)
            self.reseal_entry(root, name)
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("changed_file_unchanged", error.exception.details["condition"])
            self.assertEqual(name, error.exception.details["path"])

    def test_symlinked_source_and_parent_rejected(self):
        name = self.victim()
        for symlink_parent in (False, True):
            with self.subTest(parent=symlink_parent), self.shadow() as root:
                path = root / name
                if symlink_parent:
                    folder = path.parent
                    shutil.rmtree(folder)
                    folder.symlink_to((verifier.ROOT / name).parent, target_is_directory=True)
                else:
                    path.unlink()
                    path.symlink_to(verifier.ROOT / name)
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual("symlink_forbidden", error.exception.details["condition"])

    def test_entire_verification_copies_without_hardlinks(self):
        name = self.victim()
        source = verifier.ROOT / name
        original_hash = verifier.digest(source.read_bytes())
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            with self.shadow() as root:
                source_stat, copy_stat = source.stat(), (root / name).stat()
                self.assertNotEqual((source_stat.st_dev, source_stat.st_ino),
                                    (copy_stat.st_dev, copy_stat.st_ino))
                self.assertEqual("PASS", verifier.verify(root)["status"])
                (root / name).write_bytes(b"isolated mutation")
                self.assertEqual(original_hash, verifier.digest(source.read_bytes()))
            link.assert_not_called()

    def test_real_cross_filesystem_complete_verification_if_available(self):
        foreign = Path("/dev/shm")
        if not foreign.is_dir() or foreign.stat().st_dev == verifier.ROOT.stat().st_dev:
            self.skipTest("no independent filesystem mounted")
        required_bytes = sum(verifier.safe(verifier.ROOT, name).stat().st_size
                             for name in verifier.all_verification_names(verifier.ROOT))
        if shutil.disk_usage(foreign).free < required_bytes + 8 * 1024 * 1024:
            self.skipTest("independent filesystem has insufficient free space")
        # Full verify is intentional: checking only the copied manifest or audit
        # would not exercise the historical chain on the different filesystem.
        with self.shadow(parent=foreign) as root:
            self.assertNotEqual(verifier.ROOT.stat().st_dev, root.stat().st_dev)
            result = verifier.verify(root)
            self.assertEqual("PASS", result["status"])
            self.assertEqual("PASS", result["historical_chain"])

    def test_missing_historical_replay_is_never_reported_as_pass(self):
        with patch.object(verifier.previous, "verify", return_value={
            "status": "PASS", "historical_6569_2_shadow": "SKIPPED", "historical_chain": "PASS",
        }) as replay:
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(verifier.ROOT)
            self.assertEqual("historical_6569_3_replay_failed", error.exception.details["condition"])
            replay.assert_called_once()


if __name__ == "__main__":
    unittest.main()

"""6569.5: exact cleanup inventory, pinned predecessor and independent replay."""

from contextlib import contextmanager
import errno
import json
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest.mock import patch

from scripts.impl26 import focused_go_runner_6569_5 as runner
from scripts.impl26 import verify_impl26_delivery_6569_5 as verifier


class Verify65695(unittest.TestCase):
    @contextmanager
    def shadow(self, parent=None):
        with tempfile.TemporaryDirectory(prefix="scavium-6569.5-integrity-", dir=parent) as temp:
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
        return sorted(verifier.MODIFIED)[0]

    @staticmethod
    def reseal_entry(root, name):
        # Resealing current bytes must never authorize edits to the pinned past.
        path = root / verifier.MANIFEST
        key = "scavium-netgen/" + name
        sha = verifier.digest((root / name).read_bytes())
        rows = [sha + "  " + key if row.endswith("  " + key) else row
                for row in path.read_text("utf-8").splitlines()]
        path.write_text("\n".join(rows) + "\n", encoding="utf-8")

    def test_complete_replay_uses_independent_copies_without_hardlinks(self):
        name = self.victim()
        source = verifier.ROOT / name
        source_sha = verifier.digest(source.read_bytes())
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")) as link:
            with self.shadow() as root:
                self.assertNotEqual((source.stat().st_dev, source.stat().st_ino),
                                    ((root / name).stat().st_dev, (root / name).stat().st_ino))
                with patch.object(verifier.previous, "verify", wraps=verifier.previous.verify) as replay:
                    result = verifier.verify(root)
                replay.assert_called_once()
                self.assertFalse(replay.call_args.kwargs)
                self.assertEqual("PASS", result["status"])
                self.assertEqual("PASS", result["historical_6569_4_shadow"])
                self.assertEqual("PASS", result["historical_chain"])
                self.assertEqual(len(verifier.REQUIRED), result["verified_files"])
                self.assertEqual("600s", result["operator_go_timeout_default"])
                self.assertFalse(result["hardlinks_used"])
                (root / name).write_bytes(b"isolated fixture mutation")
                self.assertEqual(source_sha, verifier.digest(source.read_bytes()))
            link.assert_not_called()

    def test_current_and_pinned_history_tampering_is_rejected(self):
        cases = (
            ("current", "sha256_mismatch"),
            ("preimage_resealed", "sha256_mismatch"),
            ("previous_manifest", "sha256_mismatch"),
            ("audit_prefix_resealed", "audit_history_mutated"),
            ("audit_append_removed", "audit_append_missing"),
        )
        for case, condition in cases:
            with self.subTest(case=case), self.shadow() as root:
                name = self.victim()
                if case == "preimage_resealed":
                    name = verifier.archive_name(name)
                elif case == "previous_manifest":
                    name = verifier.OLD_MANIFEST
                elif case.startswith("audit_"):
                    name = verifier.AUDIT
                path = root / name
                data = path.read_bytes()
                if case == "audit_prefix_resealed":
                    data = bytes([data[0] ^ 1]) + data[1:]
                elif case == "audit_append_removed":
                    data = data[:verifier.OLD_AUDIT_BYTES]
                else:
                    data += b"\nmutation\n"
                path.write_bytes(data)
                if case in ("preimage_resealed", "audit_prefix_resealed", "audit_append_removed"):
                    self.reseal_entry(root, name)
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])
                self.assertEqual(name, error.exception.details["path"])
                if case == "current":
                    self.assertIn("expected_sha256", error.exception.details)
                    self.assertEqual(verifier.digest(data), error.exception.details["actual_sha256"])

    def test_manifest_and_delta_cannot_expand_or_omit_the_reviewed_inventory(self):
        cases = (
            "manifest_duplicate", "manifest_incomplete", "manifest_extra",
            "delta_history_invalid", "delta_files_invalid", "delta_changed_invalid",
        )
        for condition in cases:
            with self.subTest(condition=condition), self.shadow() as root:
                if condition.startswith("manifest_"):
                    path = root / verifier.MANIFEST
                    rows = path.read_text("utf-8").splitlines()
                    selected = next(row for row in rows if row and not row.startswith("#"))
                    if condition == "manifest_duplicate":
                        rows.append(selected)
                    elif condition == "manifest_incomplete":
                        rows.remove(selected)
                    else:
                        rows.append("0" * 64 + "  scavium-netgen/unreviewed.txt")
                    path.write_text("\n".join(rows) + "\n", encoding="utf-8")
                else:
                    path = root / verifier.DELTA
                    data = json.loads(path.read_text("utf-8"))
                    if condition == "delta_history_invalid":
                        data["base"] = "6569.3"
                    elif condition == "delta_files_invalid":
                        data["new_files"].append("unreviewed.txt")
                    else:
                        data["changed"][self.victim()]["previous"] = "0" * 64
                    path.write_text(json.dumps(data) + "\n", encoding="utf-8")
                    self.reseal_entry(root, verifier.DELTA)
                with self.assertRaises(verifier.IntegrityError) as error:
                    verifier.verify(root)
                self.assertEqual(condition, error.exception.details["condition"])

    def test_paths_and_symlinks_fail_closed(self):
        for name in ("../outside", "/absolute", "cmd//double", "cmd/./dot"):
            with self.subTest(path=name), self.assertRaises(verifier.IntegrityError) as error:
                verifier.relative_name(name)
            self.assertEqual("invalid_relative_path", error.exception.details["condition"])
        with self.shadow() as root:
            name = self.victim()
            path = root / name
            path.unlink()
            path.symlink_to(verifier.ROOT / name)
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(root)
            self.assertEqual("symlink_forbidden", error.exception.details["condition"])

    def test_predecessor_cannot_report_success_without_complete_replay(self):
        with patch.object(verifier.previous, "verify", return_value={
            "status": "PASS", "historical_6569_3_shadow": "SKIPPED", "historical_chain": "PASS",
        }) as replay:
            with self.assertRaises(verifier.IntegrityError) as error:
                verifier.verify(verifier.ROOT)
            self.assertEqual("historical_6569_4_replay_failed", error.exception.details["condition"])
            replay.assert_called_once()

    def test_real_cross_filesystem_complete_replay_if_available(self):
        foreign = Path("/dev/shm")
        if not foreign.is_dir() or foreign.stat().st_dev == verifier.ROOT.stat().st_dev:
            self.skipTest("no independent filesystem mounted")
        required_bytes = sum(verifier.safe(verifier.ROOT, name).stat().st_size
                             for name in verifier.all_verification_names(verifier.ROOT))
        if shutil.disk_usage(foreign).free < required_bytes + 8 * 1024 * 1024:
            self.skipTest("independent filesystem has insufficient free space")
        with self.shadow(parent=foreign) as root:
            self.assertNotEqual(verifier.ROOT.stat().st_dev, root.stat().st_dev)
            result = verifier.verify(root)
            self.assertEqual("PASS", result["status"])
            self.assertEqual("PASS", result["historical_chain"])

    def test_focal_inventory_pin_rejects_dropped_and_replaced_test_names(self):
        expected = runner.selection()
        self.assertEqual(sum(runner.COUNTS.values()), sum(len(group["expected"]) for group in expected))
        for change in ("drop", "replace"):
            with self.subTest(change=change), tempfile.TemporaryDirectory() as temp:
                data = json.loads(runner.SELECTION.read_text("utf-8"))
                names = data["packages"][0]["expected"]
                if change == "drop":
                    names.pop()
                else:
                    names[0] = "TestUnreviewedReplacement65695"
                path = Path(temp) / "selection.json"
                path.write_text(json.dumps(data), encoding="utf-8")
                with self.assertRaises(runner.engine.FocalError):
                    runner.selection(path)


if __name__ == "__main__":
    unittest.main()

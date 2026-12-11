"""Focused delivery QA 6566: immutable bytes, history, tamper, no hardlink."""
import os
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import verify_impl26_delivery_6566 as v


class Verify6566(unittest.TestCase):
    def test_exact_delivery(self):
        result = v.verify(v.ROOT)
        self.assertEqual(result["status"], "PASS")
        self.assertFalse(result["hardlinks_used"])
        self.assertEqual(result["historical_6565_shadow"], "PASS")

    def shadow(self):
        temp = tempfile.TemporaryDirectory(prefix="scavium-6566-negative-")
        self.addCleanup(temp.cleanup)
        root = Path(temp.name) / "scavium-netgen"
        root.mkdir()
        names = v.historical_names(v.ROOT) | v.REQUIRED | {v.MANIFEST}
        for name in sorted(names):
            src, dest = v.safe(v.ROOT, name), root / name
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(src, dest)
        return root

    def test_hash_tampering_fails(self):
        root = self.shadow()
        victim = root / "cmd/scavium-faucet/internal/funding/reconciliation_iter6566.go"
        victim.write_bytes(victim.read_bytes() + b"\n// tamper\n")
        with self.assertRaises(v.IntegrityError) as e:
            v.verify(root)
        self.assertEqual(e.exception.details["condition"], "sha256_mismatch")

    def test_history_archive_tampering_fails(self):
        root = self.shadow()
        victim = root / v.archive_name("cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go")
        victim.write_bytes(victim.read_bytes() + b"changed")
        with self.assertRaises(v.IntegrityError):
            v.verify(root)

    def test_hardlinks_forbidden(self):
        with mock.patch("os.link", side_effect=AssertionError("hardlinks forbidden")):
            self.assertEqual(v.verify(v.ROOT)["status"], "PASS")

    def test_manifest_duplicate_rejected(self):
        root = self.shadow()
        manifest = root / v.MANIFEST
        row = next(x for x in manifest.read_text().splitlines() if x and not x.startswith("#"))
        manifest.write_text(manifest.read_text() + row + "\n")
        with self.assertRaises(v.IntegrityError) as e:
            v.verify(root)
        self.assertEqual(e.exception.details["condition"], "manifest_duplicate")

    def test_cross_device_copy_if_available(self):
        # Independent real copy over EXDEV, not link or rename. Skip only if
        # the sandbox supplies no second writable filesystem.
        target_dir = Path("/dev/shm")
        if not target_dir.is_dir() or target_dir.stat().st_dev == v.ROOT.stat().st_dev:
            self.skipTest("no independent writable filesystem")
        with tempfile.TemporaryDirectory(dir=target_dir) as temp:
            src = v.safe(v.ROOT, v.MANIFEST)
            dst = Path(temp) / "cross-device-manifest.txt"
            shutil.copyfile(src, dst)
            self.assertNotEqual(src.stat().st_dev, dst.stat().st_dev)
            self.assertEqual(src.read_bytes(), dst.read_bytes())
            self.assertNotEqual(src.stat().st_ino, dst.stat().st_ino)


if __name__ == "__main__":
    unittest.main()

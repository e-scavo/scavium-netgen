#!/usr/bin/env python3
"""Impl26 6564.1: strict timeout-only repair and historical SHA tests."""
import errno
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch
from scripts.impl26 import verify_impl26_delivery_6564_1 as v
from scripts.impl26 import verify_impl26_delivery_6564 as historical
from scripts.impl26 import verify_impl26_delivery_6562 as core

class Verify65641(unittest.TestCase):
    def test_exact_delivery(self):
        result = v.verify(v.ROOT)
        self.assertEqual("PASS", result["status"])
        self.assertEqual(3, result["timeout_changes_reconciled"])

    def test_historical_cli_delegates_without_disabling_sha(self):
        self.assertEqual("PASS", historical.verify(historical.ROOT)["status"])

    def test_hardlinks_forbidden(self):
        with patch("os.link", side_effect=OSError(errno.EXDEV, "cross-device")):
            self.assertEqual("PASS", v.verify(v.ROOT)["status"])

    def test_cross_device_if_available(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6564-1-exdev-") as tmp:
            if Path(tmp).stat().st_dev != v.ROOT.stat().st_dev:
                self.assertEqual("PASS", v.verify(v.ROOT)["status"])
            else:
                self.skipTest("one physical filesystem available")

    def test_tamper_rejected(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6564-1-tamper-") as tmp:
            shadow = Path(tmp) / "scavium-netgen"
            shadow.mkdir()
            core.copy_tree(v.ROOT, shadow,
                           set(v.REQUIRED) | {v.MANIFEST, v.OLD_MANIFEST})
            victim = shadow / v.RUNNER
            victim.write_bytes(victim.read_bytes().replace(b"180s", b"181s", 1))
            with self.assertRaises(core.IntegrityError):
                v.verify(shadow)

    def test_original_and_adjusted_runner_exact(self):
        previous = (v.ROOT / v.archive(v.RUNNER)).read_bytes()
        current = (v.ROOT / v.RUNNER).read_bytes()
        self.assertEqual(3, previous.count(b"-timeout=120s"))
        self.assertEqual(previous.replace(b"-timeout=120s", b"-timeout=180s"),
                         current)

    def test_runtime_override_validates_without_editing_runner(self):
        runner = v.ROOT / "scripts/check-impl26-functional-6564-1.sh"
        before = core.sha_file(runner)
        cmd = subprocess.run(["bash", "-n", str(runner)], capture_output=True,
                             text=True)
        self.assertEqual(0, cmd.returncode, cmd.stderr)
        self.assertIn(b'GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"',
                      runner.read_bytes())
        self.assertEqual(before, core.sha_file(runner))

if __name__ == "__main__":
    unittest.main()

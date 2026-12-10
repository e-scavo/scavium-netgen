#!/usr/bin/env python3
"""Impl26 cut 6564 static integrity negative tests."""
import errno
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
from unittest.mock import patch
from scripts.impl26 import verify_impl26_delivery_6564 as v
from scripts.impl26 import verify_impl26_delivery_6562 as core

class Verify6564(unittest.TestCase):
    def test_exact_delivery(self):
        self.assertEqual("PASS",v.verify(v.ROOT)["status"])

    def test_sealed_go_formatted(self):
        gofiles=[str(v.ROOT/n) for n in v.NEW_GO]
        out=subprocess.run(["gofmt","-l",*gofiles],capture_output=True,text=True,check=True)
        self.assertEqual("",out.stdout.strip(), "gofmt after manifest would invalidate SHA256")

    def test_hardlinks_forbidden(self):
        def fail(*args,**kwargs): raise OSError(errno.EXDEV,"hardlinks forbidden")
        with patch("os.link",side_effect=fail):
            self.assertEqual("PASS",v.verify(v.ROOT)["status"])

    def test_actual_cross_device_if_available(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6564-exdev-test-") as temp:
            if Path(temp).stat().st_dev != v.ROOT.stat().st_dev:
                self.assertEqual("PASS",v.verify(v.ROOT)["status"])
            else:
                self.skipTest("host has same filesystem for temp and repo")

    def test_tamper_rejected(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6564-tamper-") as temp:
            shadow=Path(temp)/"scavium-netgen"
            shadow.mkdir()
            # Strict manifest rejects altered bytes before historical replay.
            names=set(v.REQUIRED)|{v.MANIFEST}
            core.copy_tree(v.ROOT,shadow,names)
            path=shadow/"cmd/scavium-faucet/internal/httpapi/campaign_compatibility_iter6564.go"
            path.write_bytes(path.read_bytes()+b"\n// malicious change\n")
            with self.assertRaises(core.IntegrityError):
                v.verify(shadow)

    def test_archived_sources_immutable(self):
        for name in v.MODIFIED:
            self.assertEqual(v.EXPECTED_ORIGINAL_SHA[name],
                             core.sha_file(v.safe(v.ROOT,v.archive_name(name))))

if __name__=="__main__":
    unittest.main()

"""Negative fixtures for signed campaign funding cut 6562. No live effects."""
import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import verify_impl26_delivery_6562 as v

class Verify6562(unittest.TestCase):
    def shadow(self, tmp):
        root = Path(tmp) / 'scavium-netgen'
        root.mkdir()
        names = v.historical_filenames(v.ROOT) | v.REQUIRED | {v.MANIFEST}
        # Legacy negatives run against the exact original 6562 bytes. The
        # live root carries approved 6562.1 import regrouping, so restore
        # archived preimages and the immutable audit prefix on a byte copy.
        from scripts.impl26 import verify_impl26_delivery_6562_1 as repair
        v.copy_tree(v.ROOT, root, names, repair.overrides(), repair.ORIGINAL_AUDIT_BYTES)
        return root

    def test_exact_delivery_accepted(self):
        self.assertEqual('PASS', v.verify(v.ROOT)['status'])

    def test_current_production_source_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go'
            target.write_bytes(target.read_bytes() + b'\n// unauthorized edit\n')
            with self.assertRaises(v.IntegrityError):
                v.verify(repo)

    def test_historical_source_archive_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / 'docs/scavium-faucet/historical-cuts/6562/cmd/scavium-faucet/internal/httpapi/handler.go.original.txt'
            target.write_bytes(target.read_bytes() + b'\n')
            with self.assertRaises(v.IntegrityError):
                v.verify(repo)

    def test_original_audit_prefix_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / v.AUDIT
            raw = bytearray(target.read_bytes())
            raw[4] ^= 0x01
            target.write_bytes(raw)
            with self.assertRaises(v.IntegrityError):
                v.verify(repo)

    def test_manifest_missing_entry_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / v.MANIFEST
            target.write_text('\n'.join(target.read_text().splitlines()[:-1]) + '\n')
            with self.assertRaises(v.IntegrityError):
                v.verify(repo)

    def test_cross_device_hardlinks_forbidden(self):
        with mock.patch.object(os, 'link', side_effect=OSError(18, 'cross device')):
            self.assertEqual('PASS', v.verify(v.ROOT)['status'])

if __name__ == '__main__':
    unittest.main()

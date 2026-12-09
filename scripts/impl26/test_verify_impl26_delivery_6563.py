"""Impl26 6563 positive, tamper negatives and forced EXDEV on historical QA."""

import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import verify_impl26_delivery_6563 as current
from scripts.impl26 import verify_impl26_delivery_6562_1 as previous
from scripts.impl26 import verify_impl26_delivery_6562 as core


class Verify6563(unittest.TestCase):
    def shadow(self, tmp):
        repo = Path(tmp) / 'scavium-netgen'
        repo.mkdir()
        names = (core.historical_filenames(current.ROOT) | core.REQUIRED | previous.REQUIRED |
                 current.REQUIRED | {core.MANIFEST, previous.MANIFEST, current.MANIFEST})
        # On an updated 6563.1 tree, this fixture must reconstruct the
        # ORIGINAL 6563 bytes for the import-regrouped Go test; otherwise the
        # intentionally old 6563 manifest rejects its own historical shadow.
        original_manifest = current.ROOT / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563_1.txt'
        historical_replaced = (
            'cmd/scavium-faucet/internal/httpapi/campaign_funding_diagnostic_iter6563_test.go',
            'scripts/impl26/verify_impl26_delivery_6563.py',
            'scripts/impl26/test_verify_impl26_delivery_6563.py',
        )
        overrides = ({name: 'docs/scavium-faucet/historical-cuts/6563-1/' +
                             name + '.original.txt' for name in historical_replaced}
                     if original_manifest.is_file() else {})
        core.copy_tree(current.ROOT, repo, names, overrides,
                       2763470 if original_manifest.is_file() else None)
        return repo

    def test_exact_delivery_accepted(self):
        self.assertEqual('PASS', current.verify(current.ROOT)['status'])
        self.assertEqual('PASS', previous.verify(current.ROOT)['status'])

    def test_archive_sha256_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / current.archive_name('cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go')
            path.write_bytes(path.read_bytes() + b'\n// unauthorized\n')
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_current_source_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go'
            path.write_bytes(path.read_bytes() + b'\n// unauthorized\n')
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_negative_test_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / 'cmd/scavium-faucet/internal/httpapi/campaign_funding_owner_isolation_iter6563_test.go'
            path.write_bytes(path.read_bytes() + b'\n// unauthorized\n')
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_historical_manifest_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / current.PRIOR_MANIFEST
            path.write_bytes(path.read_bytes() + b'\n# unauthorized\n')
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_historical_audit_prefix_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / current.AUDIT
            blob = bytearray(path.read_bytes())
            blob[3] ^= 1
            path.write_bytes(blob)
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_current_audit_suffix_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / current.AUDIT
            path.write_bytes(path.read_bytes() + b'\nunauthorized\n')
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_missing_manifest_entry_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            path = repo / current.MANIFEST
            path.write_text('\n'.join(path.read_text().splitlines()[:-1]) + '\n')
            with self.assertRaises(core.IntegrityError):
                current.verify(repo)

    def test_hardlink_forbidden_entire_verification(self):
        with mock.patch.object(os, 'link', side_effect=OSError(18, 'cross device')):
            self.assertEqual('PASS', current.verify(current.ROOT)['status'])
            self.assertEqual('PASS', previous.verify(current.ROOT)['status'])

    def test_actual_cross_filesystem_if_available(self):
        p = Path('/dev/shm')
        if not p.is_dir() or os.stat(p).st_dev == os.stat(current.ROOT).st_dev:
            self.skipTest('No distinct /dev/shm filesystem available')
        with tempfile.TemporaryDirectory(dir=p, prefix='scavium-6563-') as d:
            repo = self.shadow(d)
            self.assertEqual('PASS', current.verify(repo)['status'])


if __name__ == '__main__':
    unittest.main()

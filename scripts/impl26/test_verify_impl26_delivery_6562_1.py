"""6562.1: strictly sealed Go import regrouping, legacy chain and EXDEV."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import verify_impl26_delivery_6562 as prior
from scripts.impl26 import verify_impl26_delivery_6562_1 as repair


class Verify65621(unittest.TestCase):
    def shadow(self, tmp):
        root = Path(tmp) / 'scavium-netgen'
        root.mkdir()
        names = (prior.historical_filenames(repair.ROOT) | prior.REQUIRED |
                 repair.REQUIRED | {prior.MANIFEST, repair.MANIFEST})
        overrides = {}
        audit_prefix = None
        if (repair.ROOT / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563.txt').is_file():
            from scripts.impl26 import verify_impl26_delivery_6563 as next_cut
            overrides = next_cut.overrides()
            audit_prefix = next_cut.PRIOR_AUDIT_SIZE
        prior.copy_tree(repair.ROOT, root, names, overrides, audit_prefix)
        return root

    def test_exact_delivery_accepted(self):
        self.assertEqual('PASS', repair.verify(repair.ROOT)['status'])
        self.assertEqual('PASS', prior.verify(repair.ROOT)['status'])

    def test_six_import_only_changes(self):
        for name in sorted(repair.RECONCILED):
            original = (repair.ROOT / repair.archive_name(name)).read_bytes()
            current_path = repair.ROOT / name
            if (repair.ROOT / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563.txt').is_file():
                from scripts.impl26 import verify_impl26_delivery_6563 as next_cut
                if name in next_cut.REPLACED:
                    current_path = repair.ROOT / next_cut.archive_name(name)
            current = current_path.read_bytes()
            self.assertTrue(repair.verify_imports_only(original, current), name)
            self.assertNotEqual(original, current)

    def test_current_source_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go'
            target.write_bytes(target.read_bytes() + b'\n// unauthorized edit\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_other_current_source_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / 'cmd/scavium-faucet/internal/chain/watcher.go'
            target.write_bytes(target.read_bytes() + b'\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_original_go_archive_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / repair.archive_name(next(iter(sorted(repair.RECONCILED))))
            target.write_bytes(target.read_bytes() + b'\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_original_verifier_archive_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / repair.archive_name('scripts/impl26/verify_impl26_delivery_6562.py')
            target.write_bytes(target.read_bytes() + b'\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_old_manifest_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / prior.MANIFEST
            target.write_bytes(target.read_bytes() + b'\n# unauthorized\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_new_manifest_missing_entry_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / repair.MANIFEST
            target.write_text('\n'.join(target.read_text().splitlines()[:-1]) + '\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_audit_prefix_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / repair.AUDIT
            data = bytearray(target.read_bytes())
            data[7] ^= 1
            target.write_bytes(data)
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_audit_suffix_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            repo = self.shadow(d)
            target = repo / repair.AUDIT
            target.write_bytes(target.read_bytes() + b'\nunauthorized\n')
            with self.assertRaises(prior.IntegrityError):
                repair.verify(repo)

    def test_reconciled_only_import_semantics_fails_for_added_code(self):
        name = next(iter(sorted(repair.RECONCILED)))
        old = (repair.ROOT / repair.archive_name(name)).read_bytes()
        new = (repair.ROOT / name).read_bytes()
        self.assertFalse(repair.verify_imports_only(old, new + b'\nvar newCode = true\n'))

    def test_hardlink_forbidden_entire_verification(self):
        with mock.patch.object(os, 'link', side_effect=OSError(18, 'cross device')):
            self.assertEqual('PASS', repair.verify(repair.ROOT)['status'])
            self.assertEqual('PASS', prior.verify(repair.ROOT)['status'])

    def test_actual_cross_filesystem_if_available(self):
        tmpfs = Path('/dev/shm')
        if not tmpfs.exists() or os.stat(tmpfs).st_dev == os.stat(repair.ROOT).st_dev:
            self.skipTest('No distinct /dev/shm filesystem available')
        with tempfile.TemporaryDirectory(dir=tmpfs, prefix='scavium-6562-1-') as d:
            repo = self.shadow(d)
            self.assertEqual('PASS', repair.verify(repo)['status'])


if __name__ == '__main__':
    unittest.main()

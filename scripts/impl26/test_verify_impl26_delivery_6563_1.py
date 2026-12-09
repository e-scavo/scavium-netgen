"""Impl26 6563.1: byte-exact reconciliation, negative cases, no hardlink dependencies."""
import os
from pathlib import Path
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import verify_impl26_delivery_6563_1 as v
from scripts.impl26 import verify_impl26_delivery_6563 as old
from scripts.impl26 import verify_impl26_delivery_6562 as core


class Verify65631(unittest.TestCase):
    def shadow(self, tmp):
        root = Path(tmp) / 'scavium-netgen'
        root.mkdir()
        names = (core.historical_filenames(v.ROOT) | core.REQUIRED | v.prior.REQUIRED |
                 old.REQUIRED | v.REQUIRED | {core.MANIFEST, v.prior.MANIFEST,
                                             old.MANIFEST, v.MANIFEST})
        core.copy_tree(v.ROOT, root, names)
        return root

    def test_exact_delivery_accepted(self):
        self.assertEqual('PASS', v.verify(v.ROOT)['status'])
        self.assertEqual('PASS', old.verify(v.ROOT)['status'])

    def test_import_only_change(self):
        before = core.secure_path(v.ROOT, v.archive_name(v.GO)).read_bytes()
        after = core.secure_path(v.ROOT, v.GO).read_bytes()
        self.assertTrue(v.prior.verify_imports_only(before, after))
        self.assertEqual(v.OLD_GO_SHA, v.sha_bytes(before))
        self.assertEqual(v.NEW_GO_SHA, v.sha_bytes(after))

    def test_current_go_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            with (p / v.GO).open('ab') as out:
                out.write(b'\n// tampered\n')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_original_go_archive_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            (p / v.archive_name(v.GO)).write_bytes(b'wrong')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_original_verifier_archive_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            (p / v.archive_name(v.OLD_VERIFIER)).write_bytes(b'wrong')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_original_test_archive_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            (p / v.archive_name(v.OLD_TEST)).write_bytes(b'wrong')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_old_manifest_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            with (p / v.OLD_MANIFEST).open('ab') as out:
                out.write(b'\n# tampered\n')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_audit_prefix_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            a = p / v.AUDIT
            b = bytearray(a.read_bytes()); b[7] ^= 1; a.write_bytes(b)
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_audit_suffix_tamper_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            with (p / v.AUDIT).open('ab') as out:
                out.write(b'bad')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_missing_manifest_entry_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            m = p / v.MANIFEST
            m.write_text('\n'.join(m.read_text().splitlines()[:-1])+'\n')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_reconciliation_modified_fails(self):
        with tempfile.TemporaryDirectory() as d:
            p = self.shadow(d)
            f = p / v.RECONCILIATION
            f.write_bytes(f.read_bytes()+b' ')
            with self.assertRaises(core.IntegrityError):
                v.verify(p)

    def test_hardlink_forbidden(self):
        with mock.patch.object(os, 'link', side_effect=OSError(18, 'cross device')):
            self.assertEqual('PASS', v.verify(v.ROOT)['status'])
            self.assertEqual('PASS', old.verify(v.ROOT)['status'])

    def test_real_cross_filesystem_if_available(self):
        shm = Path('/dev/shm')
        if not shm.is_dir() or shm.stat().st_dev == v.ROOT.stat().st_dev:
            self.skipTest('No distinct /dev/shm filesystem available')
        with tempfile.TemporaryDirectory(dir=shm, prefix='scavium-6563-1-') as d:
            self.assertEqual('PASS', v.verify(self.shadow(d))['status'])


if __name__ == '__main__':
    unittest.main()

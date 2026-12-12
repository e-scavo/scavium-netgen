"""Negative integrity tests for cut 6569.3. No production writes."""
from pathlib import Path
import shutil
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6569_3 as v

class VerifyCut6569_3(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='scavium-6569.3-test-')
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        for name in v.REQUIRED | {v.MANIFEST, v.OLD_MANIFEST} | v.previous.all_verification_names(v.ROOT):
            f = self.root / name
            f.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(v.ROOT / name, f)

    def test_valid(self):
        self.assertEqual('PASS', v.verify(self.root, with_shadow=False)['status'])

    def test_changed_production_file(self):
        path = self.root / 'cmd/scavium-faucet/internal/chain/nonce.go'
        path.write_bytes(path.read_bytes() + b'\n')
        with self.assertRaises(v.IntegrityError):
            v.verify(self.root, with_shadow=False)

    def test_preimage_modified(self):
        path = self.root / v.archive_name('cmd/scavium-faucet/internal/chain/nonce.go')
        path.write_bytes(path.read_bytes() + b'\n')
        with self.assertRaises(v.IntegrityError):
            v.verify(self.root, with_shadow=False)

    def test_duplicate_manifest_row(self):
        path = self.root / v.MANIFEST
        contents = path.read_text()
        entry = next(line for line in contents.splitlines() if line and not line.startswith('#'))
        path.write_text(contents + entry + '\n')
        with self.assertRaises(v.IntegrityError):
            v.verify(self.root, with_shadow=False)

    def test_historical_audit_prefix_modified(self):
        path = self.root / v.AUDIT
        data = bytearray(path.read_bytes()); data[0] ^= 1; path.write_bytes(data)
        with self.assertRaises((v.IntegrityError, v.previous.IntegrityError)):
            v.verify(self.root, with_shadow=False)

    def test_real_cross_filesystem_shadow(self):
        foreign = Path('/dev/shm')
        if not foreign.is_dir() or foreign.stat().st_dev == self.root.stat().st_dev:
            self.skipTest('no independent filesystem mounted')
        with tempfile.TemporaryDirectory(prefix='scavium-6569.3-crossdev-', dir=foreign) as td:
            shadow = v.shadow_previous(self.root, Path(td), check_historical=False)
            self.assertNotEqual(shadow.stat().st_dev, self.root.stat().st_dev)
            self.assertEqual(v.OLD_MANIFEST_SHA, v.sha_bytes((shadow / v.OLD_MANIFEST).read_bytes()))
            with (shadow / v.AUDIT).open('rb') as f:
                self.assertEqual(v.OLD_AUDIT_SHA, v.sha_bytes(f.read()))
            self.assertEqual(v.OLD_AUDIT_BYTES, (shadow / v.AUDIT).stat().st_size)

    def test_unsafe_symlink(self):
        path = self.root / 'cmd/scavium-faucet/internal/chain/nonce.go'
        path.unlink()
        path.symlink_to(v.ROOT / 'cmd/scavium-faucet/internal/chain/nonce.go')
        with self.assertRaises(v.IntegrityError):
            v.verify(self.root, with_shadow=False)

if __name__ == '__main__':
    unittest.main()

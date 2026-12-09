"""6561.1 negative fixtures: cross-filesystem copying, history, no bypass."""
import errno
from pathlib import Path
import shutil
import tempfile
import unittest
from unittest import mock

from scripts.impl26 import verify_impl26_delivery_6560 as base
from scripts.impl26 import verify_impl26_delivery_6561 as prior
from scripts.impl26 import verify_impl26_delivery_6561_1 as repair


class Verify65611Tests(unittest.TestCase):
    def test_exact_delivery_accepted(self):
        self.assertEqual(repair.verify(repair.ROOT)['status'], 'PASS')
        # Prior CLI/runner must also pass after applying the maintenance cut.
        self.assertEqual(prior.verify(repair.ROOT)['status'], 'PASS')

    def test_hardlink_forbidden_entire_verification(self):
        # Explicitly simulate EXDEV even when this test runs on one device.
        with mock.patch('os.link', side_effect=OSError(errno.EXDEV, 'cross device')):
            self.assertEqual(repair.verify(repair.ROOT)['status'], 'PASS')

    def _shadow(self, tmp):
        root = Path(tmp) / 'scavium-netgen'
        root.mkdir()
        names = {repair.MANIFEST, repair.ORIGINAL_MANIFEST,
                 *repair.REQUIRED, *prior.REQUIRED,
                 base.OLD, base.NEW, prior.cut1.NEW, prior.cut2.NEW,
                 prior.cut1.SEALED_ORIGINAL, prior.cut2.M1_ARCH,
                 prior.cut2.V1_ARCH}
        for name in (base.OLD, base.NEW, prior.cut1.NEW, prior.cut2.NEW):
            names.update(k.removeprefix(base.ROOT_PART)
                         for k in base.parse_manifest(repair.ROOT / name))
        for name in sorted(names):
            src = repair.ROOT / name
            dst = root / name
            dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(src, dst)
        return root

    def test_original_verifier_archive_tampered_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = self._shadow(tmp)
            path = root / repair.REPAIRS['scripts/impl26/verify_impl26_delivery_6561.py'][0]
            path.write_bytes(path.read_bytes() + b'X')
            with self.assertRaises(base.IntegrityError):
                repair.verify(root)

    def test_new_verifier_tampered_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = self._shadow(tmp)
            path = root / 'scripts/impl26/verify_impl26_delivery_6561.py'
            path.write_bytes(path.read_bytes() + b'X')
            with self.assertRaises(base.IntegrityError):
                repair.verify(root)

    def test_historical_manifest_tampered_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = self._shadow(tmp)
            path = root / repair.ORIGINAL_MANIFEST
            path.write_bytes(path.read_bytes() + b'X')
            with self.assertRaises(base.IntegrityError):
                repair.verify(root)

    def test_audit_prefix_tampered_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = self._shadow(tmp)
            path = root / repair.prior.AUDIT
            content = path.read_bytes()
            path.write_bytes(b'X' + content[1:])
            with self.assertRaises(base.IntegrityError):
                repair.verify(root)

    def test_missing_entry_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = self._shadow(tmp)
            (root / 'scripts/check-impl26-functional-6561-1.sh').unlink()
            with self.assertRaises(base.IntegrityError):
                repair.verify(root)

    def test_current_go_source_tampered_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = self._shadow(tmp)
            go = root / 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_atomic_iter5801.go'
            go.write_bytes(go.read_bytes() + b'// tampered\n')
            with self.assertRaises(base.IntegrityError):
                repair.verify(root)

    def test_no_hardlinks_in_original_negative_fixtures(self):
        from scripts.impl26.test_verify_impl26_delivery_6561 import Verify6561Tests
        with mock.patch('os.link', side_effect=OSError(errno.EXDEV, 'cross device')):
            with tempfile.TemporaryDirectory() as tmp:
                root = Verify6561Tests()._shadow(tmp)
                self.assertTrue((root / prior.MANIFEST).is_file())


if __name__ == '__main__':
    unittest.main()

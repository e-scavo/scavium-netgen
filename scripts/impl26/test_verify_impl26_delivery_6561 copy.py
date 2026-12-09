"""Negative fixtures for the 6561 sealed history and delivery validator."""
import shutil
from pathlib import Path
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6561 as v
from scripts.impl26 import verify_impl26_delivery_6560 as base


class Verify6561Tests(unittest.TestCase):
    def test_exact_delivery_accepted(self):
        self.assertEqual(v.verify(v.ROOT)['status'], 'PASS')

    def _shadow(self, tmp):
        root = Path(tmp) / 'scavium-netgen'
        root.mkdir()
        names = {v.MANIFEST, *v.REQUIRED, base.OLD,base.NEW,v.cut1.NEW,v.cut2.NEW,
                 v.cut1.SEALED_ORIGINAL,v.cut2.M1_ARCH,v.cut2.V1_ARCH}
        for name in (base.OLD,base.NEW,v.cut1.NEW,v.cut2.NEW):
            names.update(k.removeprefix(base.ROOT_PART) for k in base.parse_manifest(v.ROOT / name))
        for name in names:
            src = v.ROOT / name
            dst = root / name
            dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(src,dst)
        return root

    def test_current_source_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            root = self._shadow(d)
            target = root / 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_wallet_atomic_iter5801.go'
            payload = target.read_bytes()
            target.unlink()
            target.write_bytes(payload + b'\n// unauthorized mutation\n')
            with self.assertRaises(base.IntegrityError):
                v.verify(root)

    def test_legacy_archive_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            root = self._shadow(d)
            target = root / v.LEGACY_HANDLER
            payload = target.read_bytes()
            target.unlink()
            target.write_bytes(payload + b'\n// incorrect historical bytes\n')
            with self.assertRaises(base.IntegrityError):
                v.check_prior(root)

    def test_audit_prefix_tampered_fails(self):
        with tempfile.TemporaryDirectory() as d:
            root = self._shadow(d)
            target = root / v.AUDIT
            payload = target.read_bytes()
            target.unlink()
            target.write_bytes(b'X' + payload[1:])
            with self.assertRaises(base.IntegrityError):
                v.check_prior(root)

    def test_removed_new_entry_fails(self):
        with tempfile.TemporaryDirectory() as d:
            root = self._shadow(d)
            (root/'scripts/impl26/inspect_owner_campaign_6561_readonly.py').unlink()
            with self.assertRaises(base.IntegrityError):
                v.verify(root)

if __name__ == '__main__':
    unittest.main()

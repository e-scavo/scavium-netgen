"""6555: fail closed on missing/corrupt manifest, no false delivery acceptance."""
from pathlib import Path
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6555 as app


class DeliveryTest(unittest.TestCase):
    def test_base_audit_anchor_stable(self):
        self.assertEqual(len(app.BASE_AUDIT_SHA256), 64)
        self.assertGreater(app.BASE_AUDIT_BYTES, 1000000)

    def test_missing_manifest_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            with self.assertRaises(Exception):
                app.verify(d, Path(d)/'not-exists')

    def test_blank_manifest_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            m = Path(d)/'manifest.txt'
            m.write_text('')
            with self.assertRaises(Exception):
                app.verify(d, m)

    def test_required_6555_does_not_replace_6551(self):
        self.assertIn('scripts/impl26/qbftproof/verify.go', app.load_previous().REQUIRED)
        self.assertIn('scripts/impl26/verify_px1_first_install_snapshot_6554.py', app.REQUIRED)


if __name__ == '__main__':
    unittest.main()

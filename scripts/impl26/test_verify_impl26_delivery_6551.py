"""Offline negative cases for local cut SHA/integrity gate."""
import hashlib
from pathlib import Path
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6551 as verifier


class DeliveryTests(unittest.TestCase):
    def test_requires_new_cut_files(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)/'scavium-netgen'
            p = root/'scripts/impl26/qbftproof/verify.go'
            p.parent.mkdir(parents=True)
            p.write_text('safe',encoding='utf-8')
            manifest = Path(d)/'manifest.txt'
            manifest.write_text(hashlib.sha256(b'safe').hexdigest()+'  scavium-netgen/scripts/impl26/qbftproof/verify.go\n')
            with self.assertRaisesRegex(Exception, 'required'):
                verifier.verify(root,manifest)
    def test_refuses_missing_manifest(self):
        with tempfile.TemporaryDirectory() as d:
            with self.assertRaises(Exception):
                verifier.verify(d,Path(d)/'not-found.txt')
    def test_inherited_rejects_bad_hash(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)/'scavium-netgen'
            p=root/'scripts/impl26/qbftproof/verify.go'
            p.parent.mkdir(parents=True)
            p.write_text('safe',encoding='utf-8')
            manifest=Path(d)/'manifest.txt'
            manifest.write_text('0'*64+'  scavium-netgen/scripts/impl26/qbftproof/verify.go\n')
            with self.assertRaises(Exception): verifier.verify(root,manifest)


if __name__ == '__main__':
    unittest.main()

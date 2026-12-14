"""Negative checks on independent byte copies, never the operator tree."""
import tempfile
import unittest
from pathlib import Path
from . import verify_impl26_delivery_6570 as v


class Delivery6570Tests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix='scavium-6570-integrity-')
        cls.root = Path(cls.temp.name)
        for name in sorted(v.all_verification_names(v.ROOT)):
            dst = cls.root/name
            dst.parent.mkdir(parents=True,exist_ok=True)
            dst.write_bytes(v.safe(v.ROOT,name).read_bytes())

    @classmethod
    def tearDownClass(cls):
        cls.temp.cleanup()

    def corrupt(self,name,transform):
        p=self.root/name
        original=p.read_bytes()
        try:
            p.write_bytes(transform(original))
            with self.assertRaises(v.IntegrityError):
                v.verify(self.root)
        finally:
            p.write_bytes(original)

    def test_exact_delivery_and_history(self):
        self.assertEqual(v.verify(self.root)['historical_6569_7_shadow'],'PASS')

    def test_current_source_tamper(self):
        self.corrupt(next(iter(v.MODIFIED)),lambda b:b+b'\n// drift\n')

    def test_preimage_tamper(self):
        self.corrupt(v.archive_name(next(iter(v.MODIFIED))),lambda b:b+b'\n')

    def test_audit_prefix_tamper(self):
        self.corrupt(v.AUDIT,lambda b:b'X'+b[1:])

    def test_manifest_extra(self):
        self.corrupt(v.MANIFEST,lambda b:b+b'0'*64+b'  scavium-netgen/extra\n')

    def test_previous_manifest_tamper(self):
        self.corrupt(v.previous.MANIFEST,lambda b:b+b'\n')

    def test_delta_tamper(self):
        self.corrupt(v.DELTA,lambda b:b+b'\n')

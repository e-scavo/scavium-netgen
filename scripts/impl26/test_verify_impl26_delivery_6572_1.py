import tempfile
from pathlib import Path
import unittest

from scripts.impl26 import verify_impl26_delivery_6572_1 as v


class Verify65721(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory(prefix='verify-6572-1-')
        self.addCleanup(self.temp.cleanup)
        self.root=Path(self.temp.name)
        for n in v.verification_names(v.ROOT):
            dest=self.root/n
            dest.parent.mkdir(parents=True,exist_ok=True)
            dest.write_bytes(v.safe(v.ROOT,n).read_bytes())

    def test_exact_combined_tree(self):
        result=v.verify(self.root)
        self.assertEqual(result['status'],'PASS')
        self.assertEqual(result['historical_6572_shadow'],'PASS')
        self.assertEqual(result['historical_6571_1_non_audit'],'PASS')
        self.assertEqual(result['historical_6571_1_original_audit'],'UNAVAILABLE_IN_OPERATOR_BASE')

    def test_mutation_of_current_code_rejected(self):
        p=self.root/'cmd/scavium-faucet/internal/worker/worker.go'
        p.write_bytes(p.read_bytes()+b'\n// tamper\n')
        with self.assertRaises(Exception): v.verify(self.root)

    def test_old_manifest_changed_rejected(self):
        p=self.root/v.previous.MANIFEST
        p.write_bytes(p.read_bytes()+b'\n')
        with self.assertRaises(Exception): v.verify(self.root)

    def test_old_audit_prefix_changed_rejected(self):
        p=self.root/v.AUDIT
        p.write_bytes(b'X'+p.read_bytes()[1:])
        with self.assertRaises(Exception): v.verify(self.root)

    def test_sibling_current_test_changed_rejected(self):
        p=self.root/next(iter(v.sibling.MODIFIED))
        p.write_bytes(p.read_bytes()+b'\n// tamper\n')
        with self.assertRaises(Exception): v.verify(self.root)

    def test_sibling_preimage_changed_rejected(self):
        p=self.root/v.sibling.archive_name(next(iter(v.sibling.MODIFIED)))
        p.write_bytes(p.read_bytes()+b'\n// tamper\n')
        with self.assertRaises(Exception): v.verify(self.root)

    def test_duplicate_manifest_entry_rejected(self):
        p=self.root/v.MANIFEST
        data=p.read_bytes()
        p.write_bytes(data+data.splitlines(keepends=True)[0])
        with self.assertRaises(Exception): v.verify(self.root)

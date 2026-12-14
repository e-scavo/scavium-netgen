"""Exact-byte negatives, historical replay and original 6570 integrity suite."""
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from . import verify_impl26_delivery_6570_1 as v


class Delivery65701(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory(prefix='scavium-6570.1-integrity-')
        cls.root = Path(cls.tmp.name)
        for name in sorted(v.all_verification_names(v.ROOT)):
            target = cls.root/name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(v.safe(v.ROOT, name).read_bytes())

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def test_exact_delivery_and_history(self):
        result = v.verify(self.root)
        self.assertEqual(result['historical_6570_shadow'], 'PASS')
        self.assertEqual(result['go_sources_import_groups_checked'], 13)

    def test_previous_integrity_suite_and_operator_reproduction(self):
        with tempfile.TemporaryDirectory(prefix='scavium-6570.1-previous-tests-') as tmp:
            history = Path(tmp)
            v.copy_history(self.root, history)
            self.assertEqual(v.previous.verify(history)['status'], 'PASS')
            subprocess.run([sys.executable, '-m', 'unittest', '-v',
                            'scripts.impl26.test_verify_impl26_delivery_6570'], cwd=history, check=True)
            for name, (old, new) in v.MODIFIED.items():
                path = history/name
                original = path.read_bytes()
                path.write_bytes(v.normalize_import_groups(original, name))
                try:
                    with self.assertRaises(v.IntegrityError) as err:
                        v.previous.verify(history)
                    self.assertEqual(err.exception.details['path'], name)
                    self.assertEqual(err.exception.details['actual_sha256'], new)
                    self.assertEqual(err.exception.details['expected_sha256'], old)
                finally:
                    path.write_bytes(original)

    def corrupt(self, name, transform):
        path = self.root/name
        original = path.read_bytes()
        try:
            path.write_bytes(transform(original))
            with self.assertRaises(v.IntegrityError):
                v.verify(self.root)
        finally:
            path.write_bytes(original)

    def test_old_grouping_not_accepted_as_current(self):
        for name in v.MODIFIED:
            self.corrupt(name, lambda b: (self.root/v.archive_name(name)).read_bytes())

    def test_functional_tamper(self):
        self.corrupt(next(iter(v.MODIFIED)), lambda b: b+b'\n// drift\n')

    def test_import_tamper(self):
        self.corrupt(next(iter(v.MODIFIED)), lambda b: b.replace(b'go-ethereum/common',b'go-ethereum/crypto',1))

    def test_preimage_tamper(self):
        self.corrupt(v.archive_name(next(iter(v.MODIFIED))), lambda b: b+b'\n')

    def test_previous_manifest_tamper(self):
        self.corrupt(v.previous.MANIFEST, lambda b: b+b'\n')

    def test_audit_prefix_tamper(self):
        self.corrupt(v.AUDIT, lambda b: b'X'+b[1:])

    def test_manifest_extra(self):
        self.corrupt(v.MANIFEST,lambda b:b+b'0'*64+b'  scavium-netgen/extra\n')

    def test_delta_tamper(self):
        self.corrupt(v.DELTA, lambda b: b+b'\n')

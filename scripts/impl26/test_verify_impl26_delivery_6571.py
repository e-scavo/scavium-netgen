"""6571 byte integrity, historical replay and fail-closed negatives."""
from pathlib import Path
import tempfile
import unittest
from . import verify_impl26_delivery_6571 as v


class Delivery6571(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory(prefix='scavium-6571-integrity-')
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
        self.assertEqual(result['historical_6570_1_shadow'], 'PASS')
        self.assertEqual(result['go_sources_import_groups_checked'], 15)
        self.assertEqual(result['retained_focal_tests'], 149)
        self.assertEqual(result['additional_focal_tests'], 25)

    def corrupt(self, name, transform):
        path = self.root/name
        original = path.read_bytes()
        try:
            path.write_bytes(transform(original))
            with self.assertRaises(v.IntegrityError):
                v.verify(self.root)
        finally:
            path.write_bytes(original)

    def test_current_source_tamper(self):
        self.corrupt(next(iter(v.MODIFIED)), lambda b: b+b'\n// drift\n')

    def test_preimage_tamper(self):
        self.corrupt(v.archive_name(next(iter(v.MODIFIED))), lambda b: b+b'\n')

    def test_previous_manifest_tamper(self):
        self.corrupt(v.previous.MANIFEST, lambda b: b+b'\n')

    def test_audit_prefix_tamper(self):
        self.corrupt(v.AUDIT, lambda b: b'X'+b[1:])

    def test_manifest_extra(self):
        self.corrupt(v.MANIFEST, lambda b: b+b'0'*64+b'  scavium-netgen/extra\n')

    def test_delta_tamper(self):
        self.corrupt(v.DELTA, lambda b: b+b'\n')

    def test_selection_tamper(self):
        self.corrupt('scripts/impl26/focused_go_selection_6571.json', lambda b: b+b'\n')

    def test_old_source_not_accepted_as_current(self):
        name = next(iter(v.MODIFIED))
        self.corrupt(name, lambda b: (self.root/v.archive_name(name)).read_bytes())

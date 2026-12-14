"""Regression tests for the 6571.1 SHA, import and historical-cut verifier."""
import shutil
import tempfile
import unittest
from pathlib import Path

from scripts.impl26 import verify_impl26_delivery_6571_1 as cut


class Delivery65711(unittest.TestCase):
    def test_exact_delivery_and_shadow_history_pass(self):
        result = cut.verify()
        self.assertEqual(result["status"], "PASS")
        self.assertEqual(result["historical_6571_shadow"], "PASS")
        self.assertEqual(result["sqlite_migrations_modified"], 0)

    def test_canonical_import_groups_reject_mixed_stdlib(self):
        source = b'package sqlite\n\nimport (\n\t"context"\n\t"github.com/example/test"\n\t"fmt"\n)\n'
        self.assertNotEqual(cut.stable_imports(source, 'test.go'), source)
        fixed = cut.stable_imports(source, 'test.go')
        self.assertEqual(cut.stable_imports(fixed, 'test.go'), fixed)

    def copy_verification_inputs(self, dst):
        for name in sorted(cut.all_verification_names(cut.ROOT)):
            src = cut.ROOT / name
            target = dst / name
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(src, target)

    def test_mutated_source_rejected_without_changing_original(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6571-1-mutation-") as tmp:
            dst = Path(tmp)
            self.copy_verification_inputs(dst)
            source = dst / sorted(cut.MODIFIED)[0]
            source.write_bytes(source.read_bytes() + b'\n')
            with self.assertRaises(cut.IntegrityError):
                cut.verify(dst)

    def test_missing_historical_preimage_fails(self):
        with tempfile.TemporaryDirectory(prefix="scavium-6571-1-archive-") as tmp:
            dst = Path(tmp)
            self.copy_verification_inputs(dst)
            (dst / sorted(cut.PREIMAGES)[0]).unlink()
            with self.assertRaises((cut.IntegrityError, cut.base_integrity.IntegrityError, FileNotFoundError)):
                cut.verify(dst)


if __name__ == '__main__':
    unittest.main()

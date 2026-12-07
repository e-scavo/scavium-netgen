import hashlib
from pathlib import Path
import tempfile
import unittest
import importlib.util

spec = importlib.util.spec_from_file_location('delivery6548', Path(__file__).with_name('verify_impl26_delivery_6548.py'))
checker = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checker)


class DeliveryTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.repo = Path(self.temp.name) / 'scavium-netgen'
        self.file = self.repo / 'scripts/impl26/example.py'
        self.file.parent.mkdir(parents=True)
        self.file.write_text('safe value\n')
        self.manifest = Path(self.temp.name) / 'manifest.txt'
        self.item = 'scavium-netgen/scripts/impl26/example.py'
        self._write_manifest()

    def _write_manifest(self, content=None):
        sha = hashlib.sha256(self.file.read_bytes()).hexdigest()
        self.manifest.write_text(content if content is not None else f'{sha}  {self.item}\n')

    def test_correct_manifest_passes(self):
        self.assertEqual(checker.verify(self.repo, self.manifest)['verified_files'], 1)

    def test_missing_file_rejected(self):
        self.file.unlink()
        with self.assertRaises(checker.DeliveryError):
            checker.verify(self.repo, self.manifest)

    def test_modified_file_rejected(self):
        self.file.write_text('changed')
        with self.assertRaises(checker.DeliveryError):
            checker.verify(self.repo, self.manifest)

    def test_symlink_rejected(self):
        target = self.file.parent / 'copy.py'
        self.file.rename(target)
        self.file.symlink_to(target)
        with self.assertRaises(checker.DeliveryError):
            checker.verify(self.repo, self.manifest)

    def test_duplicate_entries_rejected(self):
        self._write_manifest(self.manifest.read_text() * 2)
        with self.assertRaises(checker.DeliveryError):
            checker.verify(self.repo, self.manifest)

    def test_path_escape_rejected(self):
        sha = hashlib.sha256(self.file.read_bytes()).hexdigest()
        self._write_manifest(f'{sha}  scavium-netgen/scripts/impl26/../../../../secret\n')
        with self.assertRaises(checker.DeliveryError):
            checker.verify(self.repo, self.manifest)

    def test_missing_cut_modules_rejected(self):
        with self.assertRaises(checker.DeliveryError):
            checker.verify(self.repo, self.manifest, check_required=True)


if __name__ == '__main__':
    unittest.main()

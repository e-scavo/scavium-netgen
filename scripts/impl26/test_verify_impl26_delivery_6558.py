"""6558: independent manifest/continuity negative fixtures; no remote side effects."""
from pathlib import Path
import shutil
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6558 as app


class DeliveryIntegrityTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.repo = Path(self.tmp.name)
        source = Path(__file__).resolve().parents[2]
        prior = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6555.txt'
        old = app.previous()
        old_entries = app.read_entries(source/prior, old)
        all_files = set(app.REQUIRED) | {k.removeprefix('scavium-netgen/') for k in old_entries} | {prior}
        for name in all_files:
            path = self.repo/name
            path.parent.mkdir(parents=True, exist_ok=True)
            if name == 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6558.log' and not (source/name).is_file():
                path.write_text('fixture only')
            else:
                shutil.copyfile(source/name, path)
        self.manifest = self.repo/'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6558.txt'
        self.write_manifest()

    def write_manifest(self):
        self.manifest.write_text('# synthetic cut6558\n' + ''.join(
            f'{app.digest(self.repo/name)}  scavium-netgen/{name}\n' for name in sorted(app.REQUIRED)))

    def test_valid_cut_including_unchanged_6555(self):
        result = app.verify(self.repo,self.manifest)
        self.assertEqual(result['status'],'PASS')
        self.assertTrue(result['historical_6555_files_unchanged'])
        self.assertEqual(result['verified_files'],len(app.REQUIRED))

    def test_new_file_tamper_rejected(self):
        p=self.repo/app.REQUIRED[0]
        p.write_bytes(p.read_bytes()+b'evil')
        with self.assertRaises(Exception):
            app.verify(self.repo,self.manifest)

    def test_prior_6555_file_tamper_rejected(self):
        p=self.repo/'scripts/impl26/check_flutter_testnet_public_6553.py'
        p.write_bytes(p.read_bytes()+b'evil')
        with self.assertRaises(Exception):
            app.verify(self.repo,self.manifest)

    def test_prior_audit_prefix_tamper_rejected(self):
        p=self.repo/app.AUDIT_PATH
        data=p.read_bytes()
        p.write_bytes(b'X'+data[1:])
        self.write_manifest()  # new hash alone must not bypass historical anchor
        with self.assertRaises(Exception):
            app.verify(self.repo,self.manifest)

    def test_missing_required_file_rejected(self):
        (self.repo/app.REQUIRED[0]).unlink()
        with self.assertRaises(Exception):
            app.verify(self.repo,self.manifest)

    def test_duplicate_manifest_entry_rejected(self):
        with self.manifest.open('a') as fd:
            fd.write(f'{app.digest(self.repo/app.REQUIRED[0])}  scavium-netgen/{app.REQUIRED[0]}\n')
        with self.assertRaises(Exception):
            app.verify(self.repo,self.manifest)

    def test_missing_required_manifest_line_rejected(self):
        self.manifest.write_text('# incomplete\n'+
            f'{app.digest(self.repo/app.REQUIRED[0])}  scavium-netgen/{app.REQUIRED[0]}\n')
        with self.assertRaises(Exception):
            app.verify(self.repo,self.manifest)


if __name__ == '__main__':
    unittest.main()

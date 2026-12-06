"""PX1 legacy input must really contain the historical faucet base tables."""
from contextlib import closing
import importlib.util
from pathlib import Path
import sqlite3
import tempfile
import unittest
import shutil
import json

p=Path(__file__).with_name('verify_px1_row_identity_6530.py')
spec=importlib.util.spec_from_file_location('identity6537', p)
identity=importlib.util.module_from_spec(spec)
spec.loader.exec_module(identity)


class MinimumSourceSchema6537(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.bundle=Path(tmp.name)
        source=self.bundle / identity.FILES[0]
        with closing(sqlite3.connect(source)) as db:
            db.executescript('''
                CREATE TABLE requests(id TEXT PRIMARY KEY, address TEXT);
                INSERT INTO requests VALUES ('claim_a','0xabc');
                CREATE TABLE transactions(id INTEGER PRIMARY KEY,request_id TEXT);
                INSERT INTO transactions VALUES (1,'claim_a');
            ''')
        self.sync()

    def sync(self):
        for name in identity.FILES[1:]:
            shutil.copyfile(self.bundle / identity.FILES[0], self.bundle / name)
        report={'status':'passed','before_migrations':1,'required_before_migrations':1}
        for name, key in zip(identity.FILES, ('backup_sha256','upgraded_sha256','restore_sha256')):
            report[key]=identity.fingerprint(self.bundle / name)
        (self.bundle / 'report.json').write_text(json.dumps(report))

    def test_baseline_with_later_tables_absent(self):
        self.assertEqual(identity.verify_bundle(self.bundle,1)['status'],'PASS')

    def test_missing_requests_or_transactions_refused_even_when_report_rehashed(self):
        for table in ('requests','transactions'):
            with self.subTest(table=table):
                with closing(sqlite3.connect(self.bundle / identity.FILES[0])) as db:
                    db.execute('DROP TABLE ' + table)
                    db.commit()
                self.sync()
                with self.assertRaisesRegex(identity.ProofError, 'mandatory historical faucet'):
                    identity.verify_bundle(self.bundle,1)
                # Restore for next case; independently verify both tables.
                with closing(sqlite3.connect(self.bundle / identity.FILES[0])) as db:
                    if table == 'requests':
                        db.execute('CREATE TABLE requests(id TEXT PRIMARY KEY, address TEXT)')
                    else:
                        db.execute('CREATE TABLE transactions(id INTEGER PRIMARY KEY, request_id TEXT)')
                    db.commit()
                self.sync()


if __name__ == '__main__':
    unittest.main()

"""PX1 actual SQLite fixture validation; isolated offline, no Go, no VPS."""
import importlib.util
from contextlib import closing
import json
from pathlib import Path
import shutil
import sqlite3
import tempfile
import unittest
from unittest import mock

source = Path(__file__).with_name('verify_px1_row_identity_6530.py')
spec = importlib.util.spec_from_file_location('identity6530', source)
identity = importlib.util.module_from_spec(spec)
spec.loader.exec_module(identity)


class PX1RecordIdentity6530(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.bundle = self.root / 'proof'
        self.bundle.mkdir()
        db = self.bundle / identity.FILES[0]
        with closing(sqlite3.connect(db)) as con:
            con.executescript('''
                CREATE TABLE requests (id TEXT PRIMARY KEY, address TEXT, amount_wei TEXT,
                                      created_at TEXT, status TEXT, updated_at TEXT);
                INSERT INTO requests VALUES ('claim_a', '0xabc', '100', '2020-01-01', 'pending', '2020-01-01');
                CREATE TABLE transactions (id INTEGER PRIMARY KEY, request_id TEXT, tx_hash TEXT,
                         from_address TEXT, to_address TEXT, value_wei TEXT, created_at TEXT);
                INSERT INTO transactions VALUES (1, 'claim_a', '0xhash', 'sender', 'receiver', '100', '2020');
                CREATE TABLE signed_transaction_attempts (claim_id TEXT PRIMARY KEY, tx_hash TEXT,
                        signed_tx BLOB, nonce INTEGER, sender_address TEXT, chain_id INTEGER, prepared_at TEXT);
                INSERT INTO signed_transaction_attempts VALUES ('claim_a', '0xhash', x'00ff', 3,
                         'sender', 1987374788, '2020');
                CREATE TABLE abuse_signals (id INTEGER PRIMARY KEY, kind TEXT, address TEXT,
                         claim_id TEXT, created_at TEXT);
                INSERT INTO abuse_signals VALUES (1, 'observed', '0xabc', 'claim_a', '2020');
            ''')
        for path in identity.FILES[1:]:
            shutil.copyfile(db, self.bundle / path)
        self.write_report()

    def write_report(self):
        report = {'status': 'passed', 'before_migrations': 68,
                  'required_before_migrations': 68,
                  'backup_sha256': identity.fingerprint(self.bundle / identity.FILES[0]),
                  'upgraded_sha256': identity.fingerprint(self.bundle / identity.FILES[1]),
                  'restore_sha256': identity.fingerprint(self.bundle / identity.FILES[2])}
        (self.bundle / 'report.json').write_text(json.dumps(report))

    def mutate(self, filename, sql):
        with closing(sqlite3.connect(self.bundle / filename)) as db:
            db.execute(sql)
            db.commit()
        self.write_report()  # hash of the altered DB is valid; semantic proof still must fail

    def test_equal_legacy_migration_and_restoration(self):
        result = identity.verify_bundle(self.bundle, 68)
        self.assertEqual(result['status'], 'PASS')
        self.assertEqual(len(result['tables_checked']), 4)
        self.assertEqual(result['source_rows']['signed_transaction_attempts'], 1)

    def test_changed_request_address_same_row_count_is_rejected(self):
        self.mutate('upgraded.sqlite', "UPDATE requests SET address='wrong' WHERE id='claim_a'")
        with self.assertRaisesRegex(identity.ProofError, 'record identity changed: requests'):
            identity.verify_bundle(self.bundle, 68)

    def test_changed_signed_payload_same_tx_hash_is_rejected(self):
        self.mutate('upgraded.sqlite', "UPDATE signed_transaction_attempts SET signed_tx=x'00fe'")
        with self.assertRaisesRegex(identity.ProofError, 'signed_transaction_attempts'):
            identity.verify_bundle(self.bundle, 68)

    def test_mutable_status_change_allowed(self):
        self.mutate('upgraded.sqlite', "UPDATE requests SET status='failed', updated_at='2025'")
        self.assertEqual(identity.verify_bundle(self.bundle, 68)['status'], 'PASS')

    def test_restore_altered_even_when_report_hash_recomputed(self):
        self.mutate('restore-verified.sqlite', "UPDATE transactions SET tx_hash='evil'")
        with self.assertRaisesRegex(identity.ProofError, 'restored record identity differs'):
            identity.verify_bundle(self.bundle, 68)

    def test_report_hash_does_not_match(self):
        with closing(sqlite3.connect(self.bundle / 'upgraded.sqlite')) as db:
            db.execute('DELETE FROM requests')
            db.commit()
        with self.assertRaisesRegex(identity.ProofError, 'SHA256'):
            identity.verify_bundle(self.bundle, 68)

    def test_reject_sidecar_and_symlink(self):
        f = self.bundle / 'upgraded.sqlite-wal'
        f.write_bytes(b'')
        with self.assertRaisesRegex(identity.ProofError, 'WAL/SHM'):
            identity.verify_bundle(self.bundle, 68)
        f.unlink()
        old = self.bundle / 'upgraded.sqlite'
        copy = self.root / 'elsewhere.sqlite'
        old.replace(copy)
        old.symlink_to(copy)
        with self.assertRaisesRegex(identity.ProofError, 'regular file'):
            identity.verify_bundle(self.bundle, 68)

    def test_legacy_table_absent_can_be_added(self):
        for filename in identity.FILES:
            with closing(sqlite3.connect(self.bundle / filename)) as db:
                db.execute('DROP TABLE abuse_signals')
                db.commit()
        self.write_report()
        self.assertEqual(len(identity.verify_bundle(self.bundle, 68)['tables_checked']), 3)

    def test_wrong_required_prefix_is_rejected(self):
        with self.assertRaisesRegex(identity.ProofError, 'baseline'):
            identity.verify_bundle(self.bundle, 69)


if __name__ == '__main__':
    unittest.main()

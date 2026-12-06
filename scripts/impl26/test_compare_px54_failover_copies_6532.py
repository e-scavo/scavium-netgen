"""Real SQLite offline synthetic PX5.4 failover-copy regression."""
from contextlib import closing
import importlib.util
from pathlib import Path
import shutil
import sqlite3
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('px54_6532', Path(__file__).with_name('compare_px54_failover_copies_6532.py'))
px54 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(px54)


class TestPX54Snapshot6532(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.before = Path(self.tmp.name) / 'before.sqlite'
        self.after = Path(self.tmp.name) / 'after.sqlite'
        with closing(sqlite3.connect(self.before)) as db:
            db.executescript('''
            CREATE TABLE requests (id TEXT PRIMARY KEY, address TEXT, status TEXT);
            INSERT INTO requests VALUES ('claim_test', 'account', 'confirmed');
            CREATE TABLE transactions (id INTEGER PRIMARY KEY, request_id TEXT, tx_hash TEXT);
            INSERT INTO transactions VALUES (1, 'claim_test', '0xhash');
            CREATE TABLE signed_transaction_attempts (claim_id TEXT PRIMARY KEY, signed_tx BLOB, resolved_at TEXT);
            INSERT INTO signed_transaction_attempts VALUES ('claim_test', x'00ff', 'done');
            CREATE TABLE broadcast_inflight (id INTEGER PRIMARY KEY, claim_id TEXT);
            ''')
        shutil.copyfile(self.before, self.after)

    def change(self, sql):
        with closing(sqlite3.connect(self.after)) as db:
            db.execute(sql)
            db.commit()

    def test_equal_snapshots(self):
        result = px54.compare(self.before, self.after, 'claim_test')
        self.assertEqual(result['status'], 'PASS')
        self.assertEqual(result['different_tables'], [])

    def test_changed_signed_payload_requires_review(self):
        self.change("UPDATE signed_transaction_attempts SET signed_tx=x'00fe'")
        r = px54.compare(self.before, self.after, 'claim_test')
        self.assertEqual(r['status'], 'REVIEW_REQUIRED')
        self.assertIn('signed_transaction_attempts', r['different_tables'])

    def test_new_rebroadcast_or_claim_requires_review(self):
        self.change("INSERT INTO transactions VALUES (2,'claim_test','0xsecond')")
        self.assertIn('transactions', px54.compare(self.before, self.after)['different_tables'])

    def test_changed_status_requires_review(self):
        self.change("UPDATE requests SET status='failed'")
        self.assertIn('requests', px54.compare(self.before, self.after)['different_tables'])

    def test_missing_claim_or_identical_input_rejected(self):
        with self.assertRaisesRegex(px54.Difference, 'historical claim absent'):
            px54.compare(self.before, self.after, 'not-present')
        with self.assertRaisesRegex(px54.Difference, 'independent'):
            px54.compare(self.before, self.before)

    def test_sidecar_symlink_and_corrupt_rejected(self):
        self.after.with_name(self.after.name+'-wal').write_bytes(b'')
        with self.assertRaisesRegex(px54.Difference, 'WAL/SHM'):
            px54.compare(self.before, self.after)
        self.after.with_name(self.after.name+'-wal').unlink()
        self.after.unlink()
        self.after.symlink_to(self.before)
        with self.assertRaisesRegex(px54.Difference, 'independent'):
            px54.compare(self.before, self.after)

    def test_missing_required_table_is_rejected(self):
        self.change('DROP TABLE signed_transaction_attempts')
        with self.assertRaisesRegex(px54.Difference, 'required durable journal'):
            px54.compare(self.before, self.after)


if __name__ == '__main__':
    unittest.main()

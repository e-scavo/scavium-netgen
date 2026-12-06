"""Isolated offline failover evidence wrapper tests."""
from contextlib import closing
import importlib.util
from pathlib import Path
import shutil
import sqlite3
import tempfile
import unittest

p = Path(__file__).with_name('verify_px54_failover_evidence_6535.py')
spec = importlib.util.spec_from_file_location('verify6535', p)
verify = importlib.util.module_from_spec(spec)
spec.loader.exec_module(verify)


class FailoverEvidence6535(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.before = Path(tmp.name) / 'before.sqlite'
        self.after = Path(tmp.name) / 'after.sqlite'
        self.evidence = Path(tmp.name) / 'evidence.json'
        with closing(sqlite3.connect(self.before)) as db:
            db.executescript('''
                CREATE TABLE requests (id TEXT PRIMARY KEY, status TEXT);
                INSERT INTO requests VALUES ('claim_historical', 'confirmed');
                CREATE TABLE transactions (id INTEGER PRIMARY KEY, request_id TEXT);
                CREATE TABLE signed_transaction_attempts (claim_id TEXT PRIMARY KEY, resolved_at TEXT);
                CREATE TABLE broadcast_inflight (id INTEGER PRIMARY KEY, claim_id TEXT);
                CREATE TABLE reconciliation_fence (id INTEGER PRIMARY KEY, owner TEXT, expires_at TEXT);
                INSERT INTO reconciliation_fence VALUES(1, '', '1970-01-01T00:00:00Z');
            ''')
        shutil.copyfile(self.before, self.after)

    def mutate(self, statement):
        with closing(sqlite3.connect(self.after)) as db:
            db.execute(statement)
            db.commit()

    def test_equal_snapshots_and_exclusive_private_evidence(self):
        report = verify.run(self.before, self.after, 'claim_historical')
        self.assertEqual(report['status'], 'PASS')
        self.assertEqual(report['before']['sha256'], report['after']['sha256'])
        self.assertIn('RPC receipt', ' '.join(report['still_required']))
        verify.exclusive_evidence(self.evidence, report)
        self.assertEqual(self.evidence.stat().st_mode & 0o777, 0o600)
        with self.assertRaises((OSError, verify.compare.Difference)):
            verify.exclusive_evidence(self.evidence, report)

    def test_status_change_blocks_even_when_no_new_rows(self):
        self.mutate("UPDATE requests SET status='sent'")
        result = verify.run(self.before, self.after)
        self.assertEqual(result['status'], 'REVIEW_REQUIRED')
        self.assertIn('requests', result['durable_comparison']['different_tables'])

    def test_paused_claim_is_not_silently_accepted(self):
        self.mutate("INSERT INTO requests VALUES ('claim_paused','paused')")
        result = verify.run(self.before, self.after)
        self.assertEqual(result['status'], 'REVIEW_REQUIRED')
        self.assertEqual(result['after']['checks']['paused_claims_require_review'], 1)

    def test_optional_monotonic_released_fence_only(self):
        with closing(sqlite3.connect(self.before)) as db:
            db.execute('DROP TABLE reconciliation_fence')
            db.execute('CREATE TABLE reconciliation_fence (id INTEGER PRIMARY KEY, generation INTEGER NOT NULL, owner TEXT, expires_at TEXT)')
            db.execute("INSERT INTO reconciliation_fence VALUES(1,5,'','1970-01-01T00:00:00Z')")
            db.commit()
        shutil.copyfile(self.before, self.after)
        self.mutate('UPDATE reconciliation_fence SET generation=6')
        self.assertEqual(verify.run(self.before, self.after)['status'], 'REVIEW_REQUIRED')
        approved = verify.run(self.before, self.after, allow_fence_generation_advance=True)
        self.assertEqual(approved['status'], 'PASS')
        self.assertEqual(approved['explicit_fence_generation_exception']['after_generation'], 6)
        self.mutate('UPDATE reconciliation_fence SET generation=4')
        with self.assertRaisesRegex(verify.compare.Difference, 'monotonically'):
            verify.run(self.before, self.after, allow_fence_generation_advance=True)

    def test_fence_exception_cannot_cover_mutated_business_row(self):
        with closing(sqlite3.connect(self.before)) as db:
            db.execute('DROP TABLE reconciliation_fence')
            db.execute('CREATE TABLE reconciliation_fence (id INTEGER PRIMARY KEY, generation INTEGER NOT NULL, owner TEXT, expires_at TEXT)')
            db.execute("INSERT INTO reconciliation_fence VALUES(1,5,'','1970-01-01T00:00:00Z')")
            db.commit()
        shutil.copyfile(self.before, self.after)
        self.mutate('UPDATE reconciliation_fence SET generation=6')
        self.mutate("UPDATE requests SET status='failed'")
        self.assertEqual(verify.run(self.before, self.after, allow_fence_generation_advance=True)['status'],
                         'REVIEW_REQUIRED')

    def test_same_snapshot_and_changed_signed_payload_rejected(self):
        with self.assertRaisesRegex(verify.compare.Difference, 'independent'):
            verify.run(self.before, self.before)
        with closing(sqlite3.connect(self.before)) as db:
            db.execute("INSERT INTO signed_transaction_attempts VALUES ('claim_historical','done')")
            db.commit()
        shutil.copyfile(self.before, self.after)
        self.mutate("UPDATE signed_transaction_attempts SET resolved_at='other'")
        self.assertIn('signed_transaction_attempts',
                      verify.run(self.before, self.after)['durable_comparison']['different_tables'])


if __name__ == '__main__':
    unittest.main()

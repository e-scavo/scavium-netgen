"""Offline PX5.4 preflight is conservative and never accepts active journals."""
from contextlib import closing
import importlib.util
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest import mock

src = Path(__file__).with_name('preflight_px54_quiet_6534.py')
spec = importlib.util.spec_from_file_location('preflight6534', src)
preflight = importlib.util.module_from_spec(spec)
spec.loader.exec_module(preflight)


class QuietPreflight6534(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path = Path(tmp.name) / 'offline.sqlite'
        with closing(sqlite3.connect(self.path)) as db:
            db.executescript('''
                CREATE TABLE requests (id TEXT PRIMARY KEY, status TEXT);
                INSERT INTO requests VALUES ('claim_historical', 'confirmed');
                CREATE TABLE transactions (id INTEGER PRIMARY KEY, tx_hash TEXT);
                CREATE TABLE signed_transaction_attempts (claim_id TEXT PRIMARY KEY, resolved_at TEXT);
                CREATE TABLE broadcast_inflight (id INTEGER PRIMARY KEY, claim_id TEXT);
                CREATE TABLE reconciliation_fence (id INTEGER PRIMARY KEY, owner TEXT, expires_at TEXT);
                INSERT INTO reconciliation_fence VALUES(1, '', '1970-01-01T00:00:00Z');
            ''')

    def change(self, query):
        with closing(sqlite3.connect(self.path)) as db:
            db.execute(query)
            db.commit()

    def test_quiet_is_only_snapshot_preflight_not_rpc_proof(self):
        report = preflight.assess(self.path, 'claim_historical')
        self.assertEqual(report['status'], 'PASS')
        self.assertTrue(report['checks']['reconciliation_fence_released'])
        self.assertIn('cannot prove', ' '.join(report['limitations']))

    def test_queued_sent_and_unknown_claims_require_review(self):
        for status in ('received', 'validated', 'queued', 'sending', 'sent', 'future'):
            with self.subTest(status=status):
                self.change("UPDATE requests SET status='" + status + "'")
                self.assertEqual(preflight.assess(self.path)['status'], 'REVIEW_REQUIRED')

    def test_paused_claim_requires_human_review(self):
        self.change("UPDATE requests SET status='paused'")
        report = preflight.assess(self.path)
        self.assertEqual(report['checks']['paused_claims_require_review'], 1)
        self.assertEqual(report['status'], 'REVIEW_REQUIRED')

    def test_signed_and_inflight_barriers_require_review(self):
        self.change("INSERT INTO signed_transaction_attempts VALUES ('claim_historical', NULL)")
        self.assertEqual(preflight.assess(self.path)['status'], 'REVIEW_REQUIRED')
        self.change("UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:00Z'")
        self.assertEqual(preflight.assess(self.path)['status'], 'PASS')
        self.change("INSERT INTO broadcast_inflight VALUES (1, 'claim_historical')")
        self.assertEqual(preflight.assess(self.path)['status'], 'REVIEW_REQUIRED')

    def test_any_fence_owner_or_unexpected_expiry_requires_review(self):
        self.change("UPDATE reconciliation_fence SET owner='stale-owner'")
        self.assertEqual(preflight.assess(self.path)['status'], 'REVIEW_REQUIRED')
        self.change("UPDATE reconciliation_fence SET owner='',expires_at='2099-01-01T00:00:00Z'")
        self.assertEqual(preflight.assess(self.path)['status'], 'REVIEW_REQUIRED')

    def test_missing_table_claim_and_wal_sidecar_rejected(self):
        self.change('DROP TABLE broadcast_inflight')
        with self.assertRaisesRegex(preflight.compare.Difference, 'schema'):
            preflight.assess(self.path)
        with closing(sqlite3.connect(self.path)) as db:
            db.execute('CREATE TABLE broadcast_inflight (id INTEGER, claim_id TEXT)')
        with self.assertRaisesRegex(preflight.compare.Difference, 'historical claim'):
            preflight.assess(self.path, 'not-present')
        sidecar = Path(str(self.path) + '-wal')
        sidecar.write_bytes(b'')
        with self.assertRaisesRegex(preflight.compare.Difference, 'WAL/SHM'):
            preflight.assess(self.path)


if __name__ == '__main__':
    unittest.main()

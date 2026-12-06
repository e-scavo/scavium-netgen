"""One end-to-end LOCAL dry run: capture, human queue, safety preflight."""
from contextlib import closing, redirect_stdout
from io import StringIO
import importlib.util
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest


def load(name, file):
    p = Path(__file__).with_name(file)
    spec = importlib.util.spec_from_file_location(name, p)
    obj = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(obj)
    return obj


capture = load('capture6541', 'capture_px54_online_backup_6539.py')
paused = load('paused6541', 'inventory_px54_paused_6540.py')
quiet = load('quiet6541', 'preflight_px54_quiet_6534.py')


class CaptureReviewIntegration6541(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.private = self.root / 'private'
        self.private.mkdir(mode=0o700)
        self.source = self.root / 'live_fixture.sqlite'
        self.copy = self.private / 'pre.sqlite'
        self.review = self.private / 'review.json'
        with closing(sqlite3.connect(self.source)) as db:
            db.executescript('''
                PRAGMA journal_mode=WAL;
                CREATE TABLE requests (id TEXT PRIMARY KEY, status TEXT);
                INSERT INTO requests VALUES ('claim_historical', 'confirmed');
                INSERT INTO requests VALUES ('claim_review', 'paused');
                CREATE TABLE transactions (id INTEGER PRIMARY KEY, request_id TEXT);
                CREATE TABLE signed_transaction_attempts (claim_id TEXT PRIMARY KEY, resolved_at TEXT);
                CREATE TABLE broadcast_inflight (id INTEGER PRIMARY KEY, claim_id TEXT);
                CREATE TABLE reconciliation_fence (id INTEGER PRIMARY KEY, owner TEXT, expires_at TEXT);
                INSERT INTO reconciliation_fence VALUES(1, '', '1970-01-01T00:00:00Z');
            ''')

    def test_paused_cannot_automatically_greenlight_failover(self):
        cap = capture.capture(self.source, self.copy)
        self.assertEqual(cap['status'], 'CAPTURED')
        self.assertEqual(cap['sha256'], paused.scan(self.copy)['snapshot_sha256'])
        stream = StringIO()
        with redirect_stdout(stream):
            rc = paused.main(['--database', str(self.copy), '--output', str(self.review)])
        self.assertEqual(rc, 2)
        self.assertEqual(json.loads(stream.getvalue())['paused_count'], 1)
        self.assertEqual(quiet.assess(self.copy)['status'], 'REVIEW_REQUIRED')
        self.assertEqual(json.loads(self.review.read_text())['items'][0]['review'],
                         'PENDING_HUMAN_DECISION')
        with closing(sqlite3.connect(self.source)) as db:
            self.assertEqual(db.execute("SELECT status FROM requests WHERE id='claim_review'").fetchone()[0], 'paused')

    def test_quiet_snapshot_passes_with_no_paused(self):
        with closing(sqlite3.connect(self.source)) as db:
            db.execute("UPDATE requests SET status='failed' WHERE id='claim_review'")
            db.commit()
        capture.capture(self.source, self.copy)
        self.assertEqual(quiet.assess(self.copy)['status'], 'PASS')
        self.assertEqual(paused.scan(self.copy)['paused_count'], 0)


if __name__ == '__main__':
    unittest.main()

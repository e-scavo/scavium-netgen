"""Offline tests of the online SQLite snapshot tool; never touch production."""
import importlib.util
import json
from pathlib import Path
import os
import sqlite3
import tempfile
import unittest
from contextlib import closing
from unittest import mock

p = Path(__file__).with_name('capture_px54_online_backup_6539.py')
spec = importlib.util.spec_from_file_location('capture6539', p)
capture = importlib.util.module_from_spec(spec)
spec.loader.exec_module(capture)


class CaptureOnline6539(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.src_dir = self.root / 'src'
        self.dest_dir = self.root / 'private'
        self.src_dir.mkdir()
        self.dest_dir.mkdir(mode=0o700)
        self.src = self.src_dir / 'faucet.db'
        self.target = self.dest_dir / 'before.sqlite'
        with closing(sqlite3.connect(self.src)) as db:
            db.executescript('''
                PRAGMA journal_mode=WAL;
                CREATE TABLE requests(id TEXT PRIMARY KEY, status TEXT);
                INSERT INTO requests VALUES ('claim_a','confirmed');
                CREATE TABLE transactions(id INTEGER PRIMARY KEY);
                CREATE TABLE signed_transaction_attempts(id INTEGER PRIMARY KEY);
            ''')

    def test_backup_captures_wal_data_and_is_private_and_standalone(self):
        with closing(sqlite3.connect(self.src)) as db:
            db.execute('INSERT INTO requests VALUES (?,?)', ('claim_b', 'paused'))
            db.commit()
            report = capture.capture(self.src, self.target)
        self.assertEqual(report['status'], 'CAPTURED')
        self.assertEqual(report['requests_total'], 2)
        self.assertEqual(self.target.stat().st_mode & 0o777, 0o600)
        self.assertFalse((self.dest_dir / 'before.sqlite-wal').exists())
        with closing(sqlite3.connect(self.target)) as copy:
            self.assertEqual(copy.execute('SELECT count(*) FROM requests').fetchone()[0], 2)
        self.assertEqual(capture.digest(self.target), report['sha256'])
        with self.assertRaisesRegex(capture.CaptureError, 'already exists'):
            capture.capture(self.src, self.target)

    def test_existing_destination_rejected_unchanged(self):
        self.target.write_text('leave me alone')
        with self.assertRaisesRegex(capture.CaptureError, 'already exists'):
            capture.capture(self.src, self.target)
        self.assertEqual(self.target.read_text(), 'leave me alone')

    def test_group_readable_directory_rejected(self):
        self.dest_dir.chmod(0o750)
        with self.assertRaisesRegex(capture.CaptureError, 'inaccessible'):
            capture.capture(self.src, self.target)
        self.assertFalse(self.target.exists())

    def test_symlink_source_rejected(self):
        alias = self.src_dir / 'alias.db'
        alias.symlink_to(self.src)
        with self.assertRaisesRegex(capture.CaptureError, 'regular SQLite'):
            capture.capture(alias, self.target)

    def test_invalid_faucet_schema_no_published_copy(self):
        with closing(sqlite3.connect(self.src)) as db:
            db.execute('DROP TABLE signed_transaction_attempts')
            db.commit()
        with self.assertRaisesRegex(capture.CaptureError, 'required Faucet journal'):
            capture.capture(self.src, self.target)
        self.assertFalse(self.target.exists())
        self.assertEqual(list(self.dest_dir.iterdir()), [])

    def test_online_backup_does_not_change_live_sqlite(self):
        before = self.src.stat().st_size
        capture.capture(self.src, self.target)
        self.assertEqual(self.src.stat().st_size, before)
        with closing(sqlite3.connect(self.src)) as db:
            self.assertEqual(db.execute('SELECT status FROM requests WHERE id="claim_a"').fetchone()[0], 'confirmed')

    def test_execution_confirmation_required(self):
        with mock.patch.object(capture, 'LIVE_DB', self.src):
            with mock.patch.object(capture.os, 'geteuid', return_value=0):
                # Caller may be nonroot in DEV; mock only checks CLI gating.
                with mock.patch.object(capture, 'private_directory'):
                    from contextlib import redirect_stdout
                    from io import StringIO
                    sink = StringIO()
                    with redirect_stdout(sink):
                        result = capture.main(['--output', str(self.target), '--execute'])
        self.assertEqual(result, 1)
        self.assertIn('explicit capture confirmation missing', sink.getvalue())
        self.assertFalse(self.target.exists())


if __name__ == '__main__':
    unittest.main()

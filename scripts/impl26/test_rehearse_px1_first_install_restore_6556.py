"""6556: real isolated restore on disposable SQLite fixtures, no live database."""
from contextlib import closing, redirect_stdout
import io
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest import mock
from scripts.impl26 import rehearse_px1_first_install_restore_6556 as app


class OfflineRestoreTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.base = Path(self.tmp.name)
        self.migrations = self.base/'migrations'
        self.migrations.mkdir()
        (self.migrations/'001_base.sql').write_text('--fixture')
        self.source = self.base/'snapshot.db'
        with closing(sqlite3.connect(self.source)) as db:
            db.executescript('''
                PRAGMA foreign_keys=ON;
                CREATE TABLE requests (id TEXT PRIMARY KEY);
                CREATE TABLE transactions (id TEXT PRIMARY KEY, ref TEXT REFERENCES requests(id));
                CREATE TABLE schema_migrations (name TEXT PRIMARY KEY);
                INSERT INTO requests VALUES ('DO-NOT-EXPOSE-CLAIM-1234');
                INSERT INTO transactions VALUES ('tx-1','DO-NOT-EXPOSE-CLAIM-1234');
                INSERT INTO schema_migrations VALUES ('001_base.sql');
            ''')
            db.commit()
        self.source.chmod(0o600)
        self.scratch = self.base/'scratch'
        self.scratch.mkdir()

    def test_isolated_copy_write_rollback_integrity_and_cleanup(self):
        before = app.hash_file(self.source)
        result = app.rehearse(self.source, self.migrations, self.scratch)
        self.assertEqual(result['status'], 'PASS')
        self.assertTrue(result['restored_clone_removed'])
        self.assertEqual(app.hash_file(self.source), before)
        self.assertEqual(list(self.scratch.iterdir()), [])
        self.assertNotIn('DO-NOT-EXPOSE', str(result))

    def test_plan_never_accesses_input(self):
        output = io.StringIO()
        with mock.patch.object(app, 'rehearse', side_effect=AssertionError('unexpected restore')):
            with redirect_stdout(output):
                self.assertEqual(app.main(['--plan', '--offline-snapshot', '/private/missing.db']), 0)
        self.assertIn('PLAN_ONLY', output.getvalue())

    def test_execution_requires_confirmation(self):
        output = io.StringIO()
        with redirect_stdout(output):
            self.assertEqual(app.main(['--execute', '--offline-snapshot', str(self.source)]), 1)
        self.assertIn('FAIL', output.getvalue())

    def test_symlink_rejected(self):
        link = self.base/'fake.db'
        link.symlink_to(self.source)
        with self.assertRaises(Exception):
            app.rehearse(link, self.migrations, self.scratch)

    def test_hardlinked_snapshot_rejected(self):
        link = self.base/'hardlinked.db'
        link.hardlink_to(self.source)
        with self.assertRaises(app.RestoreError):
            app.rehearse(self.source, self.migrations, self.scratch)

    def test_group_readable_rejected(self):
        self.source.chmod(0o640)
        with self.assertRaises(Exception):
            app.rehearse(self.source, self.migrations, self.scratch)

    def test_missing_table_rejected(self):
        with closing(sqlite3.connect(self.source)) as db:
            db.execute('DROP TABLE transactions')
            db.commit()
        with self.assertRaises(Exception):
            app.rehearse(self.source, self.migrations, self.scratch)

    def test_invalid_fk_rejected(self):
        with closing(sqlite3.connect(self.source)) as db:
            db.execute('PRAGMA foreign_keys=OFF')
            db.execute("UPDATE transactions SET ref='missing'")
            db.commit()
        with self.assertRaises(Exception):
            app.rehearse(self.source, self.migrations, self.scratch)

    def test_sidecar_rejected(self):
        (self.base/'snapshot.db-wal').write_bytes(b'not safe')
        with self.assertRaises(Exception):
            app.rehearse(self.source, self.migrations, self.scratch)

    def test_exception_fails_closed_without_leaking_path(self):
        output = io.StringIO()
        with redirect_stdout(output):
            self.assertEqual(app.main(['--execute', '--confirm', app.CONFIRM,
                '--offline-snapshot', str(self.base/'missing.db'), '--migration-dir', str(self.migrations)]), 1)
        self.assertNotIn(str(self.base), output.getvalue())


if __name__ == '__main__':
    unittest.main()

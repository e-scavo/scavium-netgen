"""6554 offline backup verification checks, no live database/restore."""
from contextlib import closing, redirect_stdout
import io
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest import mock
from scripts.impl26 import verify_px1_first_install_snapshot_6554 as app


class FirstInstallSnapshotTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.migrations = self.root/'migrations'
        self.migrations.mkdir()
        for name in ('001_base.sql', '002_policy.sql', '003_extra.sql'):
            (self.migrations/name).write_text('-- offline fixture')
        self.db = self.root/'faucet-snapshot.sqlite'
        with closing(sqlite3.connect(self.db)) as conn:
            conn.executescript('''
                PRAGMA foreign_keys=ON;
                CREATE TABLE requests (id TEXT PRIMARY KEY);
                CREATE TABLE transactions (id TEXT PRIMARY KEY, request_id TEXT REFERENCES requests(id));
                CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL);
                INSERT INTO requests VALUES ('PRIVATE-CLAIM-1234');
                INSERT INTO transactions VALUES ('tx-1','PRIVATE-CLAIM-1234');
                INSERT INTO schema_migrations VALUES ('001_base.sql','2026-01-01T00:00:00Z');
                INSERT INTO schema_migrations VALUES ('002_policy.sql','2026-01-02T00:00:00Z');
            ''')
            conn.commit()
        self.db.chmod(0o600)

    def test_existing_offline_backup_pass(self):
        result = app.verify(self.db, self.migrations)
        self.assertEqual(result['status'], 'PASS')
        self.assertFalse(result['restoration_executed'])
        self.assertFalse(result['matches_latest_repo_migration_inventory'])
        self.assertNotIn('PRIVATE-CLAIM', str(result))

    def test_current_schema_prefix_pass(self):
        with closing(sqlite3.connect(self.db)) as conn:
            conn.execute("INSERT INTO schema_migrations VALUES ('003_extra.sql','2026-01-03T00:00:00Z')")
            conn.commit()
        self.assertTrue(app.verify(self.db, self.migrations)['matches_latest_repo_migration_inventory'])

    def test_unknown_migration_rejected(self):
        with closing(sqlite3.connect(self.db)) as conn:
            conn.execute("INSERT INTO schema_migrations VALUES ('999_unknown.sql','2026-01-03T00:00:00Z')")
            conn.commit()
        with self.assertRaises(app.SnapshotError):
            app.verify(self.db, self.migrations)

    def test_symlink_rejected(self):
        alias = self.root/'alias.db'
        alias.symlink_to(self.db)
        with self.assertRaises(app.SnapshotError):
            app.verify(alias, self.migrations)

    def test_world_readable_rejected(self):
        self.db.chmod(0o644)
        with self.assertRaises(app.SnapshotError):
            app.verify(self.db, self.migrations)

    def test_wal_sidecar_rejected(self):
        (self.root/'faucet-snapshot.sqlite-wal').write_bytes(b'danger')
        with self.assertRaises(app.SnapshotError):
            app.verify(self.db, self.migrations)

    def test_not_sqlite_rejected(self):
        self.db.write_bytes(b'Not a SQLite database')
        with self.assertRaises(app.SnapshotError):
            app.verify(self.db, self.migrations)

    def test_missing_table_rejected(self):
        with closing(sqlite3.connect(self.db)) as conn:
            conn.execute('DROP TABLE transactions')
            conn.commit()
        with self.assertRaises(app.SnapshotError):
            app.verify(self.db, self.migrations)

    def test_broken_foreign_key_rejected(self):
        with closing(sqlite3.connect(self.db)) as conn:
            conn.execute('PRAGMA foreign_keys=OFF')
            conn.execute("UPDATE transactions SET request_id='missing'")
            conn.commit()
        with self.assertRaises(app.SnapshotError):
            app.verify(self.db, self.migrations)

    def test_active_dir_rejected(self):
        with mock.patch.object(app, 'ACTIVE_DIR', self.root):
            with self.assertRaises(app.SnapshotError):
                app.verify(self.db, self.migrations)

    def test_cli_fails_closed_without_raw_path(self):
        buf = io.StringIO()
        with redirect_stdout(buf):
            rc = app.main(['--offline-snapshot', str(self.root/'does-not-exist.db'),
                           '--migration-dir', str(self.migrations)])
        self.assertEqual(rc, 1)
        self.assertNotIn(str(self.root), buf.getvalue())


if __name__ == '__main__':
    unittest.main()

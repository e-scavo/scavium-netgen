#!/usr/bin/env python3
import importlib.util
from contextlib import closing
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest import mock

p = Path(__file__).with_name('inspect_px1_legacy_source_6544.py')
spec = importlib.util.spec_from_file_location('legacy6544', p)
legacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(legacy)


class LegacySource6544(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.migs = self.root / 'migrations'
        self.migs.mkdir()
        for n in ('001_base.sql', '002_second.sql', '003_third.sql'):
            (self.migs / n).write_text('-- fixture')
        self.db = self.root / 'old.sqlite'
        with closing(sqlite3.connect(self.db)) as c:
            c.executescript('CREATE TABLE requests(id TEXT); CREATE TABLE transactions(id TEXT);'
                            'CREATE TABLE schema_migrations(name TEXT PRIMARY KEY, applied_at TEXT);'
                            "INSERT INTO requests VALUES ('secret-id');"
                            "INSERT INTO schema_migrations VALUES('001_base.sql','date');")
            c.commit()
        self.db.chmod(0o600)

    def test_old_source_is_candidate_not_proof(self):
        report = legacy.inspect(self.db, self.migs)
        self.assertEqual(report['status'], 'CANDIDATE_REQUIRES_PROVENANCE')
        self.assertEqual(report['migration_markers'], 1)
        self.assertEqual(report['rows']['requests'], 1)
        self.assertNotIn('secret-id', str(report))

    def test_current_schema_not_legacy(self):
        with closing(sqlite3.connect(self.db)) as c:
            c.execute("INSERT INTO schema_migrations VALUES('002_second.sql','date')")
            c.execute("INSERT INTO schema_migrations VALUES('003_third.sql','date')")
            c.commit()
        self.assertEqual(legacy.inspect(self.db, self.migs)['status'], 'CURRENT_SCHEMA_NOT_LEGACY')

    def test_gap_markers_rejected(self):
        with closing(sqlite3.connect(self.db)) as c:
            c.execute("INSERT INTO schema_migrations VALUES('003_third.sql','date')")
            c.commit()
        with self.assertRaisesRegex(legacy.SourceError, 'prefix'):
            legacy.inspect(self.db, self.migs)

    def test_unknown_markers_rejected(self):
        with closing(sqlite3.connect(self.db)) as c:
            c.execute("INSERT INTO schema_migrations VALUES('999_unknown.sql','date')")
            c.commit()
        with self.assertRaises(legacy.SourceError):
            legacy.inspect(self.db, self.migs)

    def test_wal_sidecar_rejected(self):
        (self.db.with_name(self.db.name + '-wal')).write_text('sample')
        with self.assertRaisesRegex(legacy.SourceError, 'WAL'):
            legacy.inspect(self.db, self.migs)

    def test_symlink_refused(self):
        link = self.root / 'link.sqlite'
        link.symlink_to(self.db)
        with self.assertRaises(legacy.SourceError):
            legacy.inspect(link, self.migs)

    def test_not_faucet_rejected(self):
        with closing(sqlite3.connect(self.db)) as c:
            c.execute('DROP TABLE transactions')
            c.commit()
        with self.assertRaisesRegex(legacy.SourceError, 'Faucet'):
            legacy.inspect(self.db, self.migs)

    def test_world_readable_candidate_rejected(self):
        self.db.chmod(0o644)
        with self.assertRaisesRegex(legacy.SourceError, 'private'):
            legacy.inspect(self.db, self.migs)

    def test_live_dir_refused_before_open(self):
        with mock.patch.object(legacy, 'ACTIVE_DIR', self.root):
            with self.assertRaisesRegex(legacy.SourceError, 'live Faucet'):
                legacy.inspect(self.db, self.migs)

    def test_missing_source_rejected(self):
        with self.assertRaises(legacy.SourceError):
            legacy.inspect(self.root/'none.sqlite', self.migs)


if __name__ == '__main__':
    unittest.main()

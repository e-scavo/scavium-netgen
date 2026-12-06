"""Offline PX1 acceptance wrapper tests; fake maintenance CLI performs no SQL."""
import importlib.util
import json
import sqlite3
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

source_file = Path(__file__).with_name('accept-impl26-px1-legacy-upgrade-6491.py')
spec = importlib.util.spec_from_file_location('px1_6491', source_file)
px1 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(px1)


class PX1CopyAcceptance(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.db = self.root / 'offline-old.sqlite'
        con = sqlite3.connect(self.db)
        try:
            con.execute('CREATE TABLE legacy_marker (id INTEGER PRIMARY KEY, label TEXT)')
            con.execute("INSERT INTO legacy_marker VALUES (1, 'old database content')")
            con.commit()
        finally:
            con.close()
        self.original = self.db.read_bytes()
        self.binary = self.root / 'rehearsal'
        self.binary.write_text('#!/bin/sh\nexit 0\n')
        self.binary.chmod(0o700)
        self.output = self.root / 'new-proof'
        self.argv = ['--database', str(self.db), '--output-dir', str(self.output),
                     '--binary', str(self.binary), '--expect-before-migrations', '68']

    def test_plan_inspects_but_never_mutates_database_or_output(self):
        calls = []
        def cli(binary, *args):
            calls.append(args)
            return json.dumps({'status': 'passed', 'before_migrations': 68})
        with patch.object(px1, 'call', side_effect=cli):
            report = px1.accept(self.argv)
        self.assertEqual(report['status'], 'PASS')
        self.assertEqual(report['mode'], 'inspect-only')
        self.assertEqual(len(calls), 1)
        self.assertIn('--inspect-only', calls[0])
        self.assertFalse(self.output.exists())
        self.assertEqual(self.db.read_bytes(), self.original)

    def test_execute_verifies_restore_and_source_unchanged(self):
        calls = []
        def cli(binary, *args):
            calls.append(args)
            if '--inspect-only' in args:
                return json.dumps({'status': 'passed', 'before_migrations': 68})
            if '--output-dir' in args:
                self.output.mkdir()
                (self.output / 'report.json').write_text(json.dumps({
                    'status':'passed', 'before_migrations':68,
                    'required_before_migrations':68, 'after_migrations':111,
                    'backup_sha256':'a'*64, 'restore_sha256':'a'*64}))
            return ''
        with patch.object(px1, 'call', side_effect=cli), \
             patch.object(px1, 'verify_record_identity6531') as identity:
            report = px1.accept(self.argv + ['--execute'])
        identity.assert_called_once_with(self.output, 68)
        self.assertEqual(report['immutable_record_identity'], 'PASS')
        self.assertEqual(report['mode'], 'copy-upgrade-restore')
        self.assertTrue(report['source_unchanged'])
        self.assertEqual(len(calls), 3)
        self.assertIn('--verify-bundle', calls[2])
        self.assertEqual(self.db.read_bytes(), self.original)

    def test_bad_prefix_and_corrupt_restore_fail(self):
        with patch.object(px1, 'call', return_value=json.dumps({'status':'passed', 'before_migrations':67})):
            with self.assertRaisesRegex(px1.Failure, 'prefix'):
                px1.accept(self.argv)
        def cli(binary, *args):
            if '--inspect-only' in args:
                return json.dumps({'status':'passed', 'before_migrations':68})
            if '--output-dir' in args:
                self.output.mkdir()
                (self.output/'report.json').write_text(json.dumps({
                    'status':'passed', 'before_migrations':68,
                    'required_before_migrations':68, 'after_migrations':111,
                    'backup_sha256':'a'*64, 'restore_sha256':'b'*64}))
            return ''
        with patch.object(px1, 'call', side_effect=cli):
            with self.assertRaisesRegex(px1.Failure, 'restore identity'):
                px1.accept(self.argv + ['--execute'])

    def test_absent_binary_or_existing_output_rejected_before_runner(self):
        self.output.mkdir()
        with patch.object(px1, 'call', side_effect=AssertionError('unexpected command')):
            with self.assertRaisesRegex(px1.Failure, 'directory must be new'):
                px1.accept(self.argv)
        self.output.rmdir()
        self.binary.unlink()
        with patch.object(px1, 'call', side_effect=AssertionError('unexpected command')):
            with self.assertRaisesRegex(px1.Failure, 'compiled'):
                px1.accept(self.argv)

    def test_rejects_wal_and_shm_sidecars_without_invoking_migrator(self):
        for suffix in ('-wal', '-shm'):
            sidecar = self.db.with_name(self.db.name + suffix)
            sidecar.write_bytes(b'partial')
            with patch.object(px1, 'call', side_effect=AssertionError('no migration allowed')):
                with self.assertRaisesRegex(px1.Failure, 'WAL/SHM'):
                    px1.accept(self.argv)
            sidecar.unlink()

    def test_rejects_corrupt_or_non_sqlite_copy_without_invoking_migrator(self):
        self.db.write_bytes(b'not a SQLite database')
        with patch.object(px1, 'call', side_effect=AssertionError('no migration allowed')):
            with self.assertRaisesRegex(px1.Failure, 'valid consistent SQLite'):
                px1.accept(self.argv)

    def test_rejects_sidecar_created_during_rehearsal(self):
        def cli(binary, *args):
            self.db.with_name(self.db.name + '-wal').write_bytes(b'late WAL')
            return json.dumps({'status': 'passed', 'before_migrations': 68})
        with patch.object(px1, 'call', side_effect=cli):
            with self.assertRaisesRegex(px1.Failure, 'WAL/SHM'):
                px1.accept(self.argv)

    def test_source_modification_detected(self):
        def cli(binary, *args):
            self.db.write_bytes(b'modified')
            return json.dumps({'status': 'passed', 'before_migrations':68})
        with patch.object(px1, 'call', side_effect=cli):
            with self.assertRaisesRegex(px1.Failure, 'source changed'):
                px1.accept(self.argv)


if __name__ == '__main__':
    unittest.main()

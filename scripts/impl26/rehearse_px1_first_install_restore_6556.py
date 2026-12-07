#!/usr/bin/env python3
"""6556: restore rehearsal of a private FIRST-INSTALL offline SQLite backup.

The input must already be a consistent, isolated backup. The rehearsal copies it
into an exclusive 0700 temporary directory, opens ONLY that clone for ordinary
SQLite reads and a rolled-back write probe, checks schema and invariants, then
removes the clone. Never opens the active Faucet database or migrates schema.
PASS does not claim that a real VPS disaster recovery or live backup succeeded.
"""
import argparse
from contextlib import closing
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import sqlite3
import stat
import sys
import tempfile

CONFIRM = 'REHEARSE_OFFLINE_PX1_RESTORE_6556'
LIMIT = 2 * 1024 * 1024 * 1024


class RestoreError(Exception):
    pass


def require(value, message):
    if not value:
        raise RestoreError(message)


def load_inspector():
    path = Path(__file__).with_name('verify_px1_first_install_snapshot_6554.py')
    spec = importlib.util.spec_from_file_location('offline_snapshot6554', path)
    require(spec is not None and spec.loader is not None, '6554 snapshot inspector missing')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def hash_file(path):
    digest = hashlib.sha256()
    with open(path, 'rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            digest.update(chunk)
    return digest.hexdigest()


def safe_source(path):
    source = Path(path).absolute()
    require(source.is_absolute() and not source.is_symlink(), 'snapshot must not be a symlink')
    fd = os.open(source, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC)
    info = os.fstat(fd)
    if not (stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and
            info.st_mode & 0o077 == 0 and 100 <= info.st_size <= LIMIT):
        os.close(fd)
        raise RestoreError('snapshot type, size, mode or link count invalid')
    return fd, info


def rehearse(source, migrations=None, scratch_parent='/tmp'):
    inspector = load_inspector()
    source = Path(source).absolute()
    if migrations is None:
        migrations = inspector.MIGRATIONS
    before = inspector.verify(source, migrations)
    fd, original = safe_source(source)
    try:
        require(os.fstat(fd).st_ino == original.st_ino and
                os.fstat(fd).st_dev == original.st_dev,
                'snapshot identity changed')
        with tempfile.TemporaryDirectory(prefix='scavium-px1-restore-6556-',
                                         dir=str(scratch_parent)) as scratch:
            clone = Path(scratch) / 'restored.sqlite'
            outfd = os.open(clone, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
            digest = hashlib.sha256()
            copied = 0
            try:
                with os.fdopen(os.dup(fd), 'rb') as inp, os.fdopen(outfd, 'wb') as out:
                    outfd = -1
                    while True:
                        buf = inp.read(1024 * 1024)
                        if not buf:
                            break
                        copied += len(buf)
                        require(copied <= LIMIT, 'snapshot copy limit exceeded')
                        digest.update(buf)
                        out.write(buf)
                    out.flush()
                    os.fsync(out.fileno())
            finally:
                if outfd >= 0:
                    os.close(outfd)
            require(copied == original.st_size and digest.hexdigest() == before['sha256'],
                    'snapshot changed during isolated copy')
            require(hash_file(source) == before['sha256'],
                    'source backup changed during rehearsal')
            # This is the actual recovery of a database file to a new isolated
            # data path, not merely immutable verification of the original.
            uri = 'file:' + str(clone) + '?mode=rw'
            with closing(sqlite3.connect(uri, uri=True, timeout=3, isolation_level=None)) as conn:
                conn.execute('PRAGMA foreign_keys=ON')
                require(conn.execute('PRAGMA integrity_check').fetchall() == [('ok',)],
                        'restored clone integrity failed')
                require(conn.execute('PRAGMA foreign_key_check').fetchone() is None,
                        'restored clone foreign keys inconsistent')
                conn.execute('BEGIN IMMEDIATE')
                try:
                    conn.execute('CREATE TABLE __scavium_impl26_restore_probe_6556 (v INTEGER)')
                    conn.execute('INSERT INTO __scavium_impl26_restore_probe_6556 VALUES (1)')
                    require(conn.execute('SELECT count(*) FROM __scavium_impl26_restore_probe_6556').fetchone()[0] == 1,
                            'restored clone write probe failed')
                finally:
                    conn.execute('ROLLBACK')
                require(conn.execute('SELECT count(*) FROM sqlite_master WHERE name=?',
                                     ('__scavium_impl26_restore_probe_6556',)).fetchone()[0] == 0,
                        'rolled-back write probe left schema changes')
            after = inspector.verify(clone, migrations)
            require(before['sha256'] == digest.hexdigest() and
                    before['counts_only'] == after['counts_only'] and
                    before['migration_markers'] == after['migration_markers'],
                    'restored clone differs from source counts/migrations')
            require(hash_file(source) == before['sha256'],
                    'input snapshot mutated during rehearsal')
            return {'status': 'PASS', 'scope': 'ISOLATED_OFFLINE_RESTORE_REHEARSAL',
                    'sqlite_integrity': 'PASS', 'foreign_keys': 'PASS',
                    'schema_migrations_consistent': True, 'counts_match': True,
                    'rolled_back_write_probe': 'PASS', 'original_snapshot_unchanged': True,
                    'restored_clone_removed': True, 'live_database_accessed': False,
                    'mainnet_disaster_recovery_certified': False}
    finally:
        os.close(fd)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    mode = ap.add_mutually_exclusive_group(required=True)
    mode.add_argument('--plan', action='store_true')
    mode.add_argument('--execute', action='store_true')
    ap.add_argument('--confirm')
    ap.add_argument('--offline-snapshot')
    ap.add_argument('--migration-dir')
    args = ap.parse_args(argv)
    try:
        if args.plan:
            output = {'status': 'PASS', 'mode': 'PLAN_ONLY', 'database_opened': False,
                      'writes_only_in_transient_isolated_clone': True,
                      'execute_requires': CONFIRM}
        else:
            require(args.confirm == CONFIRM and bool(args.offline_snapshot),
                    'offline snapshot and explicit operator approval required')
            output = rehearse(args.offline_snapshot, args.migration_dir)
    except Exception:
        # Never echo SQLite paths, schema, claims or root-only data.
        output = {'status': 'FAIL', 'reason': 'isolated offline restore rehearsal rejected',
                  'production_database_modified': False}
    print(json.dumps(output, sort_keys=True, indent=2))
    return 0 if output['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

#!/usr/bin/env python3
"""6554: inspect an EXISTING, consistent offline backup from first-install Faucet.

Read-only / immutable SQLite, no database creation, backup, migration or restore.
A PASS attests backup-file integrity and marker consistency only; it is NOT
live backup/restore acceptance, nor proof that a legacy installation existed.
"""
import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import sys
from urllib.parse import quote

MIGRATIONS = Path(__file__).resolve().parents[2] / 'cmd/scavium-faucet/migrations'
ACTIVE_DIR = Path('/var/lib/scavium-faucet')
REQUIRED_TABLES = frozenset(('requests', 'transactions', 'schema_migrations'))


class SnapshotError(Exception):
    pass


def require(ok, msg):
    if not ok:
        raise SnapshotError(msg)


def sha256(path):
    h = hashlib.sha256()
    with path.open('rb') as fd:
        for chunk in iter(lambda: fd.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def verify(source, migrations=MIGRATIONS):
    path = Path(source).absolute()
    migrations = Path(migrations).absolute()
    require(path.is_file() and not path.is_symlink() and path.stat().st_size >= 100,
            'a regular nonempty offline SQLite backup is required')
    require(path.stat().st_mode & 0o077 == 0, 'backup must be private, no group/other access')
    require(ACTIVE_DIR not in path.resolve().parents and path.resolve() != ACTIVE_DIR,
            'refusing the live Faucet data directory')
    require(not any(path.with_name(path.name + s).exists() for s in ('-wal', '-shm', '-journal')),
            'backup with live journal sidecar cannot be accepted as immutable')
    require(migrations.is_dir() and not migrations.is_symlink(), 'migration inventory unavailable')
    names = sorted(p.name for p in migrations.glob('*.sql') if p.is_file() and not p.is_symlink())
    require(len(names) > 0, 'migration inventory empty')
    with path.open('rb') as fd:
        require(fd.read(16) == b'SQLite format 3\x00', 'not a SQLite database')
    before = sha256(path)
    uri = 'file:' + quote(str(path), safe='/') + '?mode=ro&immutable=1'
    try:
        with closing(sqlite3.connect(uri, uri=True, timeout=2)) as conn:
            conn.execute('PRAGMA query_only=ON')
            require(conn.execute('PRAGMA integrity_check').fetchall() == [('ok',)],
                    'SQLite integrity_check failed')
            require(conn.execute('PRAGMA foreign_key_check').fetchone() is None,
                    'foreign key inconsistency')
            tables = set(row[0] for row in conn.execute(
                'SELECT name FROM sqlite_master WHERE type=?', ('table',)))
            require(REQUIRED_TABLES.issubset(tables), 'missing first-install Faucet base tables')
            migrated = [r[0] for r in conn.execute('SELECT name FROM schema_migrations')]
            require(len(migrated) > 0 and len(migrated) == len(set(migrated)) and
                    all(isinstance(n, str) for n in migrated), 'invalid migration marker list')
            require(set(migrated) == set(names[:len(migrated)]),
                    'migration markers not a compatible schema prefix')
            # Never enumerate row contents or identifiers: only counts and marker totals.
            counts = {table: conn.execute('SELECT count(*) FROM "'+table+'"').fetchone()[0]
                      for table in ('requests', 'transactions')}
    except sqlite3.Error:
        raise SnapshotError('SQLite immutable offline read failed') from None
    require(before == sha256(path), 'backup modified during verification')
    return {
        'status': 'PASS', 'scope': 'EXISTING_OFFLINE_FIRST_INSTALL_BACKUP_INTEGRITY_ONLY',
        'sha256': before, 'integrity_check': 'PASS', 'foreign_key_check': 'PASS',
        'schema_prefix_compatible': True, 'migration_markers': len(migrated),
        'repository_migrations': len(names), 'matches_latest_repo_migration_inventory': len(migrated) == len(names),
        'counts_only': counts, 'restoration_executed': False,
        'legacy_migration_required': False, 'live_db_accessed': False,
        'limitations': 'not evidence of an actual restore, current-live snapshot, or operator provenance',
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--offline-snapshot', required=True)
    parser.add_argument('--migration-dir', default=str(MIGRATIONS))
    args = parser.parse_args(argv)
    try:
        report = verify(args.offline_snapshot, args.migration_dir)
    except Exception:
        report = {'status': 'FAIL', 'reason': 'private offline snapshot integrity verification rejected',
                  'live_db_accessed': False}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

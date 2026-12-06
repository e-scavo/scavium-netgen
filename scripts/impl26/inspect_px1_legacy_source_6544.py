#!/usr/bin/env python3
"""PX1: inspect an explicit OFFLINE SQLite candidate without migrating or leaking rows.

This never copies a database, uses no journal recovery, and refuses live Faucet
paths/WAL sidecars. It checks migration-prefix eligibility only. It cannot prove
source provenance, restore safety, or certify an actual migration rehearsal.
"""
import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import sys
from urllib.parse import quote

ACTIVE_DIR = Path('/var/lib/scavium-faucet')
REQUIRED_TABLES = ('requests', 'transactions', 'schema_migrations')


class SourceError(Exception):
    pass


def require(ok, message):
    if not ok:
        raise SourceError(message)


def sha256(path):
    h = hashlib.sha256()
    with path.open('rb') as fd:
        for chunk in iter(lambda: fd.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def inspect(path, migration_dir):
    path = Path(path).absolute()
    migration_dir = Path(migration_dir).absolute()
    require(path.is_file() and not path.is_symlink() and path.stat().st_size > 0,
            'offline source must be a nonempty regular file')
    require(not path.stat().st_mode & 0o077,
            'offline source must remain private (mode 0600)')
    require(ACTIVE_DIR not in path.resolve().parents,
            'refusing any database inside live Faucet directory')
    require(not any(path.with_name(path.name + suffix).exists() for suffix in ('-wal', '-shm')),
            'candidate has WAL/SHM sidecars; use consistent offline SQLite backup')
    require(migration_dir.is_dir() and not migration_dir.is_symlink(),
            'repository migration inventory unavailable')
    known = sorted(p.name for p in migration_dir.glob('*.sql') if p.is_file() and not p.is_symlink())
    require(len(known) >= 1, 'repository has no migration files')
    before_hash = sha256(path)
    uri = 'file:' + quote(str(path), safe='/') + '?mode=ro&immutable=1'
    try:
        with closing(sqlite3.connect(uri, uri=True, timeout=2)) as db:
            db.execute('PRAGMA query_only=ON')
            require(db.execute('PRAGMA quick_check').fetchone() == ('ok',), 'candidate SQLite quick_check failed')
            tables = set(row[0] for row in db.execute('SELECT name FROM sqlite_master WHERE type=?', ('table',)))
            require(set(REQUIRED_TABLES).issubset(tables), 'missing historical Faucet base tables')
            names = [row[0] for row in db.execute('SELECT name FROM schema_migrations')]
            require(all(isinstance(n, str) for n in names) and len(names) == len(set(names)),
                    'malformed migration markers')
            require(len(names) > 0, 'candidate has no migration markers')
            require(set(names) == set(known[:len(names)]),
                    'migration markers not a compatible historical prefix')
            count_requests = db.execute('SELECT count(*) FROM requests').fetchone()[0]
            count_transactions = db.execute('SELECT count(*) FROM transactions').fetchone()[0]
    except sqlite3.Error:
        raise SourceError('offline SQLite query invalid') from None
    require(before_hash == sha256(path), 'offline source changed during inspection')
    eligible = len(names) < len(known)
    return {'status': 'CANDIDATE_REQUIRES_PROVENANCE' if eligible else 'CURRENT_SCHEMA_NOT_LEGACY',
            'scope': 'explicit offline SQLite candidate metadata only',
            'source_sha256': before_hash, 'migration_markers': len(names),
            'repository_migrations': len(known), 'is_compatible_prefix': True,
            'rows': {'requests': count_requests, 'transactions': count_transactions},
            'limitations': ['cannot attest source date or provenance',
                            'no migration/restore rehearsal performed',
                            'no live database, backup, WAL recovery, or service operations']}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--database', required=True, help='existing, consistent, OFFLINE legacy source')
    ap.add_argument('--migration-dir', default=str(Path(__file__).resolve().parents[2] /
                                                   'cmd/scavium-faucet/migrations'))
    args = ap.parse_args(argv)
    try:
        report = inspect(args.database, args.migration_dir)
    except (OSError, SourceError, ValueError) as err:
        report = {'status': 'FAIL', 'reason': str(err) if isinstance(err, SourceError)
                  else 'cannot read candidate'}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'CANDIDATE_REQUIRES_PROVENANCE' else (
        2 if report['status'] == 'CURRENT_SCHEMA_NOT_LEGACY' else 1)


if __name__ == '__main__':
    sys.exit(main())

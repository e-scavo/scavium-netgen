#!/usr/bin/env python3
"""PX5.4: take one consistent, private SQLite online backup (no live writes).

The SQLite backup API, not cp(1), preserves committed WAL transactions.  This
is ONLY a snapshot source for human-reviewed acceptance, not failover approval.
CLI executes as root against the fixed production path, with explicit opt-in.
Never print database contents, tokens, signed payloads or rows.
"""
import argparse
from contextlib import closing
from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import stat
import sys
import tempfile
from urllib.parse import quote

LIVE_DB = Path('/var/lib/scavium-faucet/scavium-faucet.db')
CONFIRM = 'CAPTURE_PX54_6539'


class CaptureError(Exception):
    pass


def require(condition, message):
    if not condition:
        raise CaptureError(message)


def digest(path):
    sha = hashlib.sha256()
    with path.open('rb') as fd:
        for chunk in iter(lambda: fd.read(1024 * 1024), b''):
            sha.update(chunk)
    return sha.hexdigest()


def private_directory(directory, owner):
    require(directory.is_dir() and not directory.is_symlink(), 'existing non-symlink private output directory required')
    st = directory.stat()
    require(st.st_uid == owner and (st.st_mode & 0o077) == 0,
            'output directory must be owned by executor and inaccessible to group/others')


def validate_snapshot(snapshot):
    # The destination must be one immutable standalone SQLite file.
    require(not any(snapshot.with_name(snapshot.name + suffix).exists() for suffix in ('-wal', '-shm')),
            'captured copy must not have WAL/SHM files')
    uri = 'file:' + quote(str(snapshot), safe='/') + '?immutable=1&mode=ro'
    with closing(sqlite3.connect(uri, uri=True, timeout=5)) as db:
        require(db.execute('PRAGMA integrity_check').fetchone() == ('ok',),
                'captured SQLite integrity_check failed')
        names = {row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type='table'")}
        require({'requests', 'transactions', 'signed_transaction_attempts'} <= names,
                'captured SQLite is missing the required Faucet journal schema')
        return {'requests': db.execute('SELECT count(*) FROM requests').fetchone()[0]}


def capture(source, destination, *, owner=None):
    """Capture using SQLite's online backup API; caller controls root policy."""
    source, destination = Path(source).absolute(), Path(destination).absolute()
    st = source.lstat()
    require(stat.S_ISREG(st.st_mode) and st.st_size > 0, 'source must be an existing regular SQLite file')
    require(destination != source and source.parent != destination.parent,
            'snapshot must not be written beside the live database')
    require(destination.suffix == '.sqlite', 'snapshot filename must end in .sqlite')
    private_directory(destination.parent, os.geteuid() if owner is None else owner)
    require(not destination.exists() and not destination.is_symlink(), 'snapshot path already exists')
    # Private mkstemp makes a destination invisible until verification succeeds.
    fd, temporary = tempfile.mkstemp(prefix='.px54-backup-', suffix='.sqlite', dir=destination.parent)
    os.close(fd)
    temporary = Path(temporary)
    try:
        src_uri = 'file:' + quote(str(source), safe='/') + '?mode=ro'
        with closing(sqlite3.connect(src_uri, uri=True, timeout=15)) as src:
            src.execute('PRAGMA busy_timeout=15000')
            with closing(sqlite3.connect(str(temporary), timeout=15)) as dst:
                src.backup(dst, pages=64, sleep=0.1)
        stats = validate_snapshot(temporary)
        sha = digest(temporary)
        # Never overwrite: atomic hard-link creates destination exclusively.
        try:
            os.link(temporary, destination, follow_symlinks=False)
        except FileExistsError:
            raise CaptureError('snapshot path already exists') from None
        try:
            with destination.open('rb') as fd2:
                os.fsync(fd2.fileno())
            dirfd = os.open(str(destination.parent), os.O_RDONLY | os.O_DIRECTORY)
            try:
                os.fsync(dirfd)
            finally:
                os.close(dirfd)
        except OSError:
            destination.unlink(missing_ok=True)
            raise
        return {'status': 'CAPTURED', 'scope': 'one consistent SQLite online backup only',
                'snapshot': str(destination), 'sha256': sha, 'requests_total': stats['requests'],
                'captured_at_utc': datetime.now(timezone.utc).isoformat(),
                'limitations': ['no failover/restart/sender/RPC verification performed',
                                'snapshot contains sensitive Faucet data: keep private',
                                'pending and paused claims still require independent review']}
    finally:
        temporary.unlink(missing_ok=True)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--output', type=Path, required=True, help='NEW private .sqlite path in existing root-only directory')
    mode = ap.add_mutually_exclusive_group(required=True)
    mode.add_argument('--plan', action='store_true', help='check prerequisites only; no snapshot')
    mode.add_argument('--execute', action='store_true', help='take backup; requires explicit confirmation')
    ap.add_argument('--confirm', default='', help='required only for execution')
    args = ap.parse_args(argv)
    try:
        require(os.geteuid() == 0, 'production backup capture must run as root')
        target = args.output.absolute()
        require(target.suffix == '.sqlite', 'snapshot filename must end in .sqlite')
        private_directory(target.parent, 0)
        require(not target.exists() and not target.is_symlink(), 'snapshot path already exists')
        st = LIVE_DB.lstat()
        require(stat.S_ISREG(st.st_mode) and st.st_size > 0, 'live SQLite file missing or not regular')
        require(target.parent.resolve() != LIVE_DB.parent.resolve(), 'never place snapshot beside live DB')
        if args.plan:
            report = {'status': 'PASS', 'mode': 'PLAN_ONLY', 'scope': 'read-only SQLite online backup prerequisites',
                      'output_path_available': True, 'production_database_present': True}
        else:
            require(args.confirm == CONFIRM, 'explicit capture confirmation missing')
            report = capture(LIVE_DB, target, owner=0)
    except (CaptureError, OSError, sqlite3.Error) as exc:
        report = {'status': 'FAIL', 'reason': str(exc)}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] in ('PASS', 'CAPTURED') else 1


if __name__ == '__main__':
    sys.exit(main())

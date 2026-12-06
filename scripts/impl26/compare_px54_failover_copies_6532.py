#!/usr/bin/env python3
"""PX5.4: compare durable faucet state across two OFFLINE SQLite snapshots.

This never restarts a service, executes RPC, sends transactions or opens a
production database. Operator supplies independently obtained consistent
before/after SQLite copies. A PASS only shows unchanged tracked rows; it does
NOT prove the RPC sender did not broadcast, nor verify a real failover.
"""
import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import struct
import sys
from urllib.parse import quote

TABLES = ('requests', 'transactions', 'signed_transaction_attempts',
          'broadcast_inflight', 'reconciliation_fence')
REQUIRED = ('requests', 'transactions', 'signed_transaction_attempts')
ACTIVE = Path('/var/lib/scavium-faucet/scavium-faucet.db')


class Difference(Exception):
    pass


def require(value, message):
    if not value:
        raise Difference(message)


def open_copy(path):
    require(path.is_file() and not path.is_symlink() and path.stat().st_size > 0,
            'must use a nonempty regular SQLite COPY')
    require(path.resolve() != ACTIVE and path.parent.resolve() != ACTIVE.parent,
            'refusing the live service directory')
    require(not any(path.with_name(path.name + suffix).exists() for suffix in ('-wal', '-shm')),
            'offline source has WAL/SHM sidecars')
    uri = 'file:' + quote(str(path), safe='/') + '?immutable=1&mode=ro'
    db = sqlite3.connect(uri, uri=True, timeout=2)
    try:
        db.execute('PRAGMA query_only=ON')
        require(db.execute('PRAGMA quick_check').fetchone() == ('ok',), 'SQLite quick_check failed')
        return db
    except BaseException:
        db.close()
        raise


def update_digest(hasher, value):
    if value is None:
        tag, raw = b'N', b''
    elif isinstance(value, bytes):
        tag, raw = b'B', value
    elif isinstance(value, str):
        tag, raw = b'T', value.encode('utf-8')
    elif isinstance(value, int):
        tag, raw = b'I', str(value).encode('ascii')
    elif isinstance(value, float):
        tag, raw = b'F', repr(value).encode('ascii')
    else:
        raise Difference('unexpected SQLite value')
    hasher.update(tag)
    hasher.update(struct.pack('>Q', len(raw)))
    hasher.update(raw)


def snapshot(path, expected_claim):
    result = {}
    with closing(open_copy(path)) as db:
        tables = {row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type='table'")}
        require(all(name in tables for name in REQUIRED), 'required durable journal table missing')
        if expected_claim:
            count = db.execute('SELECT count(*) FROM requests WHERE id=?', (expected_claim,)).fetchone()[0]
            require(count == 1, 'pinned historical claim absent or duplicated')
        for name in TABLES:
            if name not in tables:
                result[name] = None
                continue
            columns = tuple(row[1] for row in db.execute('PRAGMA table_info("' + name + '")'))
            require(columns, 'tracked durable table has no columns')
            h = hashlib.sha256()
            for col in columns:
                update_digest(h, col)
            count = 0
            # Deterministic ordering by all values is undesirable for BLOBs;
            # instead hash rows individually, sort fixed-size digests.
            entries = []
            for row in db.execute('SELECT * FROM "' + name + '"'):
                rh = hashlib.sha256()
                for value in row:
                    update_digest(rh, value)
                entries.append(rh.digest())
                count += 1
            for value in sorted(entries):
                h.update(value)
            result[name] = {'count': count, 'columns': columns, 'digest': h.hexdigest()}
    return result


def compare(before, after, claim_id=None):
    first = Path(before).absolute()
    second = Path(after).absolute()
    require(first != second and first.resolve() != second.resolve(),
            'independent before and after snapshot files required')
    one = snapshot(first, claim_id)
    two = snapshot(second, claim_id)
    differing = [name for name in TABLES if one[name] != two[name]]
    return {'status': 'PASS' if not differing else 'REVIEW_REQUIRED',
            'scope': 'two offline SQLite copies; strict durable-state comparison',
            'tracked_tables': list(TABLES),
            'different_tables': differing,
            'limitations': ['cannot establish snapshots were captured before and after a real failover',
                            'unchanged SQLite does not prove no RPC broadcast',
                            'requires independently observed chain/receipt and service health']}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--before', required=True)
    ap.add_argument('--after', required=True)
    ap.add_argument('--expected-claim-id', default='')
    args = ap.parse_args(argv)
    try:
        report = compare(args.before, args.after, args.expected_claim_id or None)
    except (Difference, sqlite3.Error, OSError, UnicodeError, ValueError) as err:
        report = {'status': 'FAIL', 'reason': str(err)}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

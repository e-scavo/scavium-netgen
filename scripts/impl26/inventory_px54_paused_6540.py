#!/usr/bin/env python3
"""PX5.4: create an exclusive private paused-claims review register from OFFLINE SQLite.

Only claim IDs and their existing status are copied to a new 0600 JSON file.
Nothing is changed in SQLite. This is a human-review queue, NOT authorization
for an automatic unpause, failover or RPC retry. Stdout has aggregate counts.
"""
import argparse
from contextlib import closing
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import sqlite3
import sys
import tempfile

p = Path(__file__).with_name('compare_px54_failover_copies_6532.py')
spec = importlib.util.spec_from_file_location('compare_px54_6540', p)
compare = importlib.util.module_from_spec(spec)
spec.loader.exec_module(compare)


def file_sha(path):
    sha = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            sha.update(chunk)
    return sha.hexdigest()


def scan(snapshot):
    source = Path(snapshot).absolute()
    # Reject production paths and links before reading even a byte.
    compare.require(source.resolve() != compare.ACTIVE and source.parent.resolve() != compare.ACTIVE.parent,
                    'refusing the live service directory')
    with closing(compare.open_copy(source)) as db:
        before = file_sha(source)
        fields = {r[1] for r in db.execute('PRAGMA table_info(requests)')}
        compare.require({'id', 'status'} <= fields, 'expected claim identity or status missing')
        rows = db.execute("SELECT id, status FROM requests WHERE status = 'paused' ORDER BY id").fetchall()
        compare.require(all(isinstance(id_, str) and id_ and status == 'paused' for id_, status in rows),
                        'paused claim identity invalid')
        total = db.execute('SELECT COUNT(*) FROM requests').fetchone()[0]
    after = file_sha(source)
    compare.require(before == after, 'offline snapshot changed during paused inventory')
    return {'scope': 'private read-only paused claim review', 'snapshot_sha256': before,
            'total_claims': total, 'paused_count': len(rows),
            'items': [{'claim_id': id_, 'status': status, 'review': 'PENDING_HUMAN_DECISION'} for id_, status in rows],
            'limitations': ['a paused claim is never assumed confirmed or failed',
                            'no automatic state changes or failover authorization']}


def save(report, path):
    target = Path(path).absolute()
    compare.require(target.parent.is_dir() and not target.parent.is_symlink() and
                    target.parent.stat().st_mode & 0o077 == 0,
                    'existing private output directory required')
    compare.require(not target.exists() and not target.is_symlink(), 'review report must be new')
    fd, stage = tempfile.mkstemp(prefix='.px54-paused-', dir=target.parent)
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, 'w', encoding='utf-8') as stream:
            json.dump(report, stream, indent=2, sort_keys=True)
            stream.write('\n')
            stream.flush()
            os.fsync(stream.fileno())
        os.link(stage, target)
    finally:
        os.unlink(stage)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--database', type=Path, required=True, help='offline immutable SQLite backup, never live DB')
    ap.add_argument('--output', type=Path, required=True, help='new private JSON report for root/operator review')
    opts = ap.parse_args(argv)
    try:
        report = scan(opts.database)
        save(report, opts.output)
        public = {'status': 'REVIEW_REQUIRED' if report['paused_count'] else 'PASS',
                  'scope': report['scope'], 'total_claims': report['total_claims'],
                  'paused_count': report['paused_count'], 'private_register_created': True,
                  'snapshot_sha256': report['snapshot_sha256']}
    except (compare.Difference, OSError, sqlite3.Error, ValueError) as err:
        public = {'status': 'FAIL', 'reason': str(err)}
    print(json.dumps(public, indent=2, sort_keys=True))
    # REVIEW_REQUIRED is not a tooling failure, but must not look like a PASS.
    return 0 if public['status'] == 'PASS' else 2 if public['status'] == 'REVIEW_REQUIRED' else 1


if __name__ == '__main__':
    sys.exit(main())

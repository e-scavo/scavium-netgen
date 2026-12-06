#!/usr/bin/env python3
"""PX5.4 failover safety preflight against ONE offline, consistent SQLite copy.

A quiet snapshot is a necessary, not sufficient, condition for a supervised
failover. This script never opens the running DB, performs RPC or mutates data.
It deliberately treats paused claims as requiring human review, not as paid.
"""
import argparse
from contextlib import closing
import importlib.util
import json
from pathlib import Path
import sqlite3
import sys

BASE = Path(__file__).with_name('compare_px54_failover_copies_6532.py')
spec = importlib.util.spec_from_file_location('compare_px54_6532', BASE)
compare = importlib.util.module_from_spec(spec)
spec.loader.exec_module(compare)

REQUIRED = {
    'requests': ('id', 'status'),
    'signed_transaction_attempts': ('claim_id', 'resolved_at'),
    'broadcast_inflight': ('id', 'claim_id'),
    'reconciliation_fence': ('id', 'owner', 'expires_at'),
}
TERMINAL = frozenset(('confirmed', 'failed', 'rejected'))
# Paused claims remain unresolved business decisions; no implied transfer.
PAUSED = 'paused'


def assess(path, expected_claim=None):
    source = Path(path).absolute()
    result = {'status': 'REVIEW_REQUIRED', 'scope': 'one offline SQLite copy; no live failover'}
    with closing(compare.open_copy(source)) as db:
        for table, needed in REQUIRED.items():
            cols = {row[1] for row in db.execute('PRAGMA table_info("' + table + '")')}
            compare.require(all(col in cols for col in needed),
                            'failover safety schema or required column missing: ' + table)
        if expected_claim is not None:
            compare.require(db.execute('SELECT COUNT(*) FROM requests WHERE id=?',
                                       (expected_claim,)).fetchone()[0] == 1,
                            'historical claim not present')
        rows = db.execute('SELECT status, COUNT(*) FROM requests GROUP BY status').fetchall()
        unresolved_count = sum(count for status, count in rows if status not in TERMINAL and status != PAUSED)
        paused_count = sum(count for status, count in rows if status == PAUSED)
        unsigned_count = db.execute('SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL').fetchone()[0]
        inflight_count = db.execute('SELECT COUNT(*) FROM broadcast_inflight').fetchone()[0]
        fence = db.execute('SELECT owner, expires_at FROM reconciliation_fence WHERE id=1').fetchall()
        compare.require(len(fence) == 1, 'reconciliation fence singleton missing')
        owner, expiry = fence[0]
        # The released lease has both empty owner and the epoch expiry. This
        # does not infer a lease has expired from a stale snapshot clock.
        idle_fence = owner == '' and expiry == '1970-01-01T00:00:00Z'
        risks = {
            'unresolved_claims': unresolved_count,
            'paused_claims_require_review': paused_count,
            'unresolved_signed_attempts': unsigned_count,
            'broadcast_inflight': inflight_count,
            'reconciliation_fence_released': idle_fence,
        }
        result['checks'] = risks
        result['status'] = 'PASS' if not (unresolved_count or paused_count or unsigned_count
                                        or inflight_count or not idle_fence) else 'REVIEW_REQUIRED'
    result['limitations'] = [
        'requires a fresh independently captured SQLite backup from a quiescent window',
        'PASS is not authorization to restart or fail over the sender',
        'cannot prove there was no RPC broadcast or chain transaction',
        'paused claims require explicit human review before failover',
    ]
    return result


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--database', required=True)
    parser.add_argument('--expected-claim-id')
    args = parser.parse_args(argv)
    try:
        report = assess(args.database, args.expected_claim_id)
    except (compare.Difference, sqlite3.Error, OSError, UnicodeError, ValueError) as err:
        report = {'status': 'FAIL', 'reason': str(err)}
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

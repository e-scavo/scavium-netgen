#!/usr/bin/env python3
"""Read-only PX5.4 per-claim triage from a consistent, offline SQLite snapshot.
No network calls, SQL writes, credentials, recipient addresses or signed payloads.
A report is NOT an authorization to unpause, retry, pay, or fail over.
"""
import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import sys
from urllib.parse import quote

ACTIVE = Path('/var/lib/scavium-faucet/scavium-faucet.db')
CLAIMS = (
    'claim_2d8e9d6bf2ab8e82844cd85625349dff',
    'claim_69294b98a7c5be57ddd06eae23e2011f',
)


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def report(path, expected_sha):
    p = Path(path).absolute()
    if not p.is_file() or p.is_symlink() or p.stat().st_size == 0:
        raise ValueError('expected an existing, non-symlink, non-empty snapshot')
    if p.resolve() == ACTIVE or p.parent.resolve() == ACTIVE.parent:
        raise ValueError('refusing the live service DB or its directory')
    if any(p.with_name(p.name + suffix).exists() for suffix in ('-wal', '-shm')):
        raise ValueError('offline snapshot must not have WAL/SHM sidecars')
    first_hash = digest(p)
    if first_hash != expected_sha.lower():
        raise ValueError('snapshot checksum differs from the accepted PX5.4 capture')
    uri = 'file:' + quote(str(p), safe='/') + '?immutable=1&mode=ro'
    with closing(sqlite3.connect(uri, uri=True, timeout=3)) as db:
        db.execute('PRAGMA query_only=ON')
        if db.execute('PRAGMA quick_check').fetchone() != ('ok',):
            raise ValueError('SQLite quick_check failed')
        tables = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table'")}
        required = ('requests', 'transactions', 'signed_transaction_attempts',
                    'operator_sending_quarantine_6488_16',
                    'reconciliation_observations', 'reconciliation_reviews',
                    'reconciliation_confirmations')
        if any(t not in tables for t in required):
            raise ValueError('expected historical review tables not present')
        items = []
        for claim in CLAIMS:
            request = db.execute('SELECT status, updated_at, reason FROM requests WHERE id=?', (claim,)).fetchall()
            if len(request) != 1 or request[0][0] != 'paused':
                raise ValueError('claim absent or no longer paused in accepted snapshot: ' + claim)
            status, updated, reason = request[0]
            quarantines = db.execute('SELECT decision, decided_at FROM operator_sending_quarantine_6488_16 WHERE claim_id=?', (claim,)).fetchall()
            txs = db.execute('SELECT tx_hash, status, block_number FROM transactions WHERE request_id=? ORDER BY id', (claim,)).fetchall()
            signed = db.execute('SELECT tx_hash, resolved_at FROM signed_transaction_attempts WHERE claim_id=?', (claim,)).fetchall()
            observations = db.execute('SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?', (claim,)).fetchone()[0]
            reviews = db.execute('SELECT COUNT(*) FROM reconciliation_reviews WHERE claim_id=?', (claim,)).fetchone()[0]
            confirmations = db.execute('SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?', (claim,)).fetchone()[0]
            # Never print potentially sensitive free-form reason contents.
            items.append({
                'claim_id': claim,
                'status': status,
                'last_updated_at': updated,
                'reason_present': bool(reason),
                'operator_quarantine': len(quarantines) == 1,
                'operator_quarantine_decision': quarantines[0][0] if len(quarantines) == 1 else None,
                'operator_quarantine_decided_at': quarantines[0][1] if len(quarantines) == 1 else None,
                'recorded_transactions': [{'tx_hash': tx, 'status': state, 'block_number': block} for tx, state, block in txs],
                'signed_attempts': [{'tx_hash': tx, 'resolved': resolved is not None} for tx, resolved in signed],
                'reconciliation_observations_count': observations,
                'reconciliation_reviews_count': reviews,
                'reconciliation_confirmations_count': confirmations,
                'decision': 'HUMAN_REVIEW_REQUIRED',
            })
    if digest(p) != first_hash:
        raise ValueError('snapshot changed while being inspected')
    return {'status': 'REVIEW_REQUIRED', 'scope': 'read-only offline PX5.4 individual review',
            'snapshot_sha256': first_hash, 'claims': items,
            'limitations': ['offline SQLite alone cannot prove absence of a chain payout',
                            'no changes to requests/quarantines and no failover authorized']}


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--database', required=True)
    ap.add_argument('--expected-sha256', required=True)
    args = ap.parse_args()
    try:
        print(json.dumps(report(args.database, args.expected_sha256), indent=2, sort_keys=True))
        return 2  # human review is not a PASS
    except (ValueError, sqlite3.Error, OSError) as exc:
        print(json.dumps({'status': 'FAIL', 'reason': str(exc)}, sort_keys=True))
        return 1


if __name__ == '__main__':
    sys.exit(main())

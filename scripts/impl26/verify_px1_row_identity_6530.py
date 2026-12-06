#!/usr/bin/env python3
"""PX1: independent, read-only record identity gate for SQLite rehearsal bundles.

Checks immutable business identity fields in the snapshot, migrated clone and
restore. Does not read the running service DB, print row data, run migrations,
or claim that unchanged row counts prove migration correctness. The Go
--verify-bundle gate (SHA, integrity and migrations) remains mandatory.
"""
import argparse
from contextlib import closing
import hashlib
import json
from pathlib import Path
import re
import sqlite3
import struct
import sys
from urllib.parse import quote

# Business identifiers that must survive a migration unchanged. Deliberately
# excludes status/updated_at, as migrations may legitimately backfill those.
FIELDS = {
    'requests': ('id', 'address', 'amount_wei', 'created_at'),
    'transactions': ('id', 'request_id', 'tx_hash', 'from_address', 'to_address', 'value_wei', 'created_at'),
    'signed_transaction_attempts': ('claim_id', 'tx_hash', 'signed_tx', 'nonce', 'sender_address', 'chain_id', 'prepared_at'),
    'abuse_signals': ('id', 'kind', 'address', 'claim_id', 'created_at'),
}
IDENTIFIER = {'requests': 'id', 'transactions': 'id',
              'signed_transaction_attempts': 'claim_id', 'abuse_signals': 'id'}
FILES = ('pre-upgrade.sqlite', 'upgraded.sqlite', 'restore-verified.sqlite')
# Present since the first faucet schema; a bundle with no faucet tables is not a rehearsal.
REQUIRED_ORIGINAL = ('requests', 'transactions')
HEX64 = re.compile(r'[0-9a-f]{64}\Z')


class ProofError(Exception):
    pass


def require(value, message):
    if not value:
        raise ProofError(message)


def fingerprint(path):
    h = hashlib.sha256()
    with path.open('rb') as fd:
        for chunk in iter(lambda: fd.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def safe_file(path):
    require(path.is_file() and not path.is_symlink() and path.stat().st_size > 0,
            'rehearsal artifact must be a non-empty regular file')
    require(not any(path.with_name(path.name + suffix).exists() for suffix in ('-wal', '-shm')),
            'rehearsal artifact has WAL/SHM sidecars')
    require(path.resolve() != Path('/var/lib/scavium-faucet/scavium-faucet.db'),
            'refusing the active service database')


def put_value(hash_state, value):
    if value is None:
        code, raw = b'N', b''
    elif isinstance(value, bytes):
        code, raw = b'B', value
    elif isinstance(value, str):
        code, raw = b'T', value.encode('utf-8')
    elif isinstance(value, int):
        code, raw = b'I', str(value).encode('ascii')
    elif isinstance(value, float):
        code, raw = b'F', repr(value).encode('ascii')
    else:
        raise ProofError('unsupported SQLite value type')
    hash_state.update(code)
    hash_state.update(struct.pack('>Q', len(raw)))
    hash_state.update(raw)


def inventory(db):
    report = {}
    for table, wanted in FIELDS.items():
        present = db.execute('SELECT count(*) FROM sqlite_master WHERE type=? AND name=?',
                             ('table', table)).fetchone()[0]
        if not present:
            report[table] = None
            continue
        columns = {row[1] for row in db.execute('PRAGMA table_info("' + table + '")')}
        # Old schemas can omit later metadata, but never their row identity key.
        require(IDENTIFIER[table] in columns, 'legacy identity key absent: ' + table)
        cols = tuple(name for name in wanted if name in columns)
        q = ('SELECT ' + ','.join('"' + col + '"' for col in cols) +
             ' FROM "' + table + '" ORDER BY "' + IDENTIFIER[table] + '"')
        digest = hashlib.sha256()
        count = 0
        for row in db.execute(q):
            digest.update(b'R')
            for cell in row:
                put_value(digest, cell)
            count += 1
        report[table] = {'columns': cols, 'count': count, 'digest': digest.hexdigest()}
    return report


def connection(path):
    safe_file(path)
    # No journal recovery, temp sidecars or write access, even if a copy is RW.
    uri = 'file:' + quote(str(path), safe='/') + '?mode=ro&immutable=1'
    db = sqlite3.connect(uri, uri=True, timeout=2)
    try:
        db.execute('PRAGMA query_only=ON')
        require(db.execute('PRAGMA quick_check').fetchone() == ('ok',),
                'rehearsal artifact quick_check failed')
        return db
    except BaseException:
        db.close()
        raise


def verify_bundle(bundle, required_before=None):
    bundle = Path(bundle).absolute()
    require(bundle.is_dir() and not bundle.is_symlink(), 'rehearsal directory missing or symlinked')
    report_file = bundle / 'report.json'
    safe_file(report_file)
    require(report_file.stat().st_size <= 65536, 'rehearsal report too large')
    try:
        report = json.loads(report_file.read_text(encoding='utf-8'))
    except (ValueError, UnicodeError) as err:
        raise ProofError('invalid rehearsal report') from err
    require(isinstance(report, dict) and report.get('status') == 'passed',
            'rehearsal report is not PASS')
    if required_before is not None:
        require(type(required_before) is int and required_before >= 1 and
                report.get('before_migrations') == required_before and
                report.get('required_before_migrations') == required_before,
                'historical source migration baseline differs')
    states = []
    for artifact, key in zip(FILES, ('backup_sha256', 'upgraded_sha256', 'restore_sha256')):
        path = bundle / artifact
        safe_file(path)
        expected = report.get(key)
        require(isinstance(expected, str) and HEX64.fullmatch(expected) and
                fingerprint(path) == expected, 'rehearsal artifact SHA256 mismatch')
        try:
            with closing(connection(path)) as db:
                states.append(inventory(db))
        except sqlite3.Error as err:
            raise ProofError('SQLite artifact query failed') from err
    # Iter6537: refuse a syntactically valid but unrelated SQLite bundle.
    # Both tables existed in migration 001. Other tables can be absent in an
    # authentic older migration prefix, so do not impose later schema here.
    for mandatory in REQUIRED_ORIGINAL:
        require(states[0][mandatory] is not None,
                'mandatory historical faucet table absent: ' + mandatory)
    for table in FIELDS:
        source = states[0][table]
        restored = states[2][table]
        migrated = states[1][table]
        require(source == restored, 'restored record identity differs: ' + table)
        if source is not None:
            require(migrated is not None, 'migrated table absent: ' + table)
            # Columns from the original schema must not be dropped; additions
            # are tolerated only outside the immutable identity fields.
            require(source['columns'] == migrated['columns'],
                    'immutable identity columns changed: ' + table)
            require(source['count'] == migrated['count'] and
                    source['digest'] == migrated['digest'],
                    'migrated record identity changed: ' + table)
    return {'status': 'PASS', 'scope': 'offline rehearsal record-by-record identity, read-only',
            'tables_checked': [name for name, value in states[0].items() if value is not None],
            'source_rows': {name: v['count'] for name, v in states[0].items() if v is not None},
            'limits': ['does not verify mutable status fields or functional behavior',
                       'does not prove a live rollback or historical source provenance']}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--bundle', required=True)
    ap.add_argument('--expect-before-migrations', type=int)
    args = ap.parse_args(argv)
    try:
        result = verify_bundle(args.bundle, args.expect_before_migrations)
    except (ProofError, OSError, ValueError) as exc:
        result = {'status': 'FAIL', 'reason': str(exc)}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

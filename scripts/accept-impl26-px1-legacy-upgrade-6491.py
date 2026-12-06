#!/usr/bin/env python3
"""PX1 operator rehearsal over a legacy SQLite COPY, never over the live DB.

Plan: inspect-only. Execute: snapshot/upgrade/restore only inside a new output
folder using the existing Go maintenance CLI; reverify independent proof.
Does not restart systemd, touch the live state or run a production migrator.
"""
import argparse
import hashlib
import importlib.util
import json
import sqlite3
from urllib.parse import quote
from pathlib import Path
import subprocess
import sys


class Failure(Exception):
    pass


def digest(path):
    sha = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            sha.update(chunk)
    return sha.hexdigest()


def validate_consistent_sqlite_copy(source):
    """Reject partial WAL copies and corrupt snapshots before any rehearsal.

    This is an offline *single-file* copy check, not a way to snapshot a live
    database. Operators must use SQLite .backup to create this input.
    """
    # A copied main DB with a detached WAL is not a self-contained snapshot;
    # even a zero-length sidecar means the copy provenance is ambiguous.
    if any(source.with_name(source.name + suffix).exists() for suffix in ('-wal', '-shm')):
        raise Failure('offline source includes WAL/SHM sidecars; create a consistent SQLite backup')
    try:
        # Immutable mode avoids journal recovery and any source-directory writes.
        uri = 'file:' + quote(str(source), safe='/') + '?mode=ro&immutable=1'
        connection = sqlite3.connect(uri, uri=True, timeout=1)
        try:
            row = connection.execute('PRAGMA quick_check').fetchone()
            if row != ('ok',):
                raise Failure('offline SQLite copy failed integrity quick_check')
        finally:
            connection.close()
    except (sqlite3.DatabaseError, sqlite3.OperationalError, ValueError) as exc:
        raise Failure('offline source is not a valid consistent SQLite database') from exc
    if any(source.with_name(source.name + suffix).exists() for suffix in ('-wal', '-shm')):
        raise Failure('offline source acquired WAL/SHM sidecars during validation')


def call(binary, *args):
    try:
        proc = subprocess.run([str(binary), *map(str, args)], capture_output=True,
                              text=True, timeout=300, check=False)
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        raise Failure('rehearsal executable unavailable or timed out') from exc
    if proc.returncode != 0:
        # CLI output may contain private filesystem paths. Never forward it.
        raise Failure('maintenance CLI rejected the requested rehearsal')
    return proc.stdout


def verify_record_identity6531(bundle, expected_prefix):
    """Mandatory immutable row identity proof after Go bundle verification.

    Loaded from the sibling checked-in script; no external package/network.
    """
    verifier = Path(__file__).resolve().parent / 'impl26' / 'verify_px1_row_identity_6530.py'
    spec = importlib.util.spec_from_file_location('px1_identity6530', verifier)
    if spec is None or spec.loader is None:
        raise Failure('PX1 immutable identity verifier unavailable')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    try:
        module.verify_bundle(bundle, expected_prefix)
    except (module.ProofError, OSError, ValueError):
        raise Failure('PX1 immutable row identity verification failed') from None


def accept(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--database', type=Path, required=True, help='offline legacy database COPY, not the live DB')
    ap.add_argument('--output-dir', type=Path, required=True, help='new proof directory; must not exist')
    ap.add_argument('--expect-before-migrations', type=int, required=True, help='exact historical migration prefix')
    ap.add_argument('--binary', type=Path, default=Path(__file__).resolve().parents[1] / 'bin/sqlite-upgrade-rehearsal')
    ap.add_argument('--execute', action='store_true', help='run migration and restore on disposable copies only')
    opts = ap.parse_args(argv)
    source = opts.database.absolute()
    destination = opts.output_dir.absolute()
    binary = opts.binary.absolute()
    if opts.expect_before_migrations < 1:
        raise Failure('historical migration prefix must be positive')
    if not source.is_file() or source.is_symlink() or source.stat().st_size == 0:
        raise Failure('source must be a non-empty regular offline SQLite copy')
    # Never accidentally target the live production SQLite or write next to it.
    if source == Path('/var/lib/scavium-faucet/scavium-faucet.db') or source.parent == Path('/var/lib/scavium-faucet'):
        raise Failure('use an offline SQLite COPY, never the active service database')
    if destination.exists() or destination == source or source in destination.parents:
        raise Failure('output directory must be new and outside the source file path')
    if not destination.parent.is_dir():
        raise Failure('output parent directory does not exist')
    if not binary.is_file() or not binary.stat().st_mode & 0o111:
        raise Failure('compiled sqlite-upgrade-rehearsal binary is required')
    validate_consistent_sqlite_copy(source)
    before_hash = digest(source)
    inventory_text = call(binary, '--inspect-only', '--database', source,
                          '--expect-before-migrations', opts.expect_before_migrations)
    try:
        inventory = json.loads(inventory_text)
    except (ValueError, UnicodeError) as exc:
        raise Failure('invalid legacy source inventory report') from exc
    if (not isinstance(inventory, dict) or inventory.get('status') != 'passed' or
            inventory.get('before_migrations') != opts.expect_before_migrations):
        raise Failure('legacy source migration prefix does not match the operator assertion')
    if digest(source) != before_hash:
        raise Failure('offline source changed during inspection')
    validate_consistent_sqlite_copy(source)
    if not opts.execute:
        return {'status': 'PASS', 'mode': 'inspect-only',
                'before_migrations': opts.expect_before_migrations,
                'scope': 'legacy SQLite COPY inventory; upgrade/restore not executed'}

    call(binary, '--database', source, '--output-dir', destination,
         '--expect-before-migrations', opts.expect_before_migrations)
    call(binary, '--verify-bundle', destination,
         '--expect-before-migrations', opts.expect_before_migrations)
    try:
        with (destination / 'report.json').open(encoding='utf-8') as stream:
            report = json.load(stream)
    except (OSError, ValueError, UnicodeError) as exc:
        raise Failure('missing or invalid proof report') from exc
    if (report.get('status') != 'passed' or
            report.get('required_before_migrations') != opts.expect_before_migrations or
            report.get('before_migrations') != opts.expect_before_migrations or
            type(report.get('after_migrations')) is not int or
            report['after_migrations'] < opts.expect_before_migrations or
            report.get('backup_sha256') != report.get('restore_sha256') or
            not isinstance(report.get('backup_sha256'), str) or
            len(report['backup_sha256']) != 64):
        raise Failure('rehearsal proof failed mandatory migration/restore identity checks')
    verify_record_identity6531(destination, opts.expect_before_migrations)
    if digest(source) != before_hash:
        raise Failure('offline source changed during rehearsal')
    validate_consistent_sqlite_copy(source)
    return {'status': 'PASS', 'mode': 'copy-upgrade-restore',
            'before_migrations': opts.expect_before_migrations,
            'after_migrations': report['after_migrations'],
            'source_unchanged': True, 'backup_restored_identically': True,
            'immutable_record_identity': 'PASS',
            'scope': 'offline legacy copy only; no production cutover or real rollback'}


def main(argv=None):
    try:
        result = accept(argv)
    except (Failure, OSError) as exc:
        print(json.dumps({'status': 'FAIL', 'reason': str(exc)}, sort_keys=True), file=sys.stderr)
        return 1
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == '__main__':
    sys.exit(main())

#!/usr/bin/env python3
"""One read-only PX5.4 offline gate: quiet pre/post plus durable equality.

Does not perform or authorize failover; cannot infer no broadcast without RPC
and sender-log evidence. Evidence is created once with private permissions.
"""
import argparse
import hashlib
import importlib.util
import json
import os
import sqlite3
from pathlib import Path
import sys
import tempfile


def load(name, filename):
    p = Path(__file__).with_name(filename)
    spec = importlib.util.spec_from_file_location(name, p)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


compare = load('px54compare6535', 'compare_px54_failover_copies_6532.py')
quiet = load('px54quiet6535', 'preflight_px54_quiet_6534.py')


def file_sha(path):
    h = hashlib.sha256()
    with open(path, 'rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def monotonic_released_fence(before, after):
    """Allow only the documented single fence generation to increase.

    Both snapshots must have the historical four-column schema and a released
    lease. Unexpected columns or owners are never silently ignored.
    """
    generations = []
    for path in (before, after):
        from contextlib import closing
        with closing(compare.open_copy(path)) as db:
            schema = tuple(row[1] for row in db.execute('PRAGMA table_info(reconciliation_fence)'))
            compare.require(schema == ('id', 'generation', 'owner', 'expires_at'),
                            'unexpected reconciliation fence schema')
            rows = db.execute('SELECT id, generation, owner, expires_at FROM reconciliation_fence').fetchall()
            compare.require(len(rows) == 1 and rows[0][0] == 1 and
                            type(rows[0][1]) is int and rows[0][1] >= 0 and
                            rows[0][2] == '' and rows[0][3] == '1970-01-01T00:00:00Z',
                            'fence must be a released, canonical singleton')
            generations.append(rows[0][1])
    compare.require(generations[1] > generations[0],
                    'fence generation did not increase monotonically')
    return {'status': 'MONOTONIC_RELEASED_FENCE_ONLY',
            'before_generation': generations[0], 'after_generation': generations[1]}


def run(before, after, claim_id=None, allow_fence_generation_advance=False):
    b = Path(before).absolute()
    a = Path(after).absolute()
    compare.require(b != a and b.resolve() != a.resolve(),
                    'two independent offline snapshots required')
    source_hashes = (file_sha(b), file_sha(a))
    one = quiet.assess(b, claim_id)
    two = quiet.assess(a, claim_id)
    equality = compare.compare(b, a, claim_id)
    fence_exception = None
    if (allow_fence_generation_advance and
            equality['different_tables'] == ['reconciliation_fence'] and
            one['status'] == two['status'] == 'PASS'):
        fence_exception = monotonic_released_fence(b, a)
    compare.require(source_hashes == (file_sha(b), file_sha(a)),
                    'snapshot changed during offline evidence inspection')
    eligible = (one['status'] == two['status'] == 'PASS' and
                (equality['status'] == 'PASS' or fence_exception is not None))
    return {
        'status': 'PASS' if eligible else 'REVIEW_REQUIRED',
        'explicit_fence_generation_exception': fence_exception,
        'scope': 'offline before/after durable comparison and preflight; no production writes',
        'before': {'preflight': one['status'], 'checks': one['checks'], 'sha256': source_hashes[0]},
        'after': {'preflight': two['status'], 'checks': two['checks'], 'sha256': source_hashes[1]},
        'durable_comparison': equality,
        'still_required': ['operator attestation of quiescent window and snapshot provenance',
                           'independent RPC receipt and sender-log evidence',
                           'supervised failover with prearranged backup and rollback'],
    }


def exclusive_evidence(path, report):
    target = Path(path).absolute()
    compare.require(target.parent.is_dir() and not target.exists() and not target.is_symlink(),
                    'evidence path must be new')
    fd, stage = tempfile.mkstemp(prefix='.px54-evidence-', dir=str(target.parent))
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, 'w', encoding='utf-8') as out:
            json.dump(report, out, indent=2, sort_keys=True)
            out.write('\n')
            out.flush()
            os.fsync(out.fileno())
        os.link(stage, target)
    finally:
        os.unlink(stage)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--before', required=True)
    parser.add_argument('--after', required=True)
    parser.add_argument('--expected-claim-id')
    parser.add_argument('--allow-fence-generation-advance', action='store_true',
                        help='explicitly accept only a monotonic increase of a released fence')
    parser.add_argument('--evidence-file', help='new private JSON report, never overwritten')
    args = parser.parse_args(argv)
    try:
        report = run(args.before, args.after, args.expected_claim_id,
                     args.allow_fence_generation_advance)
        if args.evidence_file:
            exclusive_evidence(args.evidence_file, report)
    except (compare.Difference, sqlite3.Error, OSError, ValueError) as err:
        report = {'status': 'FAIL', 'reason': str(err)}
    # Never echo SQLite records or snapshot file paths.
    print(json.dumps(report, indent=2, sort_keys=True))
    return 0 if report['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

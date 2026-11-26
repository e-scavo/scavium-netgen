#!/usr/bin/env python3
"""PX1.3 historical no-runtime-change witness; fail closed without two snapshots.

Snapshots must bracket the *original PhaseX.1 documentation-only change*.
A recent cumulative implementation delta is NOT a valid historical witness.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import zipfile

RUNTIME_ROOTS = ('cmd/', 'internal/', 'pkg/', 'web/', 'frontend/', 'migrations/')
RUNTIME_FILES = ('go.mod', 'go.sum', 'Makefile', 'Dockerfile')


def snapshot(path):
    result = {}
    if path.is_dir():
        for file in path.rglob('*'):
            if file.is_file():
                rel = file.relative_to(path).as_posix()
                if rel.startswith('scavium-netgen/'):
                    rel = rel[len('scavium-netgen/'):]
                if rel in result:
                    raise ValueError('duplicate path: ' + rel)
                result[rel] = hashlib.sha256(file.read_bytes()).hexdigest()
    elif path.is_file() and zipfile.is_zipfile(path):
        with zipfile.ZipFile(path) as archive:
            for item in archive.infolist():
                if item.is_dir():
                    continue
                rel = item.filename
                if rel.startswith('scavium-netgen/'):
                    rel = rel[len('scavium-netgen/'):]
                if rel.startswith('/') or '..' in Path(rel).parts or not rel:
                    raise ValueError('unsafe path: ' + rel)
                if rel in result:
                    raise ValueError('duplicate path: ' + rel)
                result[rel] = hashlib.sha256(archive.read(item)).hexdigest()
    else:
        raise ValueError('snapshot missing or unsupported: ' + str(path))
    if not result or not any(k.startswith('cmd/') for k in result):
        raise ValueError('snapshot must be a complete source tree with cmd/; incremental-only ZIP is insufficient')
    return result


def verify(before, after):
    old, new = snapshot(before), snapshot(after)
    changed = sorted(k for k in old.keys() | new.keys() if old.get(k) != new.get(k))
    runtime = [k for k in changed if k.startswith(RUNTIME_ROOTS) or k in RUNTIME_FILES or k.endswith(('.go', '.sql', '.js', '.ts', '.dart', '.sh', '.py'))]
    return {'changed_count': len(changed), 'runtime_changes': runtime,
            'px13_offline_historical_diff': 'PASS_NO_RUNTIME_CHANGES' if not runtime else 'FAIL_RUNTIME_CHANGES',
            'formal_e2e_certified': 0}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--before', type=Path, required=True, help='complete source tree immediately before original PhaseX.1')
    p.add_argument('--after', type=Path, required=True, help='complete source tree immediately after original PhaseX.1')
    args = p.parse_args()
    try:
        result = verify(args.before, args.after)
        print(json.dumps(result, sort_keys=True))
        return 0 if not result['runtime_changes'] else 1
    except (OSError, ValueError, zipfile.BadZipFile) as exc:
        print(json.dumps({'px13_offline_historical_diff': 'INDETERMINATE', 'reason': str(exc), 'formal_e2e_certified': 0}))
        return 2


if __name__ == '__main__':
    sys.exit(main())

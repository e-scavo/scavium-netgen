#!/usr/bin/env python3
"""PX1.3 historical no-runtime-change witness; fail closed without two snapshots.

Snapshots must bracket the *original PhaseX.1 documentation-only change*.
A recent cumulative implementation delta is NOT a valid historical witness.
"""
import argparse
import hashlib
import os
import json
import stat
from pathlib import Path
import sys
import zipfile

RUNTIME_ROOTS = ('cmd/', 'internal/', 'pkg/', 'web/', 'frontend/', 'migrations/')
RUNTIME_FILES = ('go.mod', 'go.sum', 'Makefile', 'Dockerfile')


def snapshot(path):
    result = {}
    if path.is_symlink():
        raise ValueError('snapshot root symlink forbidden: ' + str(path))
    if path.is_dir():
        for file in path.rglob('*'):
            if not file.is_file() and not file.is_dir() and not file.is_symlink():
                raise ValueError('snapshot nonregular entry: ' + str(file.relative_to(path)))
            if file.is_symlink():
                raise ValueError('snapshot symlink forbidden: ' + str(file.relative_to(path)))
            if file.is_file():
                rel = file.relative_to(path).as_posix()
                if rel.startswith('scavium-netgen/'):
                    rel = rel[len('scavium-netgen/'):]
                if rel in result:
                    raise ValueError('duplicate path: ' + rel)
                # A source file replaced by a symlink during inventory must not
                # be dereferenced: historical comparisons are evidence gates.
                fd = os.open(file, os.O_RDONLY | getattr(os, 'O_NOFOLLOW', 0))
                try:
                    if not stat.S_ISREG(os.fstat(fd).st_mode):
                        raise ValueError('snapshot nonregular file: ' + rel)
                    h = hashlib.sha256()
                    with os.fdopen(fd, 'rb', closefd=False) as stream:
                        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
                            h.update(chunk)
                    result[rel] = h.hexdigest()
                finally:
                    os.close(fd)
    elif path.is_file() and zipfile.is_zipfile(path):
        with zipfile.ZipFile(path) as archive:
            for item in archive.infolist():
                mode = item.external_attr >> 16
                if stat.S_ISLNK(mode):
                    raise ValueError('snapshot ZIP symlink forbidden: ' + item.filename)
                # Directory entries can also hide ambiguous or unsafe names.
                raw = item.filename[:-1] if item.is_dir() else item.filename
                if ('\\' in raw or raw.startswith('/') or
                        any(part in ('', '.', '..') for part in raw.split('/')) or
                        not raw):
                    raise ValueError('unsafe ZIP path: ' + item.filename)
                if item.is_dir():
                    if stat.S_IFMT(mode) and not stat.S_ISDIR(mode):
                        raise ValueError('ZIP directory with invalid mode: ' + item.filename)
                    continue
                if stat.S_IFMT(mode) and not stat.S_ISREG(mode):
                    raise ValueError('snapshot ZIP nonregular entry: ' + item.filename)
                rel = item.filename
                if rel.startswith('scavium-netgen/'):
                    rel = rel[len('scavium-netgen/'):]
                if ('\\' in rel or rel.startswith('/') or
                        any(part in ('', '.', '..') for part in rel.split('/')) or
                        not rel):
                    raise ValueError('unsafe path: ' + rel)
                if rel in result:
                    raise ValueError('duplicate path: ' + rel)
                result[rel] = hashlib.sha256(archive.read(item)).hexdigest()
    else:
        raise ValueError('snapshot missing or unsupported: ' + str(path))
    if not result or not any(k.startswith('cmd/') for k in result):
        raise ValueError('snapshot must contain cmd/; incremental-only ZIP is insufficient')
    # A minimal cmd/ fixture is not evidence of an entire historical repository.
    # Require its module manifest and core build inventory before comparison.
    if 'go.mod' not in result or 'go.sum' not in result:
        raise ValueError('historical snapshot missing Go module inventory')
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

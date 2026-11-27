#!/usr/bin/env python3
"""Impl26/3021: fail-closed, content-bound offline acceptance attestation.

An acceptance.pass alone is not evidence: verify its source snapshot and every
stage artifact. This is local offline evidence, NOT external EVM/E2E certification.
"""
import argparse
import hashlib
import importlib.util
import json
import os
import stat
from pathlib import Path
import sys
import tempfile

ROOT = Path(__file__).resolve().parent.parent
SNAPSHOT = ROOT / 'scripts/verify-impl26-iter1580-acceptance-snapshot.py'
ATTESTATION_SCOPE = 'offline-only; not external EVM or formal 46 E2E certification'
REQUIRED_FILES = ('phasex-contract-ledger.json', 'phasex-x7-offline-evidence.json',
                  'packages/normal/full.jsonl', 'packages/race/full.jsonl', 'acceptance.pass')
REQUIRED_DIRS = ('transversal', 'multiprocess', 'owner')
REQUIRED = (
    'phasex-contract-ledger.json', 'phasex-x7-offline-evidence.json',
    'packages/normal/full.jsonl', 'packages/race/full.jsonl',
    'transversal', 'multiprocess', 'owner', 'acceptance.pass',
)


def source_fingerprint():
    spec = importlib.util.spec_from_file_location('impl26_snapshot', SNAPSHOT)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module.fingerprint()


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def evidence_files(logdir):
    """Inventory the *entire* evidence tree, not just named required stages.

    Additional files produced by the runner are part of the acceptance record;
    ignoring them would permit an apparently valid manifest after a log change.
    Reject links and nonregular entries at every depth. The manifest itself is
    excluded because it is the output of this inventory operation.
    """
    if logdir.is_symlink() or not logdir.is_dir():
        raise ValueError('acceptance directory must be a real directory')
    files = []
    seen = set()
    directories = set()
    for directory, dirs, names in os.walk(logdir, followlinks=False):
        parent = Path(directory)
        for name in dirs + names:
            child = parent / name
            rel = child.relative_to(logdir).as_posix()
            if child.is_symlink():
                raise ValueError('symlink evidence forbidden: ' + rel)
            if not child.is_file() and not child.is_dir():
                raise ValueError('nonregular evidence forbidden: ' + rel)
            seen.add(rel)
            if child.is_dir():
                directories.add(rel)
        for name in names:
            child = parent / name
            if child == logdir / 'acceptance-attestation.json':
                continue
            files.append(child)
    for entry in REQUIRED:
        path = logdir / entry
        if entry not in seen:
            raise ValueError('missing acceptance evidence: ' + entry)
        if path.is_dir() and not any(f.is_relative_to(path) for f in files):
            raise ValueError('empty acceptance stage: ' + entry)
        if not path.is_file() and not path.is_dir():
            raise ValueError('invalid acceptance evidence: ' + entry)
    # Iter 3040: an empty file at a required directory path, or an empty
    # directory at a required JSON/JSONL path, is not an acceptance stage.
    for entry in REQUIRED_FILES:
        if not (logdir / entry).is_file():
            raise ValueError('acceptance file expected: ' + entry)
    for entry in REQUIRED_DIRS:
        if not (logdir / entry).is_dir():
            raise ValueError('acceptance directory expected: ' + entry)
    # A marker containing arbitrary bytes must not be promoted to acceptance.
    marker = logdir / 'acceptance.pass'
    # Bind the marker to this precise runner output directory. A prefix-only
    # check permits a marker copied from an unrelated or failed run.
    expected = ('PASS complete offline acceptance: ' + str(logdir) + '\n').encode('utf-8')
    marker_fd = os.open(marker, os.O_RDONLY | getattr(os, 'O_NOFOLLOW', 0))
    try:
        if not stat.S_ISREG(os.fstat(marker_fd).st_mode):
            raise ValueError('nonregular acceptance PASS marker')
        with os.fdopen(marker_fd, 'rb', closefd=False) as stream:
            marker_bytes = stream.read(len(expected) + 1)
        if marker_bytes != expected:
            raise ValueError('invalid or unrelated acceptance PASS marker')
    finally:
        os.close(marker_fd)
    return sorted(files), sorted(directories)


def evidence_map(logdir):
    result = {}
    files, _ = evidence_files(logdir)
    for path in files:
        if path.is_symlink():
            raise ValueError('symlink evidence forbidden: ' + str(path))
        rel = path.relative_to(logdir).as_posix()
        fd = os.open(path, os.O_RDONLY | getattr(os, 'O_NOFOLLOW', 0))
        try:
            if not stat.S_ISREG(os.fstat(fd).st_mode):
                raise ValueError('nonregular evidence: ' + rel)
            h = hashlib.sha256()
            with os.fdopen(fd, 'rb', closefd=False) as stream:
                for chunk in iter(lambda: stream.read(1024 * 1024), b''):
                    h.update(chunk)
            result[rel] = h.hexdigest()
        finally:
            os.close(fd)
    return result


def evidence_directories(logdir):
    _, directories = evidence_files(logdir)
    return directories


def publish(logdir, snapshot):
    if not snapshot or snapshot != source_fingerprint():
        raise ValueError('source fingerprint changed before attestation')
    if (logdir / 'acceptance-attestation.json').is_symlink():
        raise ValueError('symlink attestation target forbidden')
    record = {
        'schema': 'scavium.impl26.acceptance.3021.v1',
        'source_sha256': snapshot,
        'evidence_sha256': evidence_map(logdir),
        'evidence_directories': evidence_directories(logdir),
        'scope': ATTESTATION_SCOPE,
    }
    if not record['evidence_sha256']:
        raise ValueError('empty evidence manifest')
    target = logdir / 'acceptance-attestation.json'
    fd, name = tempfile.mkstemp(prefix='.attestation-', dir=logdir)
    try:
        with os.fdopen(fd, 'w', encoding='utf-8') as stream:
            json.dump(record, stream, indent=2, sort_keys=True)
            stream.write('\n')
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(name, target)
    finally:
        if os.path.exists(name):
            os.unlink(name)


def unique_json_pairs(pairs):
    """Reject ambiguous JSON object keys, including nested objects.

    A verifier must not let duplicate keys silently overwrite security-critical
    fields such as scope, source_sha256 or evidence_sha256. This is an offline
    evidence integrity check, not an EVM/E2E certification.
    """
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError('duplicate acceptance attestation JSON key: ' + key)
        result[key] = value
    return result


def validate_manifest_shape(record):
    """Reject malformed digests and paths before comparing evidence inventory."""
    digests = record.get('evidence_sha256')
    dirs = record.get('evidence_directories')
    if not isinstance(digests, dict) or not isinstance(dirs, list):
        raise ValueError('invalid evidence inventory types')
    if not all(isinstance(k, str) and isinstance(v, str) and len(v) == 64
               and all(c in '0123456789abcdef' for c in v) for k, v in digests.items()):
        raise ValueError('invalid evidence digest format')
    if not all(isinstance(d, str) for d in dirs) or len(dirs) != len(set(dirs)):
        raise ValueError('invalid evidence directory inventory')
    if any(not path or path.startswith('/') or '\\' in path or
           any(part in ('', '.', '..') for part in path.split('/'))
           for path in list(digests) + dirs):
        raise ValueError('unsafe evidence inventory path')


def verify(logdir):
    manifest = logdir / 'acceptance-attestation.json'
    if logdir.is_symlink() or manifest.is_symlink() or not manifest.is_file():
        raise ValueError('acceptance manifest must be a regular unlinked file')
    fd = os.open(manifest, os.O_RDONLY | getattr(os, 'O_NOFOLLOW', 0))
    try:
        import stat
        if not stat.S_ISREG(os.fstat(fd).st_mode):
            raise ValueError('nonregular acceptance manifest')
        with os.fdopen(fd, 'r', encoding='utf-8', closefd=False) as stream:
            record = json.load(stream, object_pairs_hook=unique_json_pairs)
    finally:
        os.close(fd)
    if not isinstance(record, dict) or set(record) != {
            'schema', 'source_sha256', 'evidence_sha256', 'evidence_directories', 'scope'}:
        raise ValueError('unexpected acceptance attestation fields')
    if record.get('scope') != ATTESTATION_SCOPE:
        raise ValueError('invalid acceptance attestation scope')
    if record.get('schema') != 'scavium.impl26.acceptance.3021.v1':
        raise ValueError('unsupported acceptance attestation schema')
    validate_manifest_shape(record)
    if record.get('source_sha256') != source_fingerprint():
        raise ValueError('source or Go environment changed after acceptance')
    actual = evidence_map(logdir)
    if record.get('evidence_sha256') != actual:
        raise ValueError('acceptance evidence changed after attestation')
    if record.get('evidence_directories') != evidence_directories(logdir):
        raise ValueError('acceptance evidence directories changed after attestation')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('publish', 'verify'))
    parser.add_argument('logdir', type=Path)
    parser.add_argument('--snapshot', help='initial fingerprint from acceptance runner (publish only)')
    args = parser.parse_args()
    try:
        if args.mode == 'publish':
            if not args.snapshot:
                raise ValueError('--snapshot is required for publish')
            publish(args.logdir, args.snapshot)
        else:
            verify(args.logdir)
    except (OSError, ValueError, json.JSONDecodeError) as exc:
        print('FAIL acceptance attestation: ' + str(exc), file=sys.stderr)
        return 1
    print('PASS acceptance attestation ' + args.mode)
    return 0


if __name__ == '__main__':
    sys.exit(main())

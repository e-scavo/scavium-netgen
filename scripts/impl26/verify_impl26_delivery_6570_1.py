#!/usr/bin/env python3
"""Verify exact 6570.1 import grouping and replay immutable 6570 history."""
import argparse
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6570 as previous

CUT = '6570.1'
AUDIT = previous.AUDIT
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6570.1.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6570.1.json'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6570.1/'
OLD_MANIFEST_SHA = '2e21a7dc3e4830315b1d2b99cf3909559064b88375e07317a81f92cb9618c41d'
OLD_AUDIT_BYTES = 2803547
OLD_AUDIT_SHA = 'f2540787ea08e7a4c3f3d541fcb942eb2bbece63e138833633586eb6c7b3dd6c'
MODIFIED = {
    'cmd/scavium-faucet/internal/store/sqlite/owner_catalog_iter6569.go': (
        'c7f2a19e71e37facb56cff0149ded0002b12820ab82a79bd19ffc9b92b09b232',
        '9bcf70da41b13de42bc7deb460007229d4599ce3445b13af63472400d940c8b8'),
    'cmd/scavium-faucet/internal/store/sqlite/registration_writer_iter6570_test.go': (
        'd1bf43c73a5ae5a88f3166ecf28d51dd6ba66e955b1d5b023f389fe71f29f310',
        '5a8c8de961d4fc68a34a753afe6ae413e315405ac384fbf329bd3c250faa5e1b'),
}
NEW_FILES = {
    'scripts/impl26/verify_impl26_delivery_6570_1.py',
    'scripts/impl26/test_verify_impl26_delivery_6570_1.py',
    'scripts/check-impl26-functional-6570.1.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6570.1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6570.1.log',
}
PREIMAGES = {ARCHIVE_PREFIX + name + '.original.txt' for name in MODIFIED}
REQUIRED = set(MODIFIED) | NEW_FILES | PREIMAGES | {AUDIT, DELTA}
IntegrityError = previous.IntegrityError
require = previous.require
digest = previous.digest
safe = previous.safe
check_sha = previous.check_sha


def archive_name(name):
    return ARCHIVE_PREFIX + name + '.original.txt'


def all_verification_names(root):
    return previous.all_verification_names(root) | REQUIRED | {MANIFEST}


def normalize_import_groups(data, name):
    """Narrow transformation for these 13 known sources, not a Go formatter.

    Preserve existing groups; split mixed groups by a dot in the first path
    component, as observed in the operator's reported 6570 SHA. No imports may
    be added or removed; bytes outside the block are copied exactly.
    """
    matches = list(re.finditer(rb'(?ms)^import \(\n(.*?)^\)\n', data))
    require(len(matches) <= 1, 'unexpected_import_blocks', name)
    if not matches:
        return data
    match = matches[0]
    groups = []
    for group in match[1].split(b'\n\n'):
        local, external = [], []
        for line in group.splitlines():
            if not line.strip():
                continue
            item = re.fullmatch(rb'\t(?:(?:[\w.]+)\s+)?"([^"\n]+)"', line)
            require(item is not None, 'unexpected_import_syntax', name)
            target = external if b'.' in item[1].split(b'/')[0] else local
            target.append(line)
        groups.extend(b'\n'.join(part) for part in (local, external) if part)
    require(bool(groups), 'empty_import_block', name)
    return data[:match.start(1)] + b'\n\n'.join(groups) + b'\n' + data[match.end(1):]


def read_manifest(root):
    path = safe(root, MANIFEST)
    require(path.stat().st_size <= 1024*1024, 'manifest_oversize', MANIFEST)
    values = {}
    for line in path.read_text('utf-8').splitlines():
        if not line.strip() or line.startswith('#'):
            continue
        match = re.fullmatch(r'([0-9a-f]{64})  scavium-netgen/([A-Za-z0-9_./-]+)', line)
        require(match is not None, 'manifest_invalid', MANIFEST)
        value, name = match.groups()
        require(name not in values, 'manifest_duplicate', MANIFEST)
        values[name] = value
    require(set(values) == REQUIRED, 'manifest_inventory_mismatch', MANIFEST)
    return values


def expected_delta():
    return dict(cut=CUT, base='6570', base_manifest_sha256=OLD_MANIFEST_SHA,
                base_audit_bytes=OLD_AUDIT_BYTES, base_audit_sha256=OLD_AUDIT_SHA,
                scope='exact_import_grouping_only',
                modified={n: dict(previous=old, current=new, archive=archive_name(n))
                          for n, (old, new) in sorted(MODIFIED.items())},
                new_files=sorted(NEW_FILES))


def copy_history(root, history):
    for name in sorted(previous.all_verification_names(root)):
        data = safe(root, archive_name(name) if name in MODIFIED else name).read_bytes()
        target = history / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data[:OLD_AUDIT_BYTES] if name == AUDIT else data)


def verify(root=ROOT):
    root = Path(root).resolve()
    check_sha(root, previous.MANIFEST, OLD_MANIFEST_SHA)
    audit = safe(root, AUDIT).read_bytes()
    require(digest(audit[:OLD_AUDIT_BYTES]) == OLD_AUDIT_SHA, 'historical_audit_changed', AUDIT)
    require(audit[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6570.1'), 'audit_append_missing', AUDIT)
    manifest = read_manifest(root)
    for name, value in sorted(manifest.items()):
        check_sha(root, name, value)
    for name, (old, new) in sorted(MODIFIED.items()):
        check_sha(root, archive_name(name), old)
        check_sha(root, name, new)
        before = safe(root, archive_name(name)).read_bytes()
        after = safe(root, name).read_bytes()
        require(before != after and normalize_import_groups(before, name) == after,
                'change_not_exact_import_grouping', name)
    # Audit every Go source in the sealed 6570 payload, not just the first mismatch.
    go_names = sorted(n for n in previous.REQUIRED if n.endswith('.go'))
    require(len(go_names) == 13, 'unexpected_go_inventory')
    for name in go_names:
        data = safe(root, name).read_bytes()
        require(normalize_import_groups(data, name) == data, 'mixed_import_groups', name)
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024*1024, 'delta_oversize', DELTA)
    require(json.loads(path.read_text('utf-8'), object_pairs_hook=previous.unique_pairs) == expected_delta(),
            'delta_scope_invalid', DELTA)
    with tempfile.TemporaryDirectory(prefix='scavium-6570.1-shadow-') as tmp:
        history = Path(tmp)/'scavium-netgen'
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get('status') == 'PASS' and result.get('historical_6569_7_shadow') == 'PASS'
                and result.get('historical_chain') == 'PASS', 'historical_6570_replay_failed')
    return dict(cut=CUT, status='PASS', verified_files=len(manifest),
                historical_6570_shadow='PASS', historical_chain='PASS', historical_audit_prefix='PASS',
                cross_filesystem_safe=True, hardlinks_used=False, remote_side_effects=False,
                go_sources_import_groups_checked=len(go_names), payload_scope='exact_import_grouping_only',
                functional_selection_6570='UNCHANGED')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6570.1', action='store_true', required=True)
    parser.add_argument('--repo', default=str(ROOT))
    args = parser.parse_args()
    try:
        result, rc = verify(args.repo), 0
    except IntegrityError as err:
        result, rc = dict(cut=CUT, status='FAIL', diagnostic=err.details), 1
    except Exception as err:
        result, rc = dict(cut=CUT, status='FAIL', diagnostic=dict(condition='verification_failed',type=type(err).__name__)), 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return rc

if __name__ == '__main__':
    raise SystemExit(main())

#!/usr/bin/env python3
"""Verify exact 6571 bytes, additive focal inventory and immutable 6570.1 history."""
import argparse
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6570_1 as previous

CUT = '6571'
AUDIT = previous.AUDIT
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6571.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6571.json'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6571/'
BASE_ZIP_SHA = '7ef2905efad9ff43710b1f19c55df979a9ed46d9b5bf631c686f1d57c1eaaf72'
OLD_MANIFEST_SHA = 'b16223acb5ffea64fa961b9cf5968d46bf5fc3f5c92ce167d9a3f4b8bdcafa03'
OLD_AUDIT_BYTES = 2804402
OLD_AUDIT_SHA = 'e4c24c233d7330423a482d08ac02b898ef9d0f21346cb86e63750591e1c1df36'
MODIFIED = {'cmd/scavium-faucet/internal/faucet/persistent_service.go': 'b4af5662ad3cce503980c3d1dea5767a1e000f27a1a8c1174bf8747d7947a751',
 'cmd/scavium-faucet/internal/faucet/registration_trace_iter6570.go': '480af2a3cfa4c2defbbf37405c4f18825a984b73f82c85b992ac3245b4cf4145',
 'cmd/scavium-faucet/internal/httpapi/handler.go': '192d6b42b87c2d876e0c86c33f0c9340070f0bbde53fcf785571f802793b724b',
 'cmd/scavium-faucet/internal/httpapi/logging.go': '1884be12747396776aca00e6cb3ca07ecd8e205670654d5fbadff527607b8ddd',
 'cmd/scavium-faucet/internal/httpapi/registration_diagnostic_iter6570.go': 'ca35cfeaebd6d63a263b91cc5dda86c46694a4f04473054b9a2f9a3b5b312b1b',
 'cmd/scavium-faucet/internal/store/sqlite/store.go': '8b762d8d90bac5a69f983051e8cd27768375ccfb40887a2537d1d43f8bec5848',
 'cmd/scavium-faucet/main.go': 'f5301c0e53173bf633750bd2c6faa40a00d2e3965e66a3c526d12139fbfb993d'}
NEW_FILES = {'cmd/scavium-faucet/internal/domain/challenge_issue_trace_iter6571.go',
 'cmd/scavium-faucet/internal/faucet/registration_reverify_iter6571.go',
 'cmd/scavium-faucet/internal/httpapi/registration_reverify_iter6571.go',
 'cmd/scavium-faucet/internal/httpapi/registration_reverify_iter6571_test.go',
 'cmd/scavium-faucet/internal/httpapi/registration_timing_iter6571.go',
 'cmd/scavium-faucet/internal/store/sqlite/registration_reverify_iter6571.go',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_challenge_writer_iter6571.go',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_challenge_writer_iter6571_test.go',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6571.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6571.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_REGISTRATION_Corte6571.md',
 'scripts/check-impl26-functional-6571.sh',
 'scripts/impl26/focused_go_runner_6571.py',
 'scripts/impl26/focused_go_selection_6571.json',
 'scripts/impl26/test_verify_impl26_delivery_6571.py',
 'scripts/impl26/verify_impl26_delivery_6571.py'}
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


def expected_delta(manifest):
    return dict(cut=CUT, base='6570.1', base_zip_sha256=BASE_ZIP_SHA,
                base_manifest_sha256=OLD_MANIFEST_SHA, base_audit_bytes=OLD_AUDIT_BYTES,
                base_audit_sha256=OLD_AUDIT_SHA,
                modified={n: dict(previous=h, current=manifest[n], archive=archive_name(n))
                          for n,h in sorted(MODIFIED.items())}, new_files=sorted(NEW_FILES))


def copy_history(root, history):
    for name in sorted(previous.all_verification_names(root)):
        data = safe(root, archive_name(name) if name in MODIFIED else name).read_bytes()
        target = history / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data[:OLD_AUDIT_BYTES] if name == AUDIT else data)


def inventory(root, cut):
    name = f'scripts/impl26/focused_go_selection_{cut}.json'
    data = json.loads(safe(root, name).read_text('utf-8'), object_pairs_hook=previous.previous.unique_pairs)
    result = set()
    packages = set()
    for group in data['packages']:
        pkg, names = group['package'], group['expected']
        require(pkg not in packages, 'duplicate_package', name)
        packages.add(pkg)
        require(names == sorted(set(names)) and all(re.fullmatch(r'Test[A-Za-z0-9_]+', n) for n in names), 'invalid_inventory', name)
        if cut == '6571':
            require(group['pattern'] == '^('+'|'.join(names)+')$', 'pattern_drift', name)
        else:
            require(all(re.search(group['pattern'], n) for n in names), 'historical_pattern_drift', name)
        result.update((pkg,n) for n in names)
    return result


def verify(root=ROOT):
    root = Path(root).resolve()
    check_sha(root, previous.MANIFEST, OLD_MANIFEST_SHA)
    audit = safe(root, AUDIT).read_bytes()
    require(digest(audit[:OLD_AUDIT_BYTES]) == OLD_AUDIT_SHA, 'historical_audit_changed', AUDIT)
    require(audit[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6571'), 'audit_append_missing', AUDIT)
    manifest = read_manifest(root)
    for name, value in sorted(manifest.items()):
        check_sha(root, name, value)
    for name, old in sorted(MODIFIED.items()):
        check_sha(root, archive_name(name), old)
        require(manifest[name] != old, 'unchanged_modified_file', name)
    go_names = sorted(n for n in REQUIRED if n.endswith('.go'))
    require(len(go_names) == 15, 'unexpected_go_inventory')
    for name in go_names:
        data = safe(root, name).read_bytes()
        require(previous.normalize_import_groups(data, name) == data, 'mixed_import_groups', name)
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024*1024, 'delta_oversize', DELTA)
    require(json.loads(path.read_text('utf-8'), object_pairs_hook=previous.previous.unique_pairs) == expected_delta(manifest),
            'delta_scope_invalid', DELTA)
    with tempfile.TemporaryDirectory(prefix='scavium-6571-shadow-') as tmp:
        history = Path(tmp)/'scavium-netgen'
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get('status') == 'PASS' and result.get('historical_6570_shadow') == 'PASS'
                and result.get('historical_chain') == 'PASS', 'historical_6570_1_replay_failed')
        old, new = inventory(history, '6570'), inventory(root, '6571')
        require(len(old) == 149 and len(new) == 174 and old < new and len(new-old) == 25,
                'functional_inventory_drift')
    return dict(cut=CUT, status='PASS', verified_files=len(manifest),
                historical_6570_1_shadow='PASS', historical_chain='PASS', historical_audit_prefix='PASS',
                cross_filesystem_safe=True, hardlinks_used=False, remote_side_effects=False,
                go_sources_import_groups_checked=len(go_names), retained_focal_tests=149, additional_focal_tests=25)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6571', action='store_true', required=True)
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

#!/usr/bin/env python3
"""Verify immutable 6571 history and exact format-stable 6571.1 test-only delta."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0,str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6571 as previous
from scripts.impl26 import verify_impl26_delivery_6569_6 as base_integrity

CUT = '6571.1'
AUDIT = previous.AUDIT
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6571.1.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6571.1.json'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6571.1/'
BASE_ZIP_SHA = '58d917571ec5e34556f6b921f1b7f924bfecbee648fdef1c676ba4ff9975290f'
OLD_MANIFEST_SHA = '0a9f87443b4c16fa18027e949c410ea8cf56e79d254b26ddb9e151ed60d74be4'
OLD_AUDIT_BYTES = 2805614
OLD_AUDIT_SHA = '3ff04c04331352482fea0f573c031f8aa13c5bcbecc871a4925ab8a24b378c0d'
MODIFIED = {'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_marker_collation_iter6290_test.go': '998cb68046fc8caf11ccd8fc26d76c2e5108f323adf3926e74ddac51db550cf5', 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_marker_storage_iter6278_test.go': '67de5c88688b69f27a205eb59e1d1644e6dac431f50a514b4673c1287480e2e6', 'cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_marker_table_iter6282_test.go': '034d63cd8a2a40d19ac7b187dc56c32db43f1c73a555af61e0efbbfbcedfb5f3', 'cmd/scavium-faucet/internal/store/sqlite/broadcast_lock_identity_iter2726_test.go': '3f7a2bf8e7d405cced4b49d08ce867c833bb2f53564960db83944f3771b220ea', 'cmd/scavium-faucet/internal/store/sqlite/broadcast_lock_path_iter2724_test.go': '8ae91f8fa9afd6076c67da7b730ccdd4fe951169672cbf491605ebb75d7aa6d1', 'cmd/scavium-faucet/internal/store/sqlite/broadcast_recovery_handoff_iter2929_test.go': '77bdd4103391b1755d6bc44039fb34606981e94219b9c895de906d9d4ac4ae59', 'cmd/scavium-faucet/internal/store/sqlite/broadcast_sigkill_iter2712_test.go': 'b1c49140bb0dee2c66eb9c578aa76ed1c471baa216bb3cddb23dd60eabdb7852', 'cmd/scavium-faucet/internal/store/sqlite/broadcast_sigkill_multiprocess_iter2915_test.go': '17711bf8215550ed26575838a284d329e3b551eaa49b6a5271fb2d753792a2bc', 'cmd/scavium-faucet/internal/store/sqlite/broadcast_sigkill_recovery_strict_iter2768_test.go': '2b001b3501dcd0526085fce2e5cee85754cd20cb9b61e0b2cf15ff4e1c69f138', 'cmd/scavium-faucet/internal/store/sqlite/invitation_counter_iter1785_test.go': 'f03e6d56a6b57ba0bd5839501cd9eee6309bbbc606dec439d7564606aec32b4f', 'cmd/scavium-faucet/internal/store/sqlite/journal_competing_process_iter2663_test.go': '3683059ece9a0bcf4203118eb99b0d1b45670e1044a02356879e2e7e91f727b7', 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_cas_process_iter4118_test.go': 'ce9604539bfafa88902fd4fe6572469edb266dbab5efdd0f030cb88a4cee7ec9', 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_process_iter4102_test.go': '7b870e75100c159eaf9254211fe8aebbcabddae66746a9150f4d20ccba8288de', 'cmd/scavium-faucet/internal/store/sqlite/owner_campaign_store_fence_iter5837_test.go': 'f91c661228d53cdb059f5dcaf45e2a220382b6fd5ea25e7385ed968b7130b941', 'cmd/scavium-faucet/internal/store/sqlite/rate_limit_integrity_iter1778_test.go': '8450e030ec53e30ffd5d084004a82762b9d6728f5d842e9702cfeb6a1e895a94'}
NEW_FILES = set(['docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_SQLITE_Corte6571.1.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6571.1.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6571.1.log', 'scripts/check-impl26-functional-6571.1.sh', 'scripts/impl26/focused_go_runner_6571_1.py', 'scripts/impl26/focused_go_selection_6571_1.json', 'scripts/impl26/test_verify_impl26_delivery_6571_1.py', 'scripts/impl26/verify_impl26_delivery_6571_1.py'])
PREIMAGES = {ARCHIVE_PREFIX + name + '.original.txt' for name in MODIFIED}
REQUIRED = set(MODIFIED) | NEW_FILES | PREIMAGES | {AUDIT, DELTA}
IntegrityError = previous.IntegrityError
require = previous.require
digest = previous.digest
safe = previous.safe
check_sha = previous.check_sha

# Go's standard-library roots, used only to enforce stable import groups on
# these modified test sources. Imports are neither added nor removed.
STD_ROOTS = set(['archive', 'bufio', 'bytes', 'cmp', 'compress', 'container', 'context', 'crypto', 'database', 'debug', 'embed', 'encoding', 'errors', 'expvar', 'flag', 'fmt', 'go', 'hash', 'html', 'image', 'index', 'internal', 'io', 'log', 'maps', 'math', 'mime', 'net', 'os', 'path', 'plugin', 'reflect', 'regexp', 'runtime', 'slices', 'sort', 'strconv', 'strings', 'structs', 'sync', 'syscall', 'testing', 'text', 'time', 'unicode', 'unsafe'])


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
    return dict(cut=CUT, base='6571', base_zip_sha256=BASE_ZIP_SHA,
                base_manifest_sha256=OLD_MANIFEST_SHA, base_audit_bytes=OLD_AUDIT_BYTES,
                base_audit_sha256=OLD_AUDIT_SHA,
                modified={n: dict(previous=h, current=manifest[n], archive=archive_name(n))
                          for n,h in sorted(MODIFIED.items())},
                new_files=sorted(NEW_FILES))


def copy_history(root, history):
    for name in sorted(previous.all_verification_names(root)):
        original = archive_name(name) if name in MODIFIED else name
        data = safe(root, original).read_bytes()
        dest = history / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        dest.write_bytes(data[:OLD_AUDIT_BYTES] if name == AUDIT else data)


def stable_imports(data, name):
    """Match gofmt/goimports grouping for the bounded 6571.1 test-only files."""
    decoded = data.decode('utf-8')
    matches = list(re.finditer(r'(?ms)^import \(\n(.*?)^\)\n', decoded))
    require(len(matches) <= 1, 'unexpected_import_blocks', name)
    if not matches:
        return data
    match = matches[0]
    entries = []
    for line in match[1].splitlines():
        if not line.strip():
            continue
        found = re.fullmatch(r'\t(?:[A-Za-z_][A-Za-z_0-9]*\s+)?"([^"\n]+)"', line)
        require(found is not None, 'unexpected_import_syntax', name)
        package = found[1]
        group = 0 if package.split('/')[0] in STD_ROOTS else 1
        entries.append((group, package, line))
    entries.sort(key=lambda row: (row[0], row[1]))
    grouped = ['\n'.join(item[2] for item in entries if item[0] == group)
               for group in (0,1)]
    grouped = [g for g in grouped if g]
    return (decoded[:match.start(1)] + '\n\n'.join(grouped) + '\n' +
            decoded[match.end(1):]).encode('utf-8')


def selection_inventory(root, cut):
    name = f'scripts/impl26/focused_go_selection_{cut.replace(".", "_")}.json'
    if cut == '6571':
        name = 'scripts/impl26/focused_go_selection_6571.json'
    data = json.loads(safe(root, name).read_text('utf-8'),
                      object_pairs_hook=previous.previous.previous.unique_pairs)
    require(data['cut'] == cut, 'selection_cut_invalid', name)
    result = set()
    for group in data['packages']:
        names = group['expected']
        require(names == sorted(set(names)) and all(re.fullmatch(r'Test[A-Za-z0-9_]+', item) for item in names),
                'selection_duplicate_or_invalid', name)
        require(group['pattern'] == '^('+'|'.join(names)+')$',
                'selection_pattern_drift', name)
        result.update((group['package'], item) for item in names)
    return result


def verify(root=ROOT):
    root = Path(root).resolve()
    check_sha(root, previous.MANIFEST, OLD_MANIFEST_SHA)
    audit = safe(root, AUDIT).read_bytes()
    require(len(audit) > OLD_AUDIT_BYTES and digest(audit[:OLD_AUDIT_BYTES]) == OLD_AUDIT_SHA,
            'historical_audit_changed', AUDIT)
    require(audit[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6571.1'),
            'audit_append_missing', AUDIT)
    manifest = read_manifest(root)
    for name, value in sorted(manifest.items()):
        check_sha(root, name, value)
    for name, old in sorted(MODIFIED.items()):
        check_sha(root, archive_name(name), old)
        require(manifest[name] != old, 'unchanged_modified_file', name)
    go_names = sorted(n for n in MODIFIED if n.endswith('.go'))
    require(len(go_names) == 15, 'unexpected_go_inventory')
    for name in go_names:
        data = safe(root, name).read_bytes()
        require(stable_imports(data, name) == data, 'mixed_import_groups', name)
    formatted = subprocess.run(['gofmt','-l',*go_names], cwd=root,
                               capture_output=True, text=True, timeout=60, check=True)
    require(not formatted.stdout.strip(), 'gofmt_drift', formatted.stdout.strip())
    delta = safe(root, DELTA)
    require(delta.stat().st_size <= 1024*1024, 'delta_oversize', DELTA)
    require(json.loads(delta.read_text('utf-8'), object_pairs_hook=previous.previous.previous.unique_pairs) == expected_delta(manifest),
            'delta_scope_invalid', DELTA)
    with tempfile.TemporaryDirectory(prefix='scavium-6571-1-historical-') as tmp:
        history = Path(tmp)/'scavium-netgen'
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get('status') == 'PASS' and result.get('historical_chain') == 'PASS',
                'historical_6571_replay_failed')
        old_selection = selection_inventory(history, '6571')
        new_selection = selection_inventory(root, '6571.1')
        require(len(old_selection) == 174 and len(new_selection) == 195
                and old_selection < new_selection and len(new_selection-old_selection) == 21,
                'focal_inventory_drift')
    return dict(cut=CUT,status='PASS',verified_files=len(manifest),
                historical_6571_shadow='PASS',historical_chain='PASS',
                historical_audit_prefix='PASS',cross_filesystem_safe=True,
                hardlinks_used=False,remote_side_effects=False,
                gofmt_and_import_groups_checked=len(go_names),
                production_sources_modified=0,sqlite_migrations_modified=0,retained_focal_tests=174,added_focal_tests=21)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6571.1',action='store_true',required=True)
    parser.add_argument('--repo',default=str(ROOT))
    args = parser.parse_args()
    try:
        result,rc = verify(args.repo),0
    except (IntegrityError, base_integrity.IntegrityError) as err:
        result,rc = dict(cut=CUT,status='FAIL',diagnostic=err.details),1
    except Exception as err:
        result,rc = dict(cut=CUT,status='FAIL',
                         diagnostic=dict(condition='verification_failed',type=type(err).__name__,reason=str(err))),1
    print(json.dumps(result,sort_keys=True,indent=2))
    return rc

if __name__ == '__main__':
    raise SystemExit(main())

#!/usr/bin/env python3
"""Verify exact 6572 bytes, additive focal inventory and immutable 6571 history."""
import argparse
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6571 as previous
from scripts.impl26 import verify_impl26_delivery_6570_1 as imports
from scripts.impl26 import verify_impl26_delivery_6570 as strict_json

CUT = '6572'
AUDIT = previous.AUDIT
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6572.txt'
DELTA = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6572.json'
ARCHIVE_PREFIX = 'docs/scavium-faucet/historical-cuts/6572/'
BASE_ZIP_SHA = '58d917571ec5e34556f6b921f1b7f924bfecbee648fdef1c676ba4ff9975290f'
OLD_MANIFEST_SHA = '0a9f87443b4c16fa18027e949c410ea8cf56e79d254b26ddb9e151ed60d74be4'
OLD_AUDIT_BYTES = 2805614
OLD_AUDIT_SHA = '3ff04c04331352482fea0f573c031f8aa13c5bcbecc871a4925ab8a24b378c0d'
MODIFIED = {'cmd/scavium-faucet/internal/admin/role_known_resources_iter5305.go': 'ed4bd2570e4398fe662797fca513ae55ea1815eda2bd39448415d0a862ff341e',
 'cmd/scavium-faucet/internal/app/app.go': 'bafd2e11680ef931aecc8d56666a3beaa4ba6c6706153b0da06c3943681480d7',
 'cmd/scavium-faucet/internal/chain/canonical_rpc_hash_6488_18.go': '178e2dd39667c3db1b1c5606b9ac10da1b95f97314348dfac422fecaa0cf1d2e',
 'cmd/scavium-faucet/internal/chain/chain.go': 'd4d09ce8c496196e209e6b08d6f1bf0412b3fc3e833a43c4b5a377103b43fa89',
 'cmd/scavium-faucet/internal/chain/token_authority.go': 'b48f8426ff270d47ed8c7298348f052c7736f5f2447633fa34a666bc5dc997ff',
 'cmd/scavium-faucet/internal/faucet/persistent_service.go': '21539228ad9951d8b9d1bfcf4b570e3ec996d376542c3261df4cb430ab430b8b',
 'cmd/scavium-faucet/internal/faucet/registration_reverify_iter6571.go': '879eb17c089bd7fb1250a1ef18d644cf754d6e0f2b5214a771f02cb221274bdf',
 'cmd/scavium-faucet/internal/faucet/service.go': '995b014f81e56acf44a31af599118804ae9a5a2f55d87c879393e1c9cd93e072',
 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go': '5277b776af38c48a57becfefac2abe36c735daea92ca6ec4622868d74cc4ee42',
 'cmd/scavium-faucet/internal/httpapi/handler.go': '15952352f5678839ff36766c20533813ba4bc8fafd661397ab692e29ed8e86e9',
 'cmd/scavium-faucet/internal/httpapi/logging.go': '1be43567e991cb16ebb61e79771aec8eca303f13fa75f41ae8e45402f7483529',
 'cmd/scavium-faucet/internal/httpapi/registration_timing_iter6571.go': 'e5fa737c0ad74846fd7f99859758a5739f430a6863d1acf37be7dd3a0101b586',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_inflight_iter2695.go': '20c451212852bd1cf1d6e7ce2280bce0f359bd13909752acc9a65475546be26a',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go': '0ff16d9cfb78b3fea7a5e0033508c4d1e30059b8d4c585807d455eebb4289333',
 'cmd/scavium-faucet/internal/store/sqlite/owner_catalog_iter6569.go': '9bcf70da41b13de42bc7deb460007229d4599ce3445b13af63472400d940c8b8',
 'cmd/scavium-faucet/internal/store/sqlite/registration_reverify_iter6571.go': 'f431ff8672c5f92007b92ea2a5faf72789c867c83d75dc15f2ea743e6796a0cc',
 'cmd/scavium-faucet/internal/store/sqlite/signed_broadcast_authorization_iter2685.go': '2d90bd240659b0c005f6e03ad5e56645b3effa332cc3a477577a8bfb770dc41c',
 'cmd/scavium-faucet/internal/store/sqlite/store.go': '861e743d7b5eeba7c3184268a81d2fe2881ddc47c54db2a195f0233d7f3cd66f',
 'cmd/scavium-faucet/internal/store/sqlite/token_disable_transition_iter5067.go': '732dc7dd39caec63fd1f93129d2844300758ec41e008d67fa6cf3bfc9136348a'}
NEW_FILES = {'cmd/scavium-faucet/internal/app/owner_lifecycle_binding_iter6572_test.go',
 'cmd/scavium-faucet/internal/httpapi/owner_lifecycle_economic_iter6572_test.go',
 'cmd/scavium-faucet/internal/httpapi/owner_lifecycle_iter6572.go',
 'cmd/scavium-faucet/internal/httpapi/owner_lifecycle_iter6572_test.go',
 'cmd/scavium-faucet/internal/httpapi/owner_lifecycle_wire_contract_iter6572_test.go',
 'cmd/scavium-faucet/internal/observability/owner_lifecycle_trace_iter6572.go',
 'cmd/scavium-faucet/internal/ownerintent/intent_iter6572.go',
 'cmd/scavium-faucet/internal/ownerintent/intent_iter6572_test.go',
 'cmd/scavium-faucet/internal/ownerintent/policy_iter6572.go',
 'cmd/scavium-faucet/internal/ownerintent/testdata/contract6572.json',
 'cmd/scavium-faucet/internal/store/sqlite/owner_funding_policy_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_funding_policy_iter6572_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_intent_guards_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_intent_journal_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_intent_journal_iter6572_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_intent_receipt_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_admin_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_barriers_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_boundaries_iter6572_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_economic_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_economic_iter6572_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_mutation_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_mutation_iter6572_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_races_iter6572_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_runtime_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_service_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_state_iter6572.go',
 'cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_state_iter6572_test.go',
 'cmd/scavium-faucet/migrations/116_owner_intent_6572.sql',
 'cmd/scavium-faucet/migrations/117_owner_lifecycle_6572.sql',
 'cmd/scavium-faucet/migrations/118_owner_lifecycle_barriers_6572.sql',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6572.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6572.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_OWNER_ECONOMICO_Corte6572.md',
 'docs/scavium-faucet/contrato-6572/SCAVIUM_Faucet_Impl26_CONTRATO_OWNER_ECONOMICO_Corte6572.md',
 'docs/scavium-faucet/contrato-6572/SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json',
 'docs/scavium-faucet/contrato-6572/SHA256SUMS-CONTRATO-6572',
 'docs/scavium-faucet/contrato-6572/verify_contract_6572_fixtures.py',
 'scripts/check-impl26-functional-6572.sh',
 'scripts/impl26/focused_go_runner_6572.py',
 'scripts/impl26/focused_go_selection_6572.json',
 'scripts/impl26/test_verify_impl26_delivery_6572.py',
 'scripts/impl26/verify_impl26_delivery_6572.py'}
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
    return dict(cut=CUT, base='6571', base_zip_sha256=BASE_ZIP_SHA,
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
    data = json.loads(safe(root, name).read_text('utf-8'), object_pairs_hook=strict_json.unique_pairs)
    result = set()
    packages = set()
    for group in data['packages']:
        pkg, names = group['package'], group['expected']
        require(pkg not in packages, 'duplicate_package', name)
        packages.add(pkg)
        require(names == sorted(set(names)) and all(re.fullmatch(r'Test[A-Za-z0-9_]+', n) for n in names), 'invalid_inventory', name)
        if cut in ('6571', '6572'):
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
    require(audit[OLD_AUDIT_BYTES:].startswith(b'\n\n## Corte 6572'), 'audit_append_missing', AUDIT)
    manifest = read_manifest(root)
    for name, value in sorted(manifest.items()):
        check_sha(root, name, value)
    for name, old in sorted(MODIFIED.items()):
        check_sha(root, archive_name(name), old)
        require(manifest[name] != old, 'unchanged_modified_file', name)
    go_names = sorted(n for n in REQUIRED if n.endswith('.go'))
    require(len(go_names) == 46, 'unexpected_go_inventory')
    for name in go_names:
        data = safe(root, name).read_bytes()
        require(imports.normalize_import_groups(data, name) == data, 'mixed_import_groups', name)
    contract = 'docs/scavium-faucet/contrato-6572/'
    frozen = {
        'SCAVIUM_Faucet_Impl26_CONTRATO_OWNER_ECONOMICO_Corte6572.md': '9e292cfa66df0207ecba84963f674a98275126c023fac66905d2a7119b7df973',
        'SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json': 'e40d24579d9a8bcc09fc14ce9303f97056cd0ad4c1abe940dfd757b77a0acadd',
        'verify_contract_6572_fixtures.py': 'c095106339432db3055939d3baed45b1ee32bc7009deb0e2e380cbf1005b4078',
    }
    for name, value in frozen.items():
        check_sha(root, contract + name, value)
    check_sha(root, 'cmd/scavium-faucet/internal/ownerintent/testdata/contract6572.json', frozen['SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json'])
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024*1024, 'delta_oversize', DELTA)
    require(json.loads(path.read_text('utf-8'), object_pairs_hook=strict_json.unique_pairs) == expected_delta(manifest),
            'delta_scope_invalid', DELTA)
    with tempfile.TemporaryDirectory(prefix='scavium-6572-shadow-') as tmp:
        history = Path(tmp)/'scavium-netgen'
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get('status') == 'PASS' and result.get('historical_6570_1_shadow') == 'PASS'
                and result.get('historical_chain') == 'PASS', 'historical_6571_replay_failed')
        old, new = inventory(history, '6571'), inventory(root, '6572')
        require(len(old) == 174 and len(new) == 328 and old < new and len(new-old) == 154,
                'functional_inventory_drift')
    return dict(cut=CUT, status='PASS', verified_files=len(manifest),
                historical_6571_shadow='PASS', historical_chain='PASS', historical_audit_prefix='PASS',
                cross_filesystem_safe=True, hardlinks_used=False, remote_side_effects=False,
                go_sources_import_groups_checked=len(go_names), retained_focal_tests=174, additional_focal_tests=154, frozen_contract="PASS")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6572', action='store_true', required=True)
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

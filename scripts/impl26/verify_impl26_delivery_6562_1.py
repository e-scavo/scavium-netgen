#!/usr/bin/env python3
"""Impl26 6562.1: exact bytes after import regrouping, sealed 6562 shadow.

No network, no database writes, and no hardlinks. The original 6562 manifest
and audit prefix are immutable; both historic source bytes and new bytes are
validated before replaying the old verifier on a byte-copied shadow.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6562 as prior

CUT = '6562.1'
MANIFEST = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6562_1.txt'
ORIGINAL_MANIFEST = prior.MANIFEST
ORIGINAL_MANIFEST_SHA = '5bc453b795d5075d5e9719133a779e4e370a00a1428a715669b3665c6cf33c58'
AUDIT = prior.AUDIT
ORIGINAL_AUDIT_BYTES = 2757032
ORIGINAL_AUDIT_SHA = '6ca146ae75803cfd841deb8849bd3598a2ac4c18160111c292b0ddc10e5ac868'
PREFIX = 'docs/scavium-faucet/historical-cuts/6562-1/'

# Pinned, exact allowlist: two archive scripts and six import-regrouped Go files.
# Neither adding a line of code nor altering one of the recorded digests passes.
RECONCILED = {
    'cmd/scavium-faucet/internal/chain/erc20_receipt_6562.go': 'e4d39053e83aada4832c4a9a9c583947e9dec4b6500398fdada560e9b8c99406',
    'cmd/scavium-faucet/internal/chain/erc20_receipt_iter6562_test.go': '2eb84d852b61c46a738529d6b39452c2df93461f9c2afbcd0a631dc5fa8f9b48',
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go': '1c308bc0d00bae90c59c96aa1e267063a1df60a6b15de9546d19b231da7f5711',
    'cmd/scavium-faucet/internal/httpapi/campaign_funding_iter6562_test.go': 'db2af260db0f6c405d14247c79909ee2036bbd4395ed01be51cc817fc2625568',
    'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go': 'df619d48ac990c9953fddf670aceac4a10ad8df288dfdce974f4b738ac3d4c8c',
    'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_iter6562_test.go': '5551652cbd73bfaa897176afeab4a5669498d5d7dffecf204b6518a2b0a651f7',
}
REPAIRED_SCRIPTS = {
    'scripts/impl26/verify_impl26_delivery_6562.py',
    'scripts/impl26/test_verify_impl26_delivery_6562.py',
}
REPLACED = set(RECONCILED) | REPAIRED_SCRIPTS


def archive_name(name):
    return PREFIX + name + '.original.txt'


def overrides():
    return {name: archive_name(name) for name in REPLACED}


REQUIRED = {
    *REPLACED,
    *(archive_name(name) for name in REPLACED),
    ORIGINAL_MANIFEST,
    AUDIT,
    MANIFEST.replace('SHA256_Corte6562_1.txt', 'RECONCILIACION_Corte6562_1.json'),
    'scripts/impl26/verify_impl26_delivery_6562_1.py',
    'scripts/impl26/test_verify_impl26_delivery_6562_1.py',
    'scripts/check-impl26-functional-6562-1.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6562_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6562_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6562_1.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6562_1.log',
}
RECONCILIATION = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_RECONCILIACION_Corte6562_1.json'


def sha_bytes(content):
    return hashlib.sha256(content).hexdigest()


def secure_path(root, name):
    return prior.secure_path(root, name)


def verify_imports_only(old, new):
    """Return true only if byte differences are confined to import grouping.

    This is stricter than compilation or gofmt: all non-import bytes and the
    exact multiset of imported paths must remain unchanged.
    """
    rx = re.compile(rb'(?m)^import \(\n(.*?)^\)\n', re.DOTALL)
    ao = list(rx.finditer(old))
    an = list(rx.finditer(new))
    if len(ao) != 1 or len(an) != 1:
        return False
    a, b = ao[0], an[0]
    if old[:a.start()] != new[:b.start()] or old[a.end():] != new[b.end():]:
        return False
    def entries(chunk):
        return sorted(line.strip() for line in chunk.splitlines() if line.strip())
    return entries(a.group(1)) == entries(b.group(1))


def check_history(root):
    prior.require(prior.sha_file(secure_path(root, ORIGINAL_MANIFEST)) == ORIGINAL_MANIFEST_SHA)
    old = prior.read_manifest(root, ORIGINAL_MANIFEST)
    prior.require(set(old) == {prior.ROOT_PART + key for key in prior.REQUIRED})
    old_audit_key = prior.ROOT_PART + AUDIT
    prior.require(old[old_audit_key] == ORIGINAL_AUDIT_SHA)

    recon = json.loads(secure_path(root, RECONCILIATION).read_text('utf-8'))
    prior.require(recon['cut'] == CUT and recon['old_manifest_sha256'] == ORIGINAL_MANIFEST_SHA)
    prior.require(recon['old_audit_bytes'] == ORIGINAL_AUDIT_BYTES and
                  recon['old_audit_sha256'] == ORIGINAL_AUDIT_SHA)
    prior.require(set(recon['changed']) == REPLACED)

    for name in sorted(REPLACED):
        original = secure_path(root, archive_name(name)).read_bytes()
        current = secure_path(root, name).read_bytes()
        old_sha = old[prior.ROOT_PART + name]
        prior.require(sha_bytes(original) == old_sha)
        prior.require(sha_bytes(current) == recon['changed'][name]['new_sha256'])
        prior.require(recon['changed'][name]['old_sha256'] == old_sha)
        if name in RECONCILED:
            prior.require(sha_bytes(current) == RECONCILED[name])
            prior.require(verify_imports_only(original, current))
        else:
            # Source control scripts may change behavior, but the original
            # byte-exact scripts are preserved and replayed in the old cut.
            prior.require(current != original)
    # The original 6562 delivery must still match in every other component.
    excluded = {old_audit_key, *(prior.ROOT_PART + k for k in REPLACED)}
    for key, expected in old.items():
        if key in excluded:
            continue
        prior.require(prior.sha_file(secure_path(root, key.removeprefix(prior.ROOT_PART))) == expected)

    audit = secure_path(root, AUDIT)
    prior.require(audit.stat().st_size > ORIGINAL_AUDIT_BYTES)
    with audit.open('rb') as f:
        prefix = f.read(ORIGINAL_AUDIT_BYTES)
        suffix = f.read()
    prior.require(sha_bytes(prefix) == ORIGINAL_AUDIT_SHA)
    prior.require(b'6562.1' in suffix)

    # Replay full, unmodified 6562 SHA256 and previous 6561.1 SHA256 history
    # from independent copies, with the exact archived preimages restored.
    names = prior.historical_filenames(root) | prior.REQUIRED | {ORIGINAL_MANIFEST}
    with tempfile.TemporaryDirectory(prefix='scavium-6562-1-history-') as tmp:
        shadow = Path(tmp) / prior.ROOT_PART.rstrip('/')
        shadow.mkdir()
        prior.copy_tree(root, shadow, names, overrides(), ORIGINAL_AUDIT_BYTES)
        prior.require(prior.verify(shadow)['status'] == 'PASS')
    return True


def verify(repo):
    root = Path(repo).resolve()
    # The current 6563 cut has an independently sealed current-source manifest.
    # Historical 6562.1 verification still runs byte-exact on the archived
    # source shadow built by the 6563 checker, where this manifest is absent.
    if (root / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6563.txt').is_file():
        from scripts.impl26 import verify_impl26_delivery_6563 as next_cut
        return next_cut.verify(root)
    prior.require(root.is_dir())
    check_history(root)
    manifest = prior.read_manifest(root, MANIFEST)
    prior.require(set(manifest) == {prior.ROOT_PART + key for key in REQUIRED})
    for name, expected in manifest.items():
        prior.require(prior.sha_file(secure_path(root, name.removeprefix(prior.ROOT_PART))) == expected)
    return {
        'cut': CUT,
        'status': 'PASS',
        'verified_files': len(manifest),
        'import_group_only_reconciled_files': len(RECONCILED),
        'historical_6562_shadow': 'PASS',
        'historical_6561_1_chain': 'PASS',
        'historical_audit_prefix': 'PASS',
        'cross_filesystem_safe': True,
        'remote_side_effects': False,
    }


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--check-cut-6562-1', required=True, action='store_true')
    p.add_argument('--repo', default=str(ROOT))
    args = p.parse_args(argv)
    try:
        result = verify(args.repo)
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            prior.IntegrityError, AssertionError) as err:
        result = {'cut': CUT, 'status': 'FAIL',
                  'reason': '6562.1 SHA256/reconciliation/append-only verification failed',
                  'remote_side_effects': False}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    raise SystemExit(main())

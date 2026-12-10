#!/usr/bin/env python3
"""Impl26 6565: strict delivered bytes, append-only audit and historical replay.

Offline and read-only. Temporary history uses independent shutil.copyfile
copies, never hardlinks. Hash failures identify the relative file and both
hashes; no environment, credentials or raw exceptions are printed.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6562 as core
from scripts.impl26 import verify_impl26_delivery_6562_1 as cut65621
from scripts.impl26 import verify_impl26_delivery_6563 as cut6563
from scripts.impl26 import verify_impl26_delivery_6563_1 as cut65631
from scripts.impl26 import verify_impl26_delivery_6564 as cut6564
from scripts.impl26 import verify_impl26_delivery_6564_1 as previous

CUT = "6565"
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6565.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6565.json"
AUDIT = core.AUDIT
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "f967eb55755b32c922b733f3cc35c12867bd69861f4c8fb731c7ce6085988028"
OLD_AUDIT_BYTES = 2768193
OLD_AUDIT_SHA = "c89988c2f2845d3519ddf906076affab8d9a086ae18da36854c3cdc16851d4fa"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6565/"

# BEGIN SEALED FILE SET 6565
# Exact finalization set; changed only during preparation, never during verification.
EXPECTED_ORIGINAL_SHA = {'Makefile': '66f7eb61bf58cbb1f7e63fae1a6e7122438f1d50d781f96688d3eb5b65ba24f1',
 'cmd/scavium-faucet/.agent/rules.md': '8182c5f3f920a62cb7573c64ea9dda67f50d5182949bcd544f8e7a1e47aeb3b8',
 'cmd/scavium-faucet/internal/app/broadcast_startup_iter2770.go': 'd0f06a5e75a94a8a564fda96f8a086343f4eab628efa8153be38bd12794cd647',
 'cmd/scavium-faucet/internal/app/live_worker_detached_acceptance_6460_test.go': 'da51a75b3ed23321ced2b9e371dab197e01abc64dfa6ee81669a4363523f712f',
 'cmd/scavium-faucet/internal/app/live_worker_sigkill_iter2790_test.go': '7066a6e0dde5090519572af91486f3c9c1ee6b718fb4d227d148a276a8d0c2bd',
 'cmd/scavium-faucet/internal/chain/canonical_rpc_hash_6488_18.go': '63d0353ca2ca9f3c18a5aa377774942a7d6018bb24efc4e6dd8de3d214b50acd',
 'cmd/scavium-faucet/internal/chain/persisted_final_evidence_iter570_test.go': 'f899db7374c47cc1162186fbf9ce518a65f00ea84c62c2159abd8d55102c2586',
 'cmd/scavium-faucet/internal/chain/persisted_final_fence_iter5137_test.go': 'fd2dabe64c3b3e0aadd5df4885d80c03a803b18b041c1d3dd8ad07cee5befce2',
 'cmd/scavium-faucet/internal/chain/persisted_final_receipt_iter5145_test.go': '60b6d28cda3ca1e28124cb2cdc2a7130ff55743e804dd3ab98a913f2f450db73',
 'cmd/scavium-faucet/internal/chain/persisted_payout_reconciliation_iter227_test.go': '5a8a55f0318863837bbbc87003e11e28628468ddc1bd4acbb5ebeba0ace3e95b',
 'cmd/scavium-faucet/internal/chain/persisted_postheight_iter579_test.go': '422987a19a9c80244f72b7fbbaf695ebe3695572495752b1ef0dd52c38cea530',
 'cmd/scavium-faucet/internal/chain/persisted_receipt_metadata_iter735_test.go': '5e255a9647de8e7175a2db434ef4788324a29a381a1fd82284282b4f6f37767d',
 'cmd/scavium-faucet/internal/chain/persisted_receipt_recheck_iter567_test.go': 'cffc6612e2186a196d4e411c5ecabdc6ad07580d8a768e306d5a32dbcf27d91f',
 'cmd/scavium-faucet/internal/chain/signed_final_fence_iter5141_test.go': '507239d1a87fef5c152274100d56526f5f8b995421ae48ca647b51d5e0b0af8e',
 'cmd/scavium-faucet/internal/chain/signed_reconciliation_canonical_iter87_test.go': '096b3b1e625e6940d19871e19b4b3d9051f6faf07b15bc56b242f2bbc3efffad',
 'cmd/scavium-faucet/internal/chain/signed_reconciliation_posthead_iter1456_test.go': '751e6052088a760285af3f3a1acd28163fdd1482091646379a8d95b6c489f903',
 'cmd/scavium-faucet/internal/chain/signed_recovery_recheck_iter699_test.go': '35931ff194927877f488d3ac7f1efc046ca8de49e5e905f7f3a48e5592762391',
 'cmd/scavium-faucet/internal/chain/token_authority_cancellation_iter1117_test.go': 'fd0aba3679fbcbf7a7db668644bf930536883867cef006b96172fe834d897703',
 'cmd/scavium-faucet/internal/chain/token_authority_cancellation_iter1118_test.go': '71e798df8d3839f3eed53a11ddfc45d137f3a0da48f5236f31b83da6828d22c5',
 'cmd/scavium-faucet/internal/chain/token_authority_canonical_iter1012_test.go': '58eabbfaf8190e39b209b80bd1bbfdac65eb16f860028901fb073d6308532d20',
 'cmd/scavium-faucet/internal/chain/token_authority_final_reorg_iter1102_test.go': '017521d7c15a3d3a029c9f5d5f23b37412eadcc23adde26d2929d95edceebb04',
 'cmd/scavium-faucet/internal/chain/token_authority_role_canonical_iter1013_test.go': '193cc20c034bf1a15c808687fd66914b5194b941469f5018e6bfca3756a4859e',
 'cmd/scavium-faucet/internal/chain/watcher.go': '2dfc54793877a797632b69e3f46460d29d873d6a402c12a04f15f8742a05523b',
 'cmd/scavium-faucet/internal/chain/watcher_ownership_rpc_iter2087_test.go': '1f80719cb0ef7eaf2686a32fe1a591a1e9eb9aa1132c19ba01bcd17111453025',
 'cmd/scavium-faucet/internal/chain/watcher_read_failover_6388.go': '17727e27980a106db0600161bdb90737ca29124ea62d84a22740fd6357f96618',
 'cmd/scavium-faucet/internal/chain/watcher_read_failover_6388_test.go': 'c926733aad73e2f928238021c9a2d6f6c8297d34613b10676534aefef2e38fd8',
 'cmd/scavium-faucet/internal/chain/watcher_rpc_cancellation_iter672_test.go': 'fb629928920c6cdab8f8794c32f3ec21b6722d09b3655cdce35047f5e9d41fe3',
 'cmd/scavium-faucet/internal/chain/watcher_rpc_failstop_iter669_test.go': 'b03610b31b88fc6312518364e5bd3f530d8b1ed917f53b6cc2652f7f62503507',
 'cmd/scavium-faucet/internal/chain/watcher_rpc_malformed_iter675_test.go': '9bb17f03e8c1550bb571645d6a0151f70a3cd6f2691187e2dd7da66f7f7cd09a',
 'cmd/scavium-faucet/internal/chain/watcher_test.go': '917c0dc1cfdba1c9c95840949259c6ba77921efb5569ea06e0228fa500111bf6',
 'cmd/scavium-faucet/internal/funding/service.go': 'a0bcae8f9aac3f54a34f9218010bbe96437d5e9f343a197ba1d40bd8d4428f5a',
 'cmd/scavium-faucet/internal/funding/verify.go': '7619517d0f4bd5c4ee167da2efd3328df866e0708df7adf0029814a3c0dba379',
 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go': 'acf9f09f375eb99d9d6a16dbef28e35234a4bb55d6b60d1868488765f59d5548',
 'cmd/scavium-faucet/internal/store/sqlite/authority_commit_rpc_iter4963_test.go': '55ead74b638f5bda3543fd099b1626ea62cdc11ebd804dca40a992cf4339ba68',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_fenced_takeover_iter3256_test.go': 'd17d6e32bd3812c1211fd4753444116c5145e41dd2f0c7ff10967e3cc70f24c4',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_finality_recheck_iter3865_test.go': 'c970c34e5be5f41a6de259efd8567225fe0b9b13f3ca7db7c1ec3c77c387c1d6',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_release_postdelete_canonical_iter3880_test.go': 'df8d030c3c593e448e58638cf3619fcd1b2bc9211fd24a88bd83c2d7f3de9387',
 'cmd/scavium-faucet/internal/store/sqlite/broadcast_reorg_identity_iter2738_test.go': '0b29f400b57b99c1fa34bfd044c5ed3ebe266ded06c7472b72d64da2ba4b9f51',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_mid_rpc_cancel_iter823_test.go': '3b7eb4832627974230891012214543f9a7d8cd0224454895f58c98407e78176c',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_post_inspection_cancel_iter824_test.go': '58e4ec025c2c62a04fafbb5cba9ec5cd4f366cc8a4f5dbbdfbb9c0a3c30235ba',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_second_read_fault_iter829_test.go': '1ec8fd17ef35f2dfc9d3d1f2108e449195594fa9cde98d6d6b2799a42e4405f2',
 'cmd/scavium-faucet/internal/store/sqlite/recovery_rpc_process_crash_iter941_test.go': '5f9fa0fc6ab553d8ef312dfaa1af597a87c1dbb64d45590431e73588ff69c00d',
 'cmd/scavium-faucet/internal/store/sqlite/signed_reconciliation_integration_iter86_test.go': 'fa62f86320d31d927cb58745a97bd5473485c5b064aa767469f77bfedb1aadca',
 'cmd/scavium-faucet/internal/store/sqlite/signed_reconciliation_sameheight_iter91_test.go': 'a11017155c7d33161b65ce1cfc782ca4db5df517da9c2144ef2d178bc200d769',
 'cmd/scavium-faucet/maintenance/recovery-inspect/detached_journal_6444.go': '6b04b2b2c430e6524c325a0949399b8bae718f4ce4e3c6dfa0733e2c7d644e00',
 'cmd/scavium-faucet/maintenance/recovery-inspect/rpc_corroboration_6419.go': 'b859c03377732fecdf4ec2c640400b99f196ad429d9236d3471bb86dd3830af0',
 'cmd/scavium-faucet/recover/main.go': '86721fa150f4cf818b9851abd45baa0340b72eeae4a9d6487907c4636d85adb6',
 'scripts/impl26/verify_impl26_delivery_6564_1.py': '874a10f58947ed0d141b462502a0de1096b3773f3fc9f140e6ece3adc603175b'}
NEW_FILES = set(('cmd/scavium-faucet/internal/app/broadcast_canonical_6565_test.go',
 'cmd/scavium-faucet/internal/app/canonical_fixture_adapters_6565_test.go',
 'cmd/scavium-faucet/internal/canonicalrpc/published_block_6565.go',
 'cmd/scavium-faucet/internal/canonicalrpc/published_block_6565_test.go',
 'cmd/scavium-faucet/internal/chain/canonical_capability_6565_test.go',
 'cmd/scavium-faucet/internal/chain/canonical_fixture_adapters_6565_test.go',
 'cmd/scavium-faucet/internal/funding/canonical_fixture_iter6565_test.go',
 'cmd/scavium-faucet/internal/funding/diagnostic_iter6565.go',
 'cmd/scavium-faucet/internal/funding/diagnostic_iter6565_test.go',
 'cmd/scavium-faucet/internal/funding/testdata/sctest1_deposit_observed_6565.json',
 'cmd/scavium-faucet/internal/funding/verify_iter6565_test.go',
 'cmd/scavium-faucet/internal/httpapi/canonical_fixture_iter6565_test.go',
 'cmd/scavium-faucet/internal/httpapi/funding_canonical_iter6565_test.go',
 'cmd/scavium-faucet/internal/httpapi/funding_diagnostic_iter6565.go',
 'cmd/scavium-faucet/internal/store/sqlite/canonical_fixture_adapters_6565_test.go',
 'cmd/scavium-faucet/maintenance/recovery-inspect/published_canonical_6565_test.go',
 'cmd/scavium-faucet/recover/published_genesis_6565_test.go',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6565.json',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CANONICALITY_AUDIT_Corte6565.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6565.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6565.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6565.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6565.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6565.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_CANONICALITY_Corte6565.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6565.md',
 'scripts/check-impl26-functional-6565.sh',
 'scripts/impl26/canonicalguard/main.go',
 'scripts/impl26/canonicalguard/main_test.go',
 'scripts/impl26/focused_canonical_6565.json',
 'scripts/impl26/test_verify_impl26_delivery_6565.py',
 'scripts/impl26/verify_impl26_delivery_6565.py'))
# END SEALED FILE SET 6565
MODIFIED = set(EXPECTED_ORIGINAL_SHA)
REQUIRED = MODIFIED | NEW_FILES | {AUDIT} | {
    ARCHIVE_PREFIX + name + ".original.txt" for name in MODIFIED
}


class IntegrityError(core.IntegrityError):
    """Only bounded, non-sensitive delivery metadata may enter diagnostics."""
    def __init__(self, kind, path=None, expected=None, actual=None):
        self.details = {"condition": kind}
        if path is not None:
            self.details["path"] = path
        if expected is not None:
            self.details["expected_sha256"] = expected
        if actual is not None:
            self.details["actual_sha256"] = actual
        super().__init__(json.dumps(self.details, sort_keys=True))


def require(ok, kind, path=None):
    if not ok:
        raise IntegrityError(kind, path)


def safe(root, name):
    # Reject symlinks in every component, including an in-tree directory link.
    valid = (isinstance(name, str) and bool(name)
             and re.fullmatch(r"[A-Za-z0-9_.\-/]+", name) is not None
             and not name.startswith("/")
             and all(part not in ("", ".", "..") for part in name.split("/")))
    require(valid, "invalid_relative_path")
    path = root
    for part in name.split("/"):
        path = path / part
        require(not path.is_symlink(), "symlink_forbidden", name)
    require(path.is_file(), "file_missing", name)
    require(path.resolve().is_relative_to(root), "path_outside_repository", name)
    return path


def digest(data):
    return hashlib.sha256(data).hexdigest()


def check_sha(root, name, expected):
    actual = core.sha_file(safe(root, name))
    if actual != expected:
        raise IntegrityError("sha256_mismatch", name, expected, actual)
    return actual


def archive_name(name):
    return ARCHIVE_PREFIX + name + ".original.txt"


def read_manifest(root):
    path = safe(root, MANIFEST)
    require(path.stat().st_size <= 1024 * 1024, "manifest_too_large", MANIFEST)
    rows = {}
    for line in path.read_text("utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        parsed = re.fullmatch(r"([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_.\-/]+)", line)
        require(parsed is not None, "manifest_line_invalid", MANIFEST)
        expected, key = parsed.groups()
        name = key.removeprefix(core.ROOT_PART)
        require(key not in rows, "manifest_entry_duplicate", MANIFEST)
        require(name in REQUIRED, "manifest_entry_unexpected", MANIFEST)
        rows[key] = expected
    require(set(rows) == {core.ROOT_PART + name for name in REQUIRED},
            "manifest_entries_incomplete", MANIFEST)
    return rows


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        require(key not in result, "delta_duplicate_key", DELTA)
        result[key] = value
    return result


def historical_names(root):
    cuts = (core, cut65621, cut6563, cut65631, cut6564, previous)
    names = core.historical_filenames(root) | {AUDIT}
    for cut in cuts:
        names.update(cut.REQUIRED)
        names.add(cut.MANIFEST)
    return names


def all_verification_names(root):
    """Bounded input set for isolated negative and cross-device test fixtures."""
    return historical_names(root) | REQUIRED | {MANIFEST}


def copy_files(root, out, names, overrides=None, audit_limit=None):
    overrides = overrides or {}
    for name in sorted(names):
        source = safe(root, overrides.get(name, name))
        target = out / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if name == AUDIT and audit_limit is not None:
            with source.open("rb") as inp, target.open("wb") as dst:
                dst.write(inp.read(audit_limit))
        else:
            shutil.copyfile(source, target)


def verify(root):
    root = Path(root).resolve()
    require(root.is_dir(), "repository_missing")
    values = read_manifest(root)
    for key, expected in sorted(values.items()):
        check_sha(root, key.removeprefix(core.ROOT_PART), expected)
    check_sha(root, OLD_MANIFEST, OLD_MANIFEST_SHA)
    for name, expected in sorted(EXPECTED_ORIGINAL_SHA.items()):
        check_sha(root, archive_name(name), expected)
        require(safe(root, name).read_bytes() != safe(root, archive_name(name)).read_bytes(),
                "modified_file_unchanged", name)

    delta_file = safe(root, DELTA)
    require(delta_file.stat().st_size <= 1024 * 1024, "delta_too_large", DELTA)
    delta = json.loads(delta_file.read_text("utf-8"), object_pairs_hook=unique_object)
    require(set(delta) == {"cut", "base", "base_manifest_sha256", "base_audit_bytes",
                           "base_audit_sha256", "changed", "new_files"},
            "delta_fields_invalid", DELTA)
    require(delta["cut"] == CUT and delta["base"] == "6564.1", "delta_cut_invalid", DELTA)
    require(delta["base_manifest_sha256"] == OLD_MANIFEST_SHA
            and delta["base_audit_bytes"] == OLD_AUDIT_BYTES
            and delta["base_audit_sha256"] == OLD_AUDIT_SHA,
            "delta_history_invalid", DELTA)
    require(set(delta["changed"]) == MODIFIED, "delta_changed_set_invalid", DELTA)
    require(isinstance(delta["new_files"], list)
            and len(delta["new_files"]) == len(NEW_FILES)
            and set(delta["new_files"]) == NEW_FILES,
            "delta_new_set_invalid", DELTA)
    for name, expected in sorted(EXPECTED_ORIGINAL_SHA.items()):
        require(delta["changed"][name] == {
            "previous": expected,
            "current": values[core.ROOT_PART + name],
            "archive": archive_name(name),
        }, "delta_file_invalid", name)

    with safe(root, AUDIT).open("rb") as file:
        prefix = file.read(OLD_AUDIT_BYTES)
        suffix = file.read()
    require(len(prefix) == OLD_AUDIT_BYTES and digest(prefix) == OLD_AUDIT_SHA,
            "audit_prefix_changed", AUDIT)
    require(suffix.startswith(b"\n") and b"Corte 6565" in suffix,
            "audit_append_missing", AUDIT)

    overrides = {name: archive_name(name) for name in MODIFIED}
    with tempfile.TemporaryDirectory(prefix="scavium-6565-history-") as temp:
        shadow = Path(temp) / "scavium-netgen"
        shadow.mkdir()
        copy_files(root, shadow, historical_names(root), overrides, OLD_AUDIT_BYTES)
        require(previous.verify(shadow)["status"] == "PASS", "historical_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(values),
        "historical_6564_1_shadow": "PASS", "historical_chain": "PASS",
        "historical_audit_prefix": "PASS", "hardlinks_used": False,
        "cross_filesystem_safe": True, "remote_side_effects": False,
        "operator_go_timeout_default": "180s",
        # Preserves the historical test/API field; the prior replay above
        # verifies the exact three timeout-only changes in cut 6564.1.
        "timeout_changes_reconciled": 3,
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6565", required=True, action="store_true")
    parser.add_argument("--repo", default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
        code = 0
    except IntegrityError as error:
        result = {"cut": CUT, "status": "FAIL", "diagnostic": error.details,
                  "remote_side_effects": False}
        code = 1
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            core.IntegrityError, AssertionError):
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        code = 1
    print(json.dumps(result, indent=2, sort_keys=True))
    return code


if __name__ == "__main__":
    raise SystemExit(main())

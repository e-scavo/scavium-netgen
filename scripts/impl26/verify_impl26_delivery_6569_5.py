#!/usr/bin/env python3
"""Impl26 6569.5: classified warning cleanup, immutable history and independent copies.

Offline and read-only. Replaying the complete 6569.4 verification chain is
mandatory; no command-line or function option skips historical verification.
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
from scripts.impl26 import verify_impl26_delivery_6569_4 as previous

CUT = "6569.5"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.5.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.5.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569.5/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "64becd7578e03da31b1486871fb92ed818faa6be1ded353c066004b739410f84"
OLD_AUDIT_BYTES = 2794372
OLD_AUDIT_SHA = "69bbeff72378a7fa9ee9374906bd72e95a0167b22d60e533bf8b96a84d34f6a5"

# Finalized from the immutable operator 6569.4 base before the delivery seal.
# Runtime verification never discovers or accepts new inventory/hashes.
INVENTORY_SEALED = True
EXPECTED_ORIGINAL_SHA = {
    "cmd/scavium-faucet-v0/main.go": "7236ac337f1a70ce4f79fe1dcb04b52b5942b173658711e4d17e4416bcf518f2",
    "cmd/scavium-faucet/.agent/commands.md": "8c5636c016b0c619b0b5dfa66d55cb746db4caf59f5cd9e0a0ba2173733d2689",
    "cmd/scavium-faucet/.agent/rules.md": "328faca57c3ec83055a589bd9210a0cae7021b6c1997b3dae58b2c3dec1d758a",
    "cmd/scavium-faucet/internal/admin/owner_authority_iter4677_test.go": "4abd693ac2110f29ce1e01e73363afb45b9cc3c66b265610c5b9733978dc37db",
    "cmd/scavium-faucet/internal/admin/owner_campaign_key_fallback_iter4168_test.go": "232a9c26c0e51bf6f689f10ab42c42c1ca4299e6d10df612a9224072028c88d3",
    "cmd/scavium-faucet/internal/app/live_startup_barrier_rpc_error_iter3422_test.go": "5ca32d3d3d5a2515bc7e6c0d6d0c929c954a62bbdfda817ffff9892a926e8c84",
    "cmd/scavium-faucet/internal/app/live_worker_preflight_iter3403_test.go": "ec2edd9a9e7fb2c0b11ad7c5f81ac27852b9b4143a76b13cef5d8360dfbee5ce",
    "cmd/scavium-faucet/internal/chain/watcher_inventory_fence_iter2131_test.go": "57bdb8981df4a8cc688e24c59c935673ecd8a317c28e7466013da2dd12a7ceb6",
    "cmd/scavium-faucet/internal/chain/watcher_read_cycle_6488_29_test.go": "f1f09985e1ebe450334d187ae8fa8218cd60ac8fc3c735e4e040a71556c5548c",
    "cmd/scavium-faucet/internal/chain/watcher_test.go": "88b94ca3ecd7f9fb833115e24ec8d6df8ab3647c29b1215c9a9d8f02ce99067f",
    "cmd/scavium-faucet/internal/faucet/claim_canonical_entry_iter3702_test.go": "c27aa1f719eaf5392af9205d3a6dbd582e6ed605a309fdc4106d80fad55172ac",
    "cmd/scavium-faucet/internal/faucet/parity_cancellation_iter1912_1915_test.go": "881dbe6c03dd2e0156c88407035ba6a5a3d12ee69c0570eb5da0de98a7fa931f",
    "cmd/scavium-faucet/internal/faucet/parity_config_iter1890_test.go": "06f6d72b14843fd6dc89473a4d290e6e1e6d9cbf56edaae259db0bf19e9eefc9",
    "cmd/scavium-faucet/internal/faucet/parity_timestamp_iter1893_test.go": "3039e0188dbb535bef4e1f672342fb7cebe357bfc5850d50625506be269f4b09",
    "cmd/scavium-faucet/internal/httpapi/campaign_process_disable_iter4895_test.go": "111f6da0a3b648fd827b586e96844ff9a472094b8d0a9725763303477cbfb9a4",
    "cmd/scavium-faucet/internal/httpapi/campaign_process_iter4892_test.go": "42d8064787ebb1389ceda098d9e7180d2ff0b02f8d6ea4d6d183260da031ed1e",
    "cmd/scavium-faucet/internal/httpapi/owner_campaign_crypto_sqlite_iter3941_test.go": "53675297f0f8b9c8e72d7d8d4165fce96f6b63992675b9a0ce3a73b4893d312d",
    "cmd/scavium-faucet/internal/httpapi/owner_campaign_key_signed_iter4164_test.go": "902a6e19b35ed0d6c94d131020a4ce31d44ef31244d9b3f0930bb404027022b8",
    "cmd/scavium-faucet/internal/httpapi/verified_activation_parallel_iter4381_test.go": "41dd50f9ec640bcc23b8696f85e8a5f66a7dc8ff2926ce05fd3697decf6eb73a",
    "cmd/scavium-faucet/internal/revocationauthority/authorization_noncharacter_iter5468_test.go": "be1f0ec88258c263ee19c2e4fc76249269b9756b9382930772b8ac8e0ce873ae",
    "cmd/scavium-faucet/internal/store/sqlite/ack_cancel_reopen_iter2440_test.go": "fe3fd2ebbb5a55c47110a356a4e93386bb0b5504eb0286e5f65066e63887f2c2",
    "cmd/scavium-faucet/internal/store/sqlite/ack_postcommit_reopen_iter2441_test.go": "1d5f5cf8ab7e777f85bc4426c0b3b228ad1d866adfbb97ef542a96003660a583",
    "cmd/scavium-faucet/internal/store/sqlite/ack_precommit_contention_iter2308_test.go": "83535bf40fc8e9b614118da6f9a6822772fe089c2edfdd3c5c30a92a27ecb734",
    "cmd/scavium-faucet/internal/store/sqlite/ack_race_iter2113_test.go": "40d2c6694dbf54c9ce3ff4ba3668f55c8631beefdfa39a6765e1d7f3aad39daf",
    "cmd/scavium-faucet/internal/store/sqlite/ack_replay_restart_iter2112_test.go": "cc5989075a04c3f487d73964b3086693ca4a0f97206d4f7cf3feb6bb8ec3a1d2",
    "cmd/scavium-faucet/internal/store/sqlite/ack_successor_replay_iter2115_test.go": "0f3635473035a448fedd02ce72b8e518500468fd02895a65b0fa25a2b082f8c0",
    "cmd/scavium-faucet/internal/store/sqlite/admin_claim_fence_iter1048_test.go": "4e838adc9505238c8ad3ac5e3756ea16d5c4c3257546b9ab4cf8f7cb67e4a49c",
    "cmd/scavium-faucet/internal/store/sqlite/approval_campaign_scopes_iter3358_test.go": "e183914bbd8a9370647a16eee86b9ab48138bee67dd604146f8072e50768de4e",
    "cmd/scavium-faucet/internal/store/sqlite/approval_cross_restart_integrity_iter3594_test.go": "0838928c59c26ab7ed1c817eae1dc45a69e773a82fac88bde4177097f9fba387",
    "cmd/scavium-faucet/internal/store/sqlite/approval_cross_writer_boundary_iter3585_test.go": "445c82c68f6b32c75bf54b9fc9b9dbc246a99592a3002e618d10a35a4cc7d042",
    "cmd/scavium-faucet/internal/store/sqlite/approval_invite_rollback_iter3363_test.go": "a854416b485058c387adffddf05a2ad91ab79fa87744c671705538808ad5f4a2",
    "cmd/scavium-faucet/internal/store/sqlite/authority_activation_key_iter4337_test.go": "72aefa3e4b74d02f5686b52e595cf01c1e5b134359aa0213067121339ff647e5",
    "cmd/scavium-faucet/internal/store/sqlite/authority_atomic_failure_iter4909_test.go": "d534013813d83a1516538f0c109efa06b256f4875f9f7129a35d33e66e611063",
    "cmd/scavium-faucet/internal/store/sqlite/authority_signed_history_iter851_test.go": "f814bf50e5a7c068359a98f32ebc1bcb1953816debf9fd59dcde5671b6f3592c",
    "cmd/scavium-faucet/internal/store/sqlite/blocklist_key_iter4224_test.go": "4e526525c318043a7b4df5044b1802a5113ad95c3634317c9addf0f92b49185a",
    "cmd/scavium-faucet/internal/store/sqlite/campaign_excluded_amount_iter3545_test.go": "7f5c13cdb235f6b018978341f56c243eda9d52c170f4c4bf9478cffc55c69743",
    "cmd/scavium-faucet/internal/store/sqlite/claim_accounting_integrity_iter3687_test.go": "1bbe0cbac6ac73134a48ea890409e0f7adaa277713d03acb18b8cb51d325a27b",
    "cmd/scavium-faucet/internal/store/sqlite/claim_accounting_priority_iter3681_test.go": "ecaaeee80a9e928416d928a771ef4f60383939b85f22e19a1e07057939cb454f",
    "cmd/scavium-faucet/internal/store/sqlite/claim_budget_predicate_iter3538_test.go": "6a4ab517c18e4ee794114b1397fbf31fbddc1392379f5dc7b09930143304657c",
    "cmd/scavium-faucet/internal/store/sqlite/claim_crosshandle_budget_iter1657_test.go": "dcfc60db52b47c7fde94beed1abbb1ddeb48c84ebcb43c3f4e064214fa56f6fc",
    "cmd/scavium-faucet/internal/store/sqlite/claim_crosshandle_iter1656_test.go": "4cb4b8d1a8eec6e2ca882bb966a14584bc8753f452006b28d128d67ede865a36",
    "cmd/scavium-faucet/internal/store/sqlite/claim_restart_iter1658_test.go": "398e6de5a7d4f0dba486682fffe85a42c541555ddea26b0d552b04f06ec19c74",
    "cmd/scavium-faucet/internal/store/sqlite/invitation_zero_timestamp_iter3556_test.go": "5c2de7de015b9099ea9bfe20b700bc0fa9ad6f22846863006ec175811fa42bb6",
    "cmd/scavium-faucet/internal/store/sqlite/owner_campaign_request_key_iter4145_test.go": "0403b5c981a10fb52fc129106d62c1087c3cd793e8349a12808a97d8b998b114",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_fence_process_iter795_test.go": "cf58bef5984c169e82557e5f26f8e7db66bc3d3df260338770d99e448aa43510",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_multiprocess_iter2331_test.go": "cffd3796745c600e56e26b4f9041ac1f8b7d747c050d2aadd0c4a8988a544438",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_operator_adversarial_iter1869_test.go": "8ca9a8c3efc0e98fe484252b270b09f95ab81e287c43fbf907fe5b8bbd26d2fa",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_operator_handoff_iter2225_test.go": "750b82cc2a585df7ea9d5ef0685e4d3f57657af336f32633f404d8f07e08b651",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_reservation_gate_iter917_test.go": "c633a2cb6efdfc604b9088b46b9b608cdcb4ff061c1acd2a3f2004e56e02eb66",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_resolution_process_iter5157_test.go": "d9f09d1ff3f4ddddbfca72a9d4da7f713b204c50b4ab2dc4bb94f296aba57c82",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_restart_lifecycle_iter2391_test.go": "6853b2ea7f0649e6efbb43b034634d3152081c11a5e6f0140a2c461543b07cac",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_restart_matrix_iter2315_test.go": "06b5e856a5ebdfd8e31edebccfef97141563a99509bcb6d467b38ac4b68c2fba",
    "cmd/scavium-faucet/internal/store/sqlite/reconciliation_writer_crash_iter5172_test.go": "2a71fcd84fdbe8e9006476ea0d429c3eeda51818ab2c5988869565f2224fa05a",
    "cmd/scavium-faucet/internal/store/sqlite/recovery_campaign_snapshot_iter1046_test.go": "de4d66a8b16cb0429c3c413f7b12b5f29a005f1fa0ac8fc9fe68119e876b28c5",
    "cmd/scavium-faucet/internal/store/sqlite/registration_activation_lifecycle_iter1163_test.go": "9ae26e6160e5af7948df1cc8fb108a8bb2b0db6473e32f98f5eebebe4f7af83d",
    "cmd/scavium-faucet/internal/store/sqlite/registration_review_concurrent_iter1165_test.go": "275e4573a72f7ec039175b81d8adf0367017af762633a16f810958d3ccb502cf",
    "cmd/scavium-faucet/internal/store/sqlite/registration_review_recovery_iter4309_test.go": "4e55364d90656fc14df856d777f7c7f51b6e5a0d2d6f69f0afdc8f1932d56f86",
    "cmd/scavium-faucet/internal/store/sqlite/registration_review_rollback_iter1164_test.go": "e3b5efd07ed6da187da72ba9304a57758fa546100d9f10f929618be309681b5e",
    "cmd/scavium-faucet/internal/store/sqlite/signed_prepare_restart_iter2104_test.go": "c9edb95f5afa1db42544c1dab335094c286e576eca3e718d742b29df5ac35379",
    "cmd/scavium-faucet/internal/store/sqlite/terminal_observed_missing_iter2032_test.go": "a851abdbd68d929c36821ca7e53cdcb65c5ac08ac7bf6f666e8c3c04b0ef6e5b",
    "cmd/scavium-faucet/internal/store/sqlite/terminal_observed_stale_iter2033_test.go": "af7cbd070f0af1b7890327976c14246dfcaefb6ccf07d54c88de4a8b7a897f8b",
    "cmd/scavium-faucet/internal/store/sqlite/token_create_canonical_iter4525_test.go": "65ec5b94bbd8a8597f2eadb5cac6f51df9d9322e302a0bd0f3b312bc759f3deb",
    "cmd/scavium-faucet/internal/store/sqlite/token_rollback_iter4627_test.go": "14a2d14899a76e42ec023215b3e38316dbad19a1f5f331c2bd8381ce1d2c9d74",
    "cmd/scavium-faucet/internal/store/sqlite/token_update_canonical_iter4526_test.go": "72fade5827a428ae18445c833943d510ba51f993cb0ae0f80fc5212c6bd9e2c1",
    "cmd/scavium-faucet/internal/store/sqlite/watcher_journal_metadata_iter657_test.go": "50001ec067f001d5c47d6c00fddafd379b6325a837b024cae2f45ceffabc9747",
    "cmd/scavium-faucet/internal/worker/worker_clock_timezone_iter3143_test.go": "59131c24dc9a4ca469fb0d4a6e892521540a0bc7f8ad57a4fef475cff98dfb08",
    "cmd/scavium-faucet/internal/worker/worker_shutdown_error_iter390_test.go": "4ec1ad4ced0495ac67de0c891a73f31c187326ef71d0ae0645831ae0ffcc1354",
    "cmd/scavium-faucet/maintenance/check-various/main.go": "07c37075e6d4065dfdbb6eea0f29fd62be212b413f03da71c6e7d3edf062debe",
    "cmd/scavium-faucet/maintenance/recovery-inspect/detached_cli_http_6448_test.go": "70f8b31ceb2eef0a0e6cc51deda0f9a540e4191b90db951a9ed8b76d7c802048",
    "cmd/scavium-faucet/maintenance/recovery-inspect/rpc_http_6423_test.go": "00b84aafbe5a8107ab17486454165276388f5c5fe0e35e5832e034e10b4db38a",
    "cmd/scavium-faucet/maintenance/rpc-rehearsal/transport_6361_test.go": "952822099ade2d37e4de93ad2cf314f22414ce1ca2e0cec20dea009dd46fd76b"
}
NEW_FILES = {
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AST_REVIEW_Corte6569.5.json",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_WARNINGS_Corte6569.5.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.5.json",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.5.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6569.5.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6569.5.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6569.5.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.5.log",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.5.md",
    "scripts/check-impl26-functional-6569.5.sh",
    "scripts/impl26/focused_go_runner_6569_5.py",
    "scripts/impl26/focused_go_selection_6569_5.json",
    "scripts/impl26/test_verify_impl26_delivery_6569_5.py",
    "scripts/impl26/test_verify_warnings_6569_5.py",
    "scripts/impl26/verify_impl26_delivery_6569_5.py",
    "scripts/impl26/verify_warnings_6569_5.py",
    "scripts/impl26/warnings_inventory_6569_5.json",
}
MODIFIED = set(EXPECTED_ORIGINAL_SHA)
REQUIRED = MODIFIED | NEW_FILES | {AUDIT} | {
    ARCHIVE_PREFIX + name + ".original.txt" for name in MODIFIED
}


class IntegrityError(Exception):
    def __init__(self, condition, path=None, expected=None, actual=None):
        self.details = {"condition": condition}
        if path is not None:
            self.details["path"] = path
        if expected is not None:
            self.details["expected_sha256"] = expected
        if actual is not None:
            self.details["actual_sha256"] = actual
        super().__init__(json.dumps(self.details, sort_keys=True))


def require(condition, reason, path=None):
    if not condition:
        raise IntegrityError(reason, path)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def relative_name(name):
    require(isinstance(name, str) and bool(name) and
            re.fullmatch(r"[A-Za-z0-9_./-]+", name) is not None and
            not name.startswith("/") and
            all(part not in ("", ".", "..") for part in name.split("/")),
            "invalid_relative_path", name if isinstance(name, str) else None)
    return name


def safe(root, name):
    relative_name(name)
    path = root
    for component in name.split("/"):
        path = path / component
        require(not path.is_symlink(), "symlink_forbidden", name)
    require(path.is_file(), "file_missing", name)
    require(path.resolve().is_relative_to(root), "path_outside_repository", name)
    return path


def check_sha(root, name, expected):
    actual = digest(safe(root, name).read_bytes())
    if actual != expected:
        raise IntegrityError("sha256_mismatch", name, expected, actual)
    return actual


def archive_name(name):
    return ARCHIVE_PREFIX + name + ".original.txt"


def unique_pairs(items):
    result = {}
    for key, value in items:
        require(key not in result, "duplicate_json_key", DELTA)
        result[key] = value
    return result


def read_manifest(root):
    path = safe(root, MANIFEST)
    require(path.stat().st_size <= 1024 * 1024, "manifest_oversize", MANIFEST)
    values = {}
    for line in path.read_text("utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        match = re.fullmatch(r"([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_./-]+)", line)
        require(match is not None, "manifest_invalid", MANIFEST)
        expected, prefixed = match.groups()
        name = relative_name(prefixed.removeprefix("scavium-netgen/"))
        require(prefixed not in values, "manifest_duplicate", MANIFEST)
        require(name in REQUIRED, "manifest_extra", name)
        values[prefixed] = expected
    require(set(values) == {"scavium-netgen/" + path for path in REQUIRED},
            "manifest_incomplete", MANIFEST)
    return values


def historical_names(root):
    return previous.all_verification_names(root)


def all_verification_names(root):
    return historical_names(root) | REQUIRED | {MANIFEST}


def copy_history(root, destination):
    # No hardlinks: a cross-filesystem replay and its mutations cannot affect
    # the operator's current files. Only the exact verifier inventory is copied.
    for name in sorted(historical_names(root)):
        source = safe(root, archive_name(name) if name in MODIFIED else name)
        target = destination / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if name == AUDIT:
            with source.open("rb") as inp, target.open("wb") as out:
                out.write(inp.read(OLD_AUDIT_BYTES))
        else:
            shutil.copyfile(source, target)


def read_delta(root):
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024 * 1024, "delta_oversize", DELTA)
    try:
        delta = json.loads(path.read_text("utf-8"), object_pairs_hook=unique_pairs)
    except (ValueError, UnicodeError) as error:
        raise IntegrityError("delta_json_invalid", DELTA) from error
    require(isinstance(delta, dict) and set(delta) == {
        "cut", "base", "base_manifest_sha256", "base_audit_bytes",
        "base_audit_sha256", "changed", "new_files",
    }, "delta_fields_invalid", DELTA)
    return delta


def verify(root=ROOT):
    root = Path(root).resolve()
    require(root.is_dir(), "repository_missing")
    require(INVENTORY_SEALED and bool(EXPECTED_ORIGINAL_SHA) and bool(NEW_FILES),
            "delivery_inventory_not_sealed")
    require(MODIFIED == set(EXPECTED_ORIGINAL_SHA), "unexpected_modified_scope")
    manifest = read_manifest(root)
    for prefixed, expected in sorted(manifest.items()):
        check_sha(root, prefixed.removeprefix("scavium-netgen/"), expected)
    check_sha(root, OLD_MANIFEST, OLD_MANIFEST_SHA)
    for name, expected in sorted(EXPECTED_ORIGINAL_SHA.items()):
        check_sha(root, archive_name(name), expected)
        require(safe(root, name).read_bytes() != safe(root, archive_name(name)).read_bytes(),
                "changed_file_unchanged", name)
    delta = read_delta(root)
    require(delta["cut"] == CUT and delta["base"] == "6569.4" and
            delta["base_manifest_sha256"] == OLD_MANIFEST_SHA and
            delta["base_audit_sha256"] == OLD_AUDIT_SHA and
            type(delta["base_audit_bytes"]) is int and
            delta["base_audit_bytes"] == OLD_AUDIT_BYTES,
            "delta_history_invalid", DELTA)
    require(isinstance(delta["changed"], dict) and
            set(delta["changed"]) == MODIFIED and
            delta["new_files"] == sorted(NEW_FILES), "delta_files_invalid", DELTA)
    for name, original in sorted(EXPECTED_ORIGINAL_SHA.items()):
        require(delta["changed"][name] == {
            "previous": original,
            "current": manifest["scavium-netgen/" + name],
            "archive": archive_name(name),
        }, "delta_changed_invalid", name)
    with safe(root, AUDIT).open("rb") as file:
        prefix = file.read(OLD_AUDIT_BYTES)
        suffix = file.read()
    require(len(prefix) == OLD_AUDIT_BYTES and digest(prefix) == OLD_AUDIT_SHA,
            "audit_history_mutated", AUDIT)
    require(suffix.startswith(b"\n\n## Corte 6569.5"), "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6569.5-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get("status") == "PASS" and
                result.get("historical_6569_3_shadow") == "PASS" and
                result.get("historical_chain") == "PASS",
                "historical_6569_4_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6569_4_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS", "hardlinks_used": False,
        "cross_filesystem_safe": True, "remote_side_effects": False,
        "operator_go_timeout_default": "600s",
        "operator_go_build_timeout_default": "600s",
        "go_timeout_scope": "one_top_level_and_all_subtests",
        "payload_scope": "classified_static_findings_and_scoped_formatting",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6569.5", action="store_true", required=True)
    parser.add_argument("--repo", default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
        code = 0
    except IntegrityError as error:
        result = {"cut": CUT, "status": "FAIL", "diagnostic": error.details,
                  "remote_side_effects": False}
        code = 1
    except Exception:
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        code = 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return code


if __name__ == "__main__":
    raise SystemExit(main())

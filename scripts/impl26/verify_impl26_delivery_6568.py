#!/usr/bin/env python3
"""Impl26 6568: ERC20 ACK, funded settlement and read-only recovery integrity.

Read-only, offline, immutable hashes, independent copyfile history. No hardlink
and no environment, wallet proof, tx hash or URL contents in diagnostics.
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
from scripts.impl26 import verify_impl26_delivery_6567 as previous

CUT = "6568"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6568.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6568.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6568/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "6c3edd7d4e3904b4ea6b7ff3601086f40708f30b835fa213ffc111173a74bd4a"
OLD_AUDIT_BYTES = 2778683
OLD_AUDIT_SHA = "cbea019870dde6c615d6afe18aa9d583aecb90ad45588cf35c26cdd5739dc2ce"

# BEGIN SEALED FILE SET 6568
# Closed inventory fixed at preparation, never learned from operator changes.
SEALED_FILE_SET_FINALIZED = True
EXPECTED_ORIGINAL_SHA = {'Makefile': 'e28ea797650d0d78e1e38fee77d2e163b783dcf44212e6950af0e8c96937e38b',
 'cmd/scavium-faucet/.agent/commands.md': '08244bacbde044bd116a774aa5279b28ae26bef8620d0080f225b38ec08da0d4',
 'cmd/scavium-faucet/.agent/rules.md': '710b03cc6b9675326e6c387447f6a0d6db5f840b90c7effc9b6d48700fed5c9f',
 'cmd/scavium-faucet/internal/chain/signed_reconciliation_iter80.go': 'e07f223a098ce24375c135bbb8811f706cfacac35924447a0b0961c3ffcd3ba6',
 'cmd/scavium-faucet/internal/faucet/persistent_service.go': 'e366fd9390860dae62de513b8bcf8fad2c0c81f0cc09686d0d455601dd7417cd',
 'cmd/scavium-faucet/internal/httpapi/claim_admission_iter6567_test.go': 'fe6d534aa6c9816494624bd44745f000b7477d70dacdf072b31b8aa3db14c011',
 'cmd/scavium-faucet/internal/httpapi/cors.go': 'cb40ee1c860b71f7a0c370a934dc09b3373d3deca42d941efe618f1a10854467',
 'cmd/scavium-faucet/internal/httpapi/handler.go': '88f2e50be0a451c3c3a064b130d1640d49a4fe825416e0579d79e62732f2e437',
 'cmd/scavium-faucet/internal/httpapi/handler_test.go': '8224a66bcbaf3ea5d761bb7f81068c0efd5b67b86342e4bb16a6c625efbca780',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go': '24b3861e8b9c4c50d091896e6da4a5a6bc7bca204be3ac6be1988d60dd71557d',
 'cmd/scavium-faucet/internal/store/sqlite/reconciliation_confirmation_audit_iter317.go': '294cee794ee6aa6270465e79aae2d1051d6b2a11c7296e58d8f09a8dc8ead99f',
 'cmd/scavium-faucet/internal/store/sqlite/signed_attempts_iter77.go': '03735b235db9678b6c6da8b32a01b3d5f7461d579fa02a19490204ba7e226532',
 'cmd/scavium-faucet/internal/store/sqlite/signed_reconciliation_resolution_iter83.go': '7de1a536cd15092c43e8e12d6bc3d2a7156d0e5ccdaa11bb4aa12ce264a0e0b7',
 'cmd/scavium-faucet/internal/store/sqlite/store.go': '98f9c12e4587684d092a9b0e43ff306fa683575b6483a5293288a869e353b20b',
 'docs/scavium_faucet_public_features.md': '9fc67b15f86a230f76312e751b3ff6018eb1ce97d8831c73e4a6f216799f1c74'}
NEW_FILES = set(('cmd/scavium-faucet/internal/chain/accounting_receipt_iter6568.go',
 'cmd/scavium-faucet/internal/chain/signed_receipt_accounting_iter6568.go',
 'cmd/scavium-faucet/internal/chain/signed_receipt_accounting_iter6568_test.go',
 'cmd/scavium-faucet/internal/faucet/claim_result_iter6568.go',
 'cmd/scavium-faucet/internal/faucet/claim_result_iter6568_test.go',
 'cmd/scavium-faucet/internal/httpapi/claim_result_iter6568.go',
 'cmd/scavium-faucet/internal/httpapi/claim_result_iter6568_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/ack_asset_iter6568_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/ack_erc20_payout_iter6568.go',
 'cmd/scavium-faucet/internal/store/sqlite/claim_settlement_iter6568.go',
 'cmd/scavium-faucet/internal/store/sqlite/claim_settlement_iter6568_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/historical_accounting_iter6568.go',
 'cmd/scavium-faucet/internal/store/sqlite/historical_accounting_iter6568_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/historical_accounting_rpc_iter6568.go',
 'cmd/scavium-faucet/internal/store/sqlite/public_claim_result_iter6568.go',
 'cmd/scavium-faucet/internal/store/sqlite/public_claim_result_iter6568_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/worker_erc20_iter6568_test.go',
 'cmd/scavium-faucet/maintenance/accounting-reconcile/main.go',
 'cmd/scavium-faucet/maintenance/accounting-reconcile/main_test.go',
 'cmd/scavium-faucet/migrations/114_claim_accounting_audit_6568.sql',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_CONTABLE_Corte6568.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6568.json',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6568.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6568.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6568.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_CLAIM_RECOVERY_Corte6568.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6568.md',
 'scripts/check-impl26-functional-6568.sh',
 'scripts/impl26/test_verify_impl26_delivery_6568.py',
 'scripts/impl26/verify_impl26_delivery_6568.py'))
# END SEALED FILE SET 6568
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


def safe(root, name):
    require(isinstance(name, str) and bool(name) and
            re.fullmatch(r"[A-Za-z0-9_./-]+", name) is not None and
            not name.startswith("/") and
            all(part not in ("", ".", "..") for part in name.split("/")),
            "invalid_relative_path")
    path = root
    for component in name.split("/"):
        path = path / component
        require(not path.is_symlink(), "symlink_forbidden", name)
    require(path.is_file(), "file_missing", name)
    require(path.resolve().is_relative_to(root), "path_outside_repository", name)
    return path


def check_sha(root, name, expected):
    h = digest(safe(root, name).read_bytes())
    if h != expected:
        raise IntegrityError("sha256_mismatch", name, expected, h)
    return h


def archive_name(name):
    return ARCHIVE_PREFIX + name + ".original.txt"


def unique_pairs(items):
    result = {}
    for k, v in items:
        require(k not in result, "duplicate_json_key", DELTA)
        result[k] = v
    return result


def read_manifest(root):
    p = safe(root, MANIFEST)
    require(p.stat().st_size <= 1024 * 1024, "manifest_oversize", MANIFEST)
    values = {}
    for line in p.read_text("utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        match = re.fullmatch(r"([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_.\-/]+)", line)
        require(match is not None, "manifest_invalid", MANIFEST)
        expected, prefixed = match.groups()
        name = prefixed.removeprefix("scavium-netgen/")
        require(prefixed not in values, "manifest_duplicate", MANIFEST)
        require(name in REQUIRED, "manifest_extra", MANIFEST)
        values[prefixed] = expected
    require(set(values) == {"scavium-netgen/" + path for path in REQUIRED},
            "manifest_incomplete", MANIFEST)
    return values


def historical_names(root):
    return previous.historical_names(root) | previous.REQUIRED | {previous.MANIFEST}


def all_verification_names(root):
    return historical_names(root) | REQUIRED | {MANIFEST}


def copy_history(root, destination):
    # Never use os.link. A staging directory on a different filesystem must
    # produce the same validation as one on the source filesystem.
    for name in sorted(historical_names(root)):
        source = safe(root, archive_name(name) if name in MODIFIED else name)
        target = destination / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if name == AUDIT:
            with source.open("rb") as inp, target.open("wb") as out:
                out.write(inp.read(OLD_AUDIT_BYTES))
        else:
            shutil.copyfile(source, target)


def verify(root=ROOT):
    root = Path(root).resolve()
    require(SEALED_FILE_SET_FINALIZED, "delivery_not_finalized")
    require(root.is_dir(), "repository_missing")
    manifest = read_manifest(root)
    for prefixed, expected in sorted(manifest.items()):
        check_sha(root, prefixed.removeprefix("scavium-netgen/"), expected)
    check_sha(root, OLD_MANIFEST, OLD_MANIFEST_SHA)
    for name, expected in sorted(EXPECTED_ORIGINAL_SHA.items()):
        check_sha(root, archive_name(name), expected)
        require(safe(root, name).read_bytes() != safe(root, archive_name(name)).read_bytes(),
                "changed_file_unchanged", name)
    delta_path = safe(root, DELTA)
    require(delta_path.stat().st_size <= 1024 * 1024, "delta_oversize", DELTA)
    delta = json.loads(delta_path.read_text("utf-8"), object_pairs_hook=unique_pairs)
    require(set(delta) == {"cut", "base", "base_manifest_sha256", "base_audit_bytes",
                           "base_audit_sha256", "changed", "new_files"}, "delta_fields_invalid", DELTA)
    require(delta["cut"] == CUT and delta["base"] == "6567" and
            delta["base_manifest_sha256"] == OLD_MANIFEST_SHA and
            delta["base_audit_sha256"] == OLD_AUDIT_SHA and
            delta["base_audit_bytes"] == OLD_AUDIT_BYTES,
            "delta_history_invalid", DELTA)
    require(set(delta["changed"]) == MODIFIED and
            delta["new_files"] == sorted(NEW_FILES), "delta_files_invalid", DELTA)
    for name, original in sorted(EXPECTED_ORIGINAL_SHA.items()):
        require(delta["changed"][name] == {
            "previous": original,
            "current": manifest["scavium-netgen/" + name],
            "archive": archive_name(name),
        }, "delta_changed_invalid", name)
    with safe(root, AUDIT).open("rb") as f:
        prefix = f.read(OLD_AUDIT_BYTES)
        suffix = f.read()
    require(len(prefix) == OLD_AUDIT_BYTES and digest(prefix) == OLD_AUDIT_SHA,
            "audit_history_mutated", AUDIT)
    require(suffix.startswith(b"\n") and b"Corte 6568" in suffix,
            "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6568-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        require(previous.verify(history)["status"] == "PASS",
                "historical_6567_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6567_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False, "operator_go_timeout_default": "180s",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6568", action="store_true", required=True)
    parser.add_argument("--repo", default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
        rc = 0
    except IntegrityError as error:
        result = {"cut": CUT, "status": "FAIL", "diagnostic": error.details,
                  "remote_side_effects": False}
        rc = 1
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            AssertionError, previous.IntegrityError,
            previous.previous.IntegrityError, previous.previous.previous.IntegrityError,
            previous.previous.previous.core.IntegrityError):
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        rc = 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return rc


if __name__ == "__main__":
    raise SystemExit(main())

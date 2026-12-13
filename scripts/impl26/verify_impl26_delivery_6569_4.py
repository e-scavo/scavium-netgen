#!/usr/bin/env python3
"""Impl26 6569.4: audited U1000 cleanup, immutable history and independent copies.

Offline and read-only. Replaying the complete 6569.3 verification chain is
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
from scripts.impl26 import verify_impl26_delivery_6569_3 as previous

CUT = "6569.4"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.4.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.4.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569.4/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "8c81d6615929224508f6f9fec5bf5bca6d971e42a89d8c5aa56c4503b4682daf"
OLD_AUDIT_BYTES = 2792586
OLD_AUDIT_SHA = "3d4f504cb86b3e391c4a6826666af4ad144a129de168bcdf4943296293220047"

# These hashes are the original bytes in the operator's complete 6569.3 ZIP,
# not values regenerated from a modified working tree or accepted at runtime.
EXPECTED_ORIGINAL_SHA = {
    "cmd/scavium-faucet/internal/abuse/enforcer.go":
        "28f61f2c71f076fac2bfbd98f951c10f981f2c170a6081102aa4eb40fea9b1cc",
    "cmd/scavium-faucet/internal/admin/admin.go":
        "bc994f56627d8f8a2aff5ae752c8b17b88a778e5a684db6c498bf09ad23dec2f",
    "cmd/scavium-faucet/internal/faucet/persistent_service.go":
        "7149b48f1dfa32b6c028012b18afdc8c84c7daf3f13f5415847d6ba1e8d15609",
    "cmd/scavium-faucet/internal/faucet/service.go":
        "155a75f5bdaa999fc589751f2e6b4633800f1549ec6a91837b25107b6556a2f3",
    "cmd/scavium-faucet/internal/httpapi/handler.go":
        "0324a74cd67bceed11c0b11bcfc6f0a6f7541c4d3e40f67b2d431e9b87f1e112",
    "cmd/scavium-faucet/internal/store/sqlite/abuse_maintenance_open_iter6178.go":
        "66fd40ac59bc30aa117e8043291035800ebfbf39f48538087b5994bb8cbe620f",
    "cmd/scavium-faucet/internal/worker/worker.go":
        "6441eb2220ac282c12a4208d378f8bb5f4efbdcc55bef2b969fa8d7aac303ff1",
    "cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal/main.go":
        "6f2b062e23dc64bbcb1e331e760ed9cb86cd961e57f180bc32093f32e189d1ea",
}
NEW_FILES = {
    "cmd/scavium-faucet/internal/abuse/enforcer_scopes_iter6569_4_test.go",
    "scripts/impl26/verify_impl26_delivery_6569_4.py",
    "scripts/impl26/test_verify_impl26_delivery_6569_4.py",
    "scripts/impl26/focused_go_runner_6569_4.py",
    "scripts/impl26/focused_go_selection_6569_4.json",
    "scripts/check-impl26-functional-6569.4.sh",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_U1000_Corte6569.4.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.4.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.4.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.4.log",
    DELTA,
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
    # 6569.3 has no inventory helper of its own. Include its sealed inventory
    # explicitly as well as everything its 6569.2 verifier reconstructs.
    return previous.previous.all_verification_names(root) | previous.REQUIRED | {previous.MANIFEST}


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
    require(delta["cut"] == CUT and delta["base"] == "6569.3" and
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
    require(suffix.startswith(b"\n\n## Corte 6569.4"), "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6569.4-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get("status") == "PASS" and
                result.get("historical_6569_2_shadow") == "PASS" and
                result.get("historical_chain") == "PASS",
                "historical_6569_3_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6569_3_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS", "hardlinks_used": False,
        "cross_filesystem_safe": True, "remote_side_effects": False,
        "operator_go_timeout_default": "180s",
        "operator_go_build_timeout_default": "600s",
        "go_timeout_scope": "one_top_level_and_all_subtests",
        "payload_scope": "audited_unused_private_symbols",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6569.4", action="store_true", required=True)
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

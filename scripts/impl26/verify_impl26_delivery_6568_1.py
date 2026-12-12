#!/usr/bin/env python3
"""Impl26 6568.1: test-budget and durable-fixture incremental integrity.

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
from scripts.impl26 import verify_impl26_delivery_6568 as previous

CUT = "6568.1"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6568.1.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6568.1.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6568.1/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "a7f69f3c03414a9e8d728cce92feec5be150bafbf8352e532a1459d172f8925a"
OLD_AUDIT_BYTES = 2784300
OLD_AUDIT_SHA = "0ab785db4d58bb5118e993ee6ebabfaebac275f6d225985ddf2729dcc1302d7d"

# BEGIN SEALED FILE SET 6568.1
# Closed inventory fixed at preparation, never learned from operator changes.
SEALED_FILE_SET_FINALIZED = True
EXPECTED_ORIGINAL_SHA = {'cmd/scavium-faucet/.agent/commands.md': 'ce61d03e0338aa970db542205d826b737a0c79fc3acd1bc2efae8b814d7bc803',
 'cmd/scavium-faucet/.agent/rules.md': 'cede690b8425134fc16f4e785852e7bf81eb260bd44460ddb5255c04ad30bd37',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_reopen_iter6259_test.go': '532ee47faabd857b977f67de843d7a88d52d296391f5fb0a397d805252ac1c83',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_reservation_iter6263_test.go': '02aa5eb4709e7a1cba0930e2ef7176380db4cba6b70c5cefe2338fc7021ba7ac',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_signed_lineage_iter6250_test.go': 'dbe6a205fb32286ade10745006520b6587391085ca159e22df9b9cdabcb6d1ba',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_storage_iter6252_test.go': '1079ebc7dda8e78a88f972964fa0db1e71bf5204bd0e965e117a53625c47d0b4',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_tx_chronology_iter6265_test.go': '9e2de08883c03757a2ebfb8d9365b3cbbdd6d734d3c8fd48592aa786a3b4d624',
 'cmd/scavium-faucet/internal/store/sqlite/ack_inspection_tx_lineage_iter6261_test.go': '19d1e82accafef9437b8b04183a164478b546317384f5c28fee919ce94904436',
 'cmd/scavium-faucet/internal/store/sqlite/ack_receipt_inspection_iter2749_test.go': 'bdb20f3be4152d3c5d75ea326548b66af0f52dd2b8c6c51979e906178861cc11',
 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_iter6562_test.go': '5551652cbd73bfaa897176afeab4a5669498d5d7dffecf204b6518a2b0a651f7',
 'cmd/scavium-faucet/internal/store/sqlite/claim_settlement_iter6568_test.go': '8bcdbf83cb48e00de4ed7754618a6b7ca889c912a856e8b6b5084c2d8d9d8efd',
 'cmd/scavium-faucet/internal/store/sqlite/historical_accounting_iter6568_test.go': '873faaa5be0b1b1f1e5e0934a7c8d17be47dff022ac16a15c1bc6b02ebe978df'}
NEW_FILES = set(('cmd/scavium-faucet/internal/store/sqlite/durable_fixture_iter6568_1_test.go',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6568.1.json',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6568.1.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6568.1.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6568.1.log',
 'scripts/check-impl26-functional-6568.1.sh',
 'scripts/impl26/focused_go_runner_6568_1.py',
 'scripts/impl26/focused_go_selection_6568_1.json',
 'scripts/impl26/test_focused_go_runner_6568_1.py',
 'scripts/impl26/test_verify_impl26_delivery_6568_1.py',
 'scripts/impl26/verify_impl26_delivery_6568_1.py'))
# END SEALED FILE SET 6568.1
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
    for name in sorted(MODIFIED | NEW_FILES):
        require(not name.endswith(".go") or name.endswith("_test.go"),
                "production_go_change_forbidden", name)
        require(not name.startswith("cmd/scavium-faucet/migrations/") and
                name not in {"go.mod", "go.sum"},
                "runtime_schema_or_dependency_change_forbidden", name)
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
    require(delta["cut"] == CUT and delta["base"] == "6568" and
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
    require(suffix.startswith(b"\n") and b"Corte 6568.1" in suffix,
            "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6568.1-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        require(previous.verify(history)["status"] == "PASS",
                "historical_6568_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6568_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False, "operator_go_timeout_default": "180s",
        "go_timeout_scope": "one_top_level_test_and_its_subtests",
        "payload_scope": "test_infrastructure_and_documentation",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6568.1", action="store_true", required=True)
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
            previous.previous.previous.previous.IntegrityError,
            previous.previous.previous.previous.core.IntegrityError):
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        rc = 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return rc


if __name__ == "__main__":
    raise SystemExit(main())

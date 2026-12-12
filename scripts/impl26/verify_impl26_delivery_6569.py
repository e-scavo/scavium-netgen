#!/usr/bin/env python3
"""Impl26 6569: owner catalog, private resources and discovery integrity.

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
from scripts.impl26 import verify_impl26_delivery_6568_1 as previous

CUT = "6569"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "6e24106f408963e2488f04ade05205730f3aa831b6ffad2dd4f8da9ba205b933"
OLD_AUDIT_BYTES = 2788229
OLD_AUDIT_SHA = "82d7a300323d810e6a3fce42215022e15065eaff1fd86f86f252e3a671a615bb"

# BEGIN SEALED FILE SET 6569
SEALED_FILE_SET_FINALIZED = True
EXPECTED_ORIGINAL_SHA = {'cmd/scavium-faucet/internal/admin/role_known_resources_iter5305.go': '95cff09a101ad96acd87bf0c7fe5211e96b96f4991c2691df384d9fbcf5625b6', 'cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go': '764d539342d09a910d4fc3caadae3424dc9e065dadad0ea8b384b29cc9bd92e5', 'cmd/scavium-faucet/internal/httpapi/handler.go': '629c101671830920465130561649fb669933c4326f849cfc780d819ee2b6538b', 'cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go': '5a65d4693f8bd1b8e492ff7facda7e73fa8fd1882fed919681edfce63a1a7bad', 'cmd/scavium-faucet/internal/store/sqlite/funding_reconciliation_iter6566.go': '53115b00ba805fee5d30ff73d0b784ff2e275ab59484eafa46e4be4398b8cda1', 'cmd/scavium-faucet/internal/store/sqlite/store.go': '618905acd8f64327cb9e36b93436a8cf562a54593c20391827e6619c3508c4c1'}
NEW_FILES = set(('cmd/scavium-faucet/internal/domain/owner_catalog_iter6569.go', 'cmd/scavium-faucet/internal/faucet/owner_catalog_iter6569.go', 'cmd/scavium-faucet/internal/httpapi/owner_catalog_iter6569.go', 'cmd/scavium-faucet/internal/httpapi/owner_catalog_iter6569_test.go', 'cmd/scavium-faucet/internal/store/sqlite/owner_catalog_guards_iter6569.go', 'cmd/scavium-faucet/internal/store/sqlite/owner_catalog_iter6569.go', 'cmd/scavium-faucet/internal/store/sqlite/owner_catalog_iter6569_test.go', 'cmd/scavium-faucet/migrations/115_owner_catalog_6569.sql', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.json', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.log', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_OWNER_CATALOG_Corte6569.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.md', 'scripts/check-impl26-functional-6569.sh', 'scripts/impl26/verify_impl26_delivery_6569.py'))
# END SEALED FILE SET 6569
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
    require(not ({"go.mod","go.sum"} & (MODIFIED | NEW_FILES)), "dependency_change_forbidden")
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
    require(delta["cut"] == CUT and delta["base"] == "6568.1" and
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
    require(suffix.startswith(b"\n") and b"Corte 6569" in suffix,
            "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6569-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        require(previous.verify(history)["status"] == "PASS",
                "historical_6568_1_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6568_1_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False, "operator_go_timeout_default": "180s",
        "go_timeout_scope": "focused_package",
        "payload_scope": "owner_catalog_and_discovery",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6569", action="store_true", required=True)
    parser.add_argument("--repo", default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
        rc = 0
    except IntegrityError as error:
        result = {"cut": CUT, "status": "FAIL", "diagnostic": error.details,
                  "remote_side_effects": False}
        rc = 1
    except Exception:
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        rc = 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return rc


if __name__ == "__main__":
    raise SystemExit(main())

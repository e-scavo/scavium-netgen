#!/usr/bin/env python3
"""Impl26 6569.1: test budgets and concurrency fixture integrity.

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
from scripts.impl26 import verify_impl26_delivery_6569 as previous

CUT = "6569.1"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.1.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.1.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569.1/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "825c8ec2f7deb76c9f90885ee2651ab0686d6c4935be0a34b1b03a3c75b5a419"
OLD_AUDIT_BYTES = 2788991
OLD_AUDIT_SHA = "636cece18cd7f44a3f32cb128cda66d549d1ae4dd0590073f7de8c8545966cc8"

# BEGIN SEALED FILE SET 6569.1
SEALED_FILE_SET_FINALIZED = True
EXPECTED_ORIGINAL_SHA = {'cmd/scavium-faucet/internal/store/sqlite/funding_reconciliation_iter6566_test.go': '9089f62ba28296a97ed71771584bc354de38fdae0db6c0dbb932f0a51f003b7f', 'cmd/scavium-faucet/internal/store/sqlite/store.go': '088b412a18bbcf3619f4d8675f3e3aea1c5362dccf229a35f3f7b84317aa7c8e'}
NEW_FILES = set(('cmd/scavium-faucet/internal/store/sqlite/rate_limit_clock_iter6569_1_test.go', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.1.json', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.1.md', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.1.log', 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.1.md', 'scripts/check-impl26-functional-6569.1.sh', 'scripts/impl26/focused_go_runner_6569_1.py', 'scripts/impl26/focused_go_selection_6569_1.json', 'scripts/impl26/test_focused_go_runner_6569_1.py', 'scripts/impl26/verify_impl26_delivery_6569_1.py'))
# END SEALED FILE SET 6569.1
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
    return previous.all_verification_names(root)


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
    # Only one runtime method may change: rate limiter writer clock order.
    rate_file = "cmd/scavium-faucet/internal/store/sqlite/store.go"
    require(MODIFIED == {rate_file, "cmd/scavium-faucet/internal/store/sqlite/funding_reconciliation_iter6566_test.go"},
            "unexpected_modified_scope")
    require(all(name.startswith(("scripts/", "docs/")) or name.endswith("_test.go") for name in NEW_FILES),
            "production_changes_forbidden")
    def outside_rate_method(data):
        prefix, middle = data.split(b"func (s *Store) Allow(ctx", 1)
        _, suffix = middle.split(b"// " + bytes.fromhex("e29480") * 2 + b" WatcherStore", 1)
        return prefix, suffix
    require(outside_rate_method(safe(root, rate_file).read_bytes()) ==
            outside_rate_method(safe(root, archive_name(rate_file)).read_bytes()),
            "unexpected_runtime_change_outside_rate_limiter", rate_file)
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
    require(delta["cut"] == CUT and delta["base"] == "6569" and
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
    require(suffix.startswith(b"\n") and b"Corte 6569.1" in suffix,
            "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6569.1-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        require(previous.verify(history)["status"] == "PASS",
                "historical_6569_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6569_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False, "operator_go_timeout_default": "180s",
        "go_timeout_scope": "one_top_level_and_all_subtests",
        "payload_scope": "test_infrastructure_and_rate_limit_writer_clock",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6569.1", action="store_true", required=True)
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

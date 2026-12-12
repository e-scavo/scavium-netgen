#!/usr/bin/env python3
"""Impl26 6569.2: bounded compilation and probe timing delivery integrity.

Read-only, offline verification of a closed test-infrastructure payload and
exact historical preimages. Every historical tree uses independent copies.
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
from scripts.impl26 import verify_impl26_delivery_6569_1 as previous

CUT = "6569.2"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.2.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.2.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569.2/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "4a88dc682f772bf17642112917f7f16fd8c850b07a32b7e18ab3844d67322eeb"
OLD_AUDIT_BYTES = 2789676
OLD_AUDIT_SHA = "f91a8731ca981fb00ba967a105bc6e609514526736bd1f5972c22c13c15537d6"
SELECTION = "scripts/impl26/focused_go_selection_6569_1.json"
SELECTION_SHA = "0d3753b6071895ca4b2ad7fe62d9f64ef299412835133bdf63914df857de2d05"

# BEGIN SEALED FILE SET 6569.2
SEALED_FILE_SET_FINALIZED = True
EXPECTED_ORIGINAL_SHA = {
    "scripts/impl26/test_focused_go_runner_6568_1.py":
        "134d546f8173c1b623e1ae5715b6a557ea5317237fddc7d60f778afbfbe4d8eb",
    "scripts/impl26/focused_go_runner_6569_1.py":
        "d6b51c4ba8ae08c33bac8cc0358e1c19cbc1580314109ce937b284c86e750d51",
}
NEW_FILES = {
    "scripts/impl26/go_build_6569_2.py",
    "scripts/impl26/test_go_build_6569_2.py",
    "scripts/impl26/verify_impl26_delivery_6569_2.py",
    "scripts/impl26/test_verify_impl26_delivery_6569_2.py",
    "scripts/check-impl26-functional-6569.2.sh",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.2.json",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.2.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.2.log",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6569.2.md",
}
# END SEALED FILE SET 6569.2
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
    # Independent byte copies also work when TMPDIR is on another filesystem.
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
        require(name.startswith(("scripts/", "docs/")),
                "runtime_schema_or_dependency_change_forbidden", name)
    require(MODIFIED == set(EXPECTED_ORIGINAL_SHA), "unexpected_modified_scope")
    manifest = read_manifest(root)
    for prefixed, expected in sorted(manifest.items()):
        check_sha(root, prefixed.removeprefix("scavium-netgen/"), expected)
    check_sha(root, OLD_MANIFEST, OLD_MANIFEST_SHA)
    check_sha(root, SELECTION, SELECTION_SHA)
    for name, expected in sorted(EXPECTED_ORIGINAL_SHA.items()):
        check_sha(root, archive_name(name), expected)
        require(safe(root, name).read_bytes() != safe(root, archive_name(name)).read_bytes(),
                "changed_file_unchanged", name)
    delta_path = safe(root, DELTA)
    require(delta_path.stat().st_size <= 1024 * 1024, "delta_oversize", DELTA)
    delta = json.loads(delta_path.read_text("utf-8"), object_pairs_hook=unique_pairs)
    require(set(delta) == {"cut", "base", "base_manifest_sha256", "base_audit_bytes",
                           "base_audit_sha256", "changed", "new_files"}, "delta_fields_invalid", DELTA)
    require(delta["cut"] == CUT and delta["base"] == "6569.1" and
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
    with safe(root, AUDIT).open("rb") as file:
        prefix = file.read(OLD_AUDIT_BYTES)
        suffix = file.read()
    require(len(prefix) == OLD_AUDIT_BYTES and digest(prefix) == OLD_AUDIT_SHA,
            "audit_history_mutated", AUDIT)
    require(suffix.startswith(b"\n") and b"Corte 6569.2" in suffix,
            "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6569.2-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        require(previous.verify(history)["status"] == "PASS",
                "historical_6569_1_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6569_1_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS", "focused_selection_6569_1": "UNCHANGED",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False, "operator_go_timeout_default": "180s",
        "operator_go_build_timeout_default": "600s",
        "go_timeout_scope": "one_top_level_and_all_subtests",
        "payload_scope": "test_infrastructure_and_build_budget",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6569.2", action="store_true", required=True)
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

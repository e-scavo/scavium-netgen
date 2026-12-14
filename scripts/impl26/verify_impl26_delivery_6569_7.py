#!/usr/bin/env python3
"""Verify 6569.7 without altering immutable history or the operator's files.

The 6569.6 operator base contains one formatter-only change made by the IDE.
We pin both byte versions, and replay 6569.6 on a genuine historical shadow.
No historical manifest, audit prefix or current source file is rewritten.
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
from scripts.impl26 import verify_impl26_delivery_6569_6 as previous

CUT = "6569.7"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6569.7.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6569.7.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6569.7/"
OLD_MANIFEST_SHA = "0eee8c1024f1ff7dd9557eb359b8dd624bde299b67fbe1b746c1faea66642060"
OLD_AUDIT_BYTES = 2800469
OLD_AUDIT_SHA = "6b91cae925b7b4e6a029c062df412318773ae34a20536076128af7723062f3e1"

# Exact source bytes of the *operator's* uploaded 6569.6 base, not the
# previously exported ZIP. Historical code is never rewritten in-place.
EXPECTED_PREVIOUS_SHA = {
    "cmd/scavium-faucet/internal/store/sqlite/migration_receipt_guards_iter6146_test.go": "4a5ee0470696f4bda8926bab5b03b894ebbeb0bd585d283ea1ee680e74548984",
    "cmd/scavium-faucet/internal/store/sqlite/broadcast_handoff_concurrent_iter3898_test.go": "741bb1ab8002ef20c2d734b665c2b5b346599a466a79c94baf41009c7eba3dc1",
    "cmd/scavium-faucet/internal/httpapi/campaign_process_disable_iter4895_test.go": "1800bf1662b3501dfd667b3be0ed6e6a693a9d401737cce5cb325db770216db8",
}
# The imported source was saved through the operator's editor. It changed only
# the grouping of the sqlite driver import, not Go syntax or execution.
REFORMATTED_BASE = "cmd/scavium-faucet/internal/testfixture/schema_6569_6_test.go"
REFORMATTED_SHA = "051ad05f8c7e8137d9c61294560eb4aed64ac4bf11cb51add4385958b28da45c"
HISTORICAL_SEALED_SHA = "8fb9aaab14d97fb55b724017e1d8283a35fee04c9fe7689ed42b01bf131a82a8"
HISTORICAL_SEALED_FILE = ARCHIVE_PREFIX + REFORMATTED_BASE + ".sealed_6569.6.txt"

NEW_FILES = {
    "scripts/check-impl26-functional-6569.7.sh",
    "scripts/impl26/run_go_integral_6569_7.py",
    "scripts/impl26/test_run_go_integral_6569_7.py",
    "scripts/impl26/verify_impl26_delivery_6569_7.py",
    "scripts/impl26/test_verify_impl26_delivery_6569_7.py",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6569.7.md",
    "scripts/impl26/warnings_inventory_6569_7.json",
    "scripts/impl26/focused_go_selection_6569_7.json",
    "scripts/impl26/verify_warnings_6569_7.py",
    "scripts/impl26/test_verify_warnings_6569_7.py",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6569.7.log",
}
PREIMAGES = {ARCHIVE_PREFIX + name + ".original.txt" for name in EXPECTED_PREVIOUS_SHA}
REQUIRED = set(EXPECTED_PREVIOUS_SHA) | NEW_FILES | PREIMAGES | {HISTORICAL_SEALED_FILE, AUDIT, DELTA}

class IntegrityError(Exception):
    def __init__(self, condition, path=None, expected=None, actual=None):
        self.details = {"condition": condition}
        if path is not None:
            self.details["path"] = path
        if expected is not None:
            self.details["expected_sha256"] = expected
        if actual is not None:
            self.details["actual_sha256"] = actual
        super().__init__(str(self.details))


def require(condition, condition_name, path=None):
    if not condition:
        raise IntegrityError(condition_name, path)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def safe(root, name):
    # Reuse the historic verifier's strict relative-path/symlink rules.
    return previous.safe(root, name)


def check_sha(root, name, expected):
    actual = digest(safe(root, name).read_bytes())
    if actual != expected:
        raise IntegrityError("sha256_mismatch", name, expected, actual)
    return actual


def archive_name(name):
    return ARCHIVE_PREFIX + name + ".original.txt"


def check_import_only_normalization(current, historical):
    """The two pinned fixture versions must differ *only* in import grouping."""
    def parse(data):
        value = data.decode("utf-8")
        matched = re.search(r"(?m)^import \(\n(?P<imports>(?:[^\n]*\n)*?)^\)\n", value)
        require(matched is not None, "no_import_block", REFORMATTED_BASE)
        imports = []
        for line in matched.group("imports").splitlines():
            line = line.strip()
            if line:
                require(re.fullmatch(r'(?:[A-Za-z_][A-Za-z0-9_]*\s+)?"[^"\n]+"', line) is not None,
                        "unexpected_import_syntax", REFORMATTED_BASE)
                imports.append(line)
        return value[:matched.start()] + value[matched.end():], sorted(imports)
    a, imports_a = parse(current)
    b, imports_b = parse(historical)
    require(a == b and imports_a == imports_b, "historical_change_not_import_only", REFORMATTED_BASE)


def read_manifest(root):
    values = {}
    path = safe(root, MANIFEST)
    require(path.stat().st_size <= 1024 * 1024, "manifest_oversize", MANIFEST)
    for line in path.read_text("utf-8").splitlines():
        if not line.strip() or line.startswith("#"):
            continue
        match = re.fullmatch(r"([0-9a-f]{64})  (scavium-netgen/[A-Za-z0-9_./-]+)", line)
        require(match is not None, "manifest_invalid", MANIFEST)
        value, prefixed = match.groups()
        require(prefixed not in values, "manifest_duplicate", MANIFEST)
        values[prefixed.removeprefix("scavium-netgen/")] = value
    require(set(values) == REQUIRED, "manifest_inventory_mismatch", MANIFEST)
    return values


def read_delta(root):
    def no_dupes(pairs):
        result = {}
        for k, v in pairs:
            require(k not in result, "duplicate_delta_key", DELTA)
            result[k] = v
        return result
    path = safe(root, DELTA)
    require(path.stat().st_size <= 1024 * 1024, "delta_oversize", DELTA)
    try:
        delta = json.loads(path.read_text("utf-8"), object_pairs_hook=no_dupes)
    except (ValueError, UnicodeError) as err:
        raise IntegrityError("delta_parse", DELTA) from err
    require(isinstance(delta, dict) and set(delta) == {
        "cut", "base", "base_manifest_sha256", "base_audit_bytes", "base_audit_sha256",
        "modified", "new_files", "operator_import_reformat",
    }, "delta_structure", DELTA)
    return delta


def copy_history(root, history):
    for name in sorted(previous.all_verification_names(root)):
        if name == AUDIT:
            b = safe(root, AUDIT).read_bytes()
            target_data = b[:OLD_AUDIT_BYTES]
        elif name == REFORMATTED_BASE:
            target_data = safe(root, HISTORICAL_SEALED_FILE).read_bytes()
        elif name in EXPECTED_PREVIOUS_SHA:
            target_data = safe(root, archive_name(name)).read_bytes()
        else:
            target_data = safe(root, name).read_bytes()
        target = history / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(target_data)  # NEVER a hardlink.


def verify(root=ROOT):
    root = Path(root).resolve()
    require(root.is_dir(), "repository_missing")
    check_sha(root, previous.MANIFEST, OLD_MANIFEST_SHA)
    with safe(root, AUDIT).open("rb") as file:
        prefix = file.read(OLD_AUDIT_BYTES)
        suffix = file.read()
    require(len(prefix) == OLD_AUDIT_BYTES and digest(prefix) == OLD_AUDIT_SHA,
            "historical_audit_changed", AUDIT)
    require(suffix.startswith(b"\n\n## Corte 6569.7"), "audit_append_missing", AUDIT)
    current = safe(root, REFORMATTED_BASE).read_bytes()
    historical = safe(root, HISTORICAL_SEALED_FILE).read_bytes()
    check_sha(root, REFORMATTED_BASE, REFORMATTED_SHA)
    check_sha(root, HISTORICAL_SEALED_FILE, HISTORICAL_SEALED_SHA)
    check_import_only_normalization(current, historical)
    manifest = read_manifest(root)
    for name, value in sorted(manifest.items()):
        check_sha(root, name, value)
    for name, value in sorted(EXPECTED_PREVIOUS_SHA.items()):
        check_sha(root, archive_name(name), value)
        require(manifest[name] != value, "modified_file_unchanged", name)
    delta = read_delta(root)
    require(delta["cut"] == CUT and delta["base"] == "6569.6" and
            delta["base_manifest_sha256"] == OLD_MANIFEST_SHA and
            delta["base_audit_bytes"] == OLD_AUDIT_BYTES and
            delta["base_audit_sha256"] == OLD_AUDIT_SHA,
            "delta_history_invalid", DELTA)
    expected_modified = {
        name: {"previous": old, "current": manifest[name], "archive": archive_name(name)}
        for name, old in EXPECTED_PREVIOUS_SHA.items()
    }
    require(delta["modified"] == expected_modified and
            delta["new_files"] == sorted(NEW_FILES) and
            delta["operator_import_reformat"] == {
                "path": REFORMATTED_BASE,
                "uploaded_sha256": REFORMATTED_SHA,
                "original_6569_6_sha256": HISTORICAL_SEALED_SHA,
                "historical_archive": HISTORICAL_SEALED_FILE,
                "difference": "only_import_grouping",
            }, "delta_scope_invalid", DELTA)
    with tempfile.TemporaryDirectory(prefix="scavium-6569.7-shadow-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        result = previous.verify(history)
        require(result.get("status") == "PASS" and
                result.get("historical_6569_5_shadow") == "PASS" and
                result.get("historical_chain") == "PASS", "historical_6569_6_replay_failed")
    return {"cut": CUT, "status": "PASS", "verified_files": len(manifest),
            "historical_6569_6_shadow": "PASS", "historical_chain": "PASS",
            "historical_audit_prefix": "PASS", "operator_import_reformat": "classified",
            "cross_filesystem_safe": True, "hardlinks_used": False,
            "remote_side_effects": False}


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--check-cut-6569.7", action="store_true", required=True)
    p.add_argument("--repo", default=str(ROOT))
    args = p.parse_args(argv)
    try:
        value = verify(args.repo)
        code = 0
    except IntegrityError as err:
        value = {"cut": CUT, "status": "FAIL", "diagnostic": err.details}
        code = 1
    except Exception:
        value = {"cut": CUT, "status": "FAIL", "diagnostic": {"condition": "historic_or_delivery_verification_failed"}}
        code = 1
    value["remote_side_effects"] = False
    print(json.dumps(value, sort_keys=True, indent=2))
    return code


if __name__ == "__main__":
    raise SystemExit(main())

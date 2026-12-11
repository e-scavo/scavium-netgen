#!/usr/bin/env python3
"""Impl26 6567: strict append-only incremental ZIP integrity and 6566 replay.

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
from scripts.impl26 import verify_impl26_delivery_6566 as previous

CUT = "6567"
AUDIT = previous.AUDIT
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6567.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6567.json"
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6567/"
OLD_MANIFEST = previous.MANIFEST
OLD_MANIFEST_SHA = "4689f18b10c11b71a4438c519246cedfd3d1fd9ad8d44da1c12b2da61b002dea"
OLD_AUDIT_BYTES = 2775378
OLD_AUDIT_SHA = "b9ebd9e8bcff429511759345dfa199f4baa8bfb1c1fc81e6b78498e1420c3977"

# BEGIN SEALED FILE SET 6567
# Closed preparation-time inventory. Verification never discovers new authorized
# paths or recalculates accepted historical hashes from the working tree.
SEALED_FILE_SET_FINALIZED = True
EXPECTED_ORIGINAL_SHA = {'cmd/scavium-faucet/internal/config/config.go': '44e9b85fc93542ace0ce16ba49152baf91ea6f61bf0467da6ac9551d949dd766',
 'cmd/scavium-faucet/internal/faucet/persistent_service.go': '585f6d1a40954f040834e9b1599b68219d17b0056945f129631cc1ab0d7e5790',
 'cmd/scavium-faucet/internal/faucet/service.go': '780efa13f021c7d301366f926a01b4b05b336335385619e3d3436ce7241bed25',
 'cmd/scavium-faucet/internal/httpapi/handler.go': '969d833ca0f80964b57e7348e8981e3edf41a81eba2b6d1385c6436001bc5c71',
 'cmd/scavium-faucet/internal/httpapi/public_claim_contract_iter5491.go': 'a2eb5aca23a7befb1b7ae131f9497769d41a3da4c14999f2fcfce0a2f2718a05',
 'docs/scavium-faucet/deployment/scavium-faucet.env.example': '821c135941fd60ee6203361a850dc2314f05f633068a9ed65d61218f0df070fc',
 'docs/scavium_faucet_public_features.md': '81e3e173570015ea3e13ff51921f130d19143015a131561ac2d19caec0d81e00'}
NEW_FILES = set(('cmd/scavium-faucet/internal/config/claim_admission_iter6567.go',
 'cmd/scavium-faucet/internal/config/claim_admission_iter6567_test.go',
 'cmd/scavium-faucet/internal/faucet/claim_admission_iter6567.go',
 'cmd/scavium-faucet/internal/faucet/claim_admission_iter6567_test.go',
 'cmd/scavium-faucet/internal/httpapi/claim_admission_iter6567_test.go',
 'cmd/scavium-faucet/internal/httpapi/claim_admission_transport_iter6567.go',
 'cmd/scavium-faucet/internal/httpapi/wallet_challenge_limit_iter6567.go',
 'cmd/scavium-faucet/internal/httpapi/wallet_challenge_limit_iter6567_test.go',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_AUDITORIA_ADMISION_Corte6567.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6567.json',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_ENTREGA_Corte6567.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6567.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6567.log',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_CLAIM_ADMISSION_Corte6567.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_X5_Corte6567.md',
 'scripts/check-impl26-functional-6567.sh',
 'scripts/impl26/test_verify_impl26_delivery_6567.py',
 'scripts/impl26/verify_impl26_delivery_6567.py'))
# END SEALED FILE SET 6567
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
    require(delta["cut"] == CUT and delta["base"] == "6566" and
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
    require(suffix.startswith(b"\n") and b"Corte 6567" in suffix,
            "audit_append_missing", AUDIT)
    with tempfile.TemporaryDirectory(prefix="scavium-6567-replay-") as temp:
        history = Path(temp) / "scavium-netgen"
        history.mkdir()
        copy_history(root, history)
        require(previous.verify(history)["status"] == "PASS",
                "historical_6566_replay_failed")
    return {
        "cut": CUT, "status": "PASS", "verified_files": len(manifest),
        "historical_6566_shadow": "PASS", "historical_audit_prefix": "PASS",
        "historical_chain": "PASS",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False, "operator_go_timeout_default": "180s",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6567", action="store_true", required=True)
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
            previous.previous.IntegrityError, previous.previous.core.IntegrityError):
        result = {"cut": CUT, "status": "FAIL",
                  "diagnostic": {"condition": "historical_or_delivery_verification_failed"},
                  "remote_side_effects": False}
        rc = 1
    print(json.dumps(result, sort_keys=True, indent=2))
    return rc


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Impl26 6564.1: exact operator timeout reconciliation, strict SHA and historical replay.

Pure read-only verification. Copies files with shutil.copyfile, never os.link.
Changing a test timeout in the future requires GO_TEST_TIMEOUT environment
variable, not mutation of an already sealed script.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6562 as core
from scripts.impl26 import verify_impl26_delivery_6562_1 as old2
from scripts.impl26 import verify_impl26_delivery_6563 as old3
from scripts.impl26 import verify_impl26_delivery_6563_1 as old31
from scripts.impl26 import verify_impl26_delivery_6564 as old

CUT = "6564.1"
MANIFEST = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6564_1.txt"
DELTA = "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_RECONCILIACION_Corte6564_1.json"
AUDIT = core.AUDIT
OLD_MANIFEST = old.MANIFEST
OLD_MANIFEST_SHA = "500ba75bcd322097647ac10c68cb8051272aa8ee2ded27ce0f143d7b5bbe8921"
OLD_AUDIT_BYTES = 2767692
OLD_AUDIT_SHA = "7e56573111439999da677c5fc706b5638345b693056bf4549820fc623fb676e3"
RUNNER = "scripts/check-impl26-functional-6564.sh"
OLD_VERIFIER = "scripts/impl26/verify_impl26_delivery_6564.py"
MODIFIED = (RUNNER, OLD_VERIFIER)
ARCHIVE_PREFIX = "docs/scavium-faucet/historical-cuts/6564-1/"
EXPECTED_ORIGINAL_SHA = {
    RUNNER: "8af2171d7cefaa23d2ee859d58459576e894bddba5e7939a4e60ec3a69d9e18c",
    OLD_VERIFIER: "cb2a9f9e3e6178805357bfe08b041f5b22f779ceca025c76ffb0536d6138b23d",
}
OPERATOR_TIMEOUT_SHA = "27eb28fda690192516adc10c06f9a5ef3ca890cf97b985adc834db6354f56c96"
REQUIRED = {
    RUNNER, OLD_VERIFIER,
    "scripts/check-impl26-functional-6564-1.sh",
    "scripts/impl26/verify_impl26_delivery_6564_1.py",
    "scripts/impl26/test_verify_impl26_delivery_6564_1.py",
    DELTA, AUDIT,
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6564_1.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6564_1.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6564_1.md",
    "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6564_1.log",
    ARCHIVE_PREFIX + RUNNER + ".original.txt",
    ARCHIVE_PREFIX + OLD_VERIFIER + ".original.txt",
}

def digest(data):
    return hashlib.sha256(data).hexdigest()

def require(condition):
    core.require(condition)

def safe(root, name):
    return core.secure_path(root, name)

def archive(name):
    return ARCHIVE_PREFIX + name + ".original.txt"

def verify(root):
    root = Path(root).resolve()
    # A sealed successor verifies current bytes and replays this exact cut
    # using independent byte copies. Historical shadows omit its manifest.
    if (root / "docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6565.txt").is_file():
        from scripts.impl26 import verify_impl26_delivery_6565 as next_cut
        return next_cut.verify(root)
    require(root.is_dir())
    values = core.read_manifest(root, MANIFEST)
    require(set(values) == {core.ROOT_PART + n for n in REQUIRED})
    # Current cut: strict hashes, no tolerance for changed source or tests.
    for key, expected in values.items():
        require(core.sha_file(safe(root, key.removeprefix(core.ROOT_PART))) == expected)

    require(core.sha_file(safe(root, OLD_MANIFEST)) == OLD_MANIFEST_SHA)
    prior = core.read_manifest(root, OLD_MANIFEST)
    require(set(EXPECTED_ORIGINAL_SHA) == set(MODIFIED))
    for name in MODIFIED:
        require(prior[core.ROOT_PART + name] == EXPECTED_ORIGINAL_SHA[name])
        require(core.sha_file(safe(root, archive(name))) == EXPECTED_ORIGINAL_SHA[name])

    current = safe(root, RUNNER).read_bytes()
    previous = safe(root, archive(RUNNER)).read_bytes()
    require(previous.count(b"-timeout=120s") == 3)
    require(current == previous.replace(b"-timeout=120s", b"-timeout=180s"))
    require(digest(current) == OPERATOR_TIMEOUT_SHA)
    # The preimage of the original 6564 verifier is preserved exactly.
    previous_verifier = safe(root, archive(OLD_VERIFIER)).read_bytes()
    require(b"def verify(root):" in previous_verifier)
    require(safe(root, OLD_VERIFIER).read_bytes() != previous_verifier)

    delta = json.loads(safe(root, DELTA).read_text("utf-8"))
    require(delta["cut"] == CUT and delta["base"] == "6564")
    require(delta["old_manifest_sha256"] == OLD_MANIFEST_SHA)
    require(delta["old_audit_bytes"] == OLD_AUDIT_BYTES)
    require(delta["old_audit_sha256"] == OLD_AUDIT_SHA)
    require(set(delta["changed"]) == set(MODIFIED))
    for name in MODIFIED:
        require(delta["changed"][name] == {
            "previous": EXPECTED_ORIGINAL_SHA[name],
            "current": core.sha_file(safe(root, name)),
            "archive": archive(name),
        })
    with safe(root, AUDIT).open("rb") as file:
        prefix = file.read(OLD_AUDIT_BYTES)
        suffix = file.read()
    require(digest(prefix) == OLD_AUDIT_SHA and b"Corte 6564.1" in suffix)
    require(suffix.startswith(b"\n"))

    # Fully rebuild historical 6564 with archived byte-for-byte preimages,
    # not just source code but original SHA manifest and audit prefix.
    names = (
        core.historical_filenames(root) | core.REQUIRED | old2.REQUIRED
        | old3.REQUIRED | old31.REQUIRED | old.REQUIRED
        | {core.MANIFEST, old2.MANIFEST, old3.MANIFEST, old31.MANIFEST,
           OLD_MANIFEST, AUDIT}
    )
    overrides = {name: archive(name) for name in MODIFIED}
    with tempfile.TemporaryDirectory(prefix="scavium-6564-1-history-") as temp:
        shadow = Path(temp) / "scavium-netgen"
        shadow.mkdir()
        core.copy_tree(root, shadow, names, overrides, OLD_AUDIT_BYTES)
        require(old.verify(shadow)["status"] == "PASS")

    return {
        "cut": CUT, "status": "PASS", "verified_files": len(values),
        "timeout_changes_reconciled": 3,
        "operator_go_timeout_default": "180s",
        "historical_6564_shadow": "PASS",
        "historical_6563_1_chain": "PASS",
        "historical_audit_prefix": "PASS",
        "hardlinks_used": False, "cross_filesystem_safe": True,
        "remote_side_effects": False,
    }

def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6564-1", required=True, action="store_true")
    parser.add_argument("--repo", default=str(ROOT))
    args = parser.parse_args(argv)
    try:
        result = verify(args.repo)
        code = 0
    except (OSError, ValueError, UnicodeError, KeyError, TypeError,
            core.IntegrityError, AssertionError):
        result = {"cut": CUT, "status": "FAIL",
                  "reason": "strict 6564.1 SHA/history verification failed",
                  "remote_side_effects": False}
        code = 1
    print(json.dumps(result, indent=2, sort_keys=True))
    return code

if __name__ == "__main__":
    raise SystemExit(main())

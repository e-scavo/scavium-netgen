#!/usr/bin/env python3
"""Verify exact 6574 inventory, preimages, RC12 evidence and 6573 history."""
import argparse
import json
from pathlib import Path
import re
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6573 as previous

CUT = "6574"
DOC = "docs/scavium-faucet/"
AUDIT = previous.AUDIT
MANIFEST = DOC + "SCAVIUM_Faucet_Impl26_SHA256_Corte6574.txt"
DELTA = DOC + "SCAVIUM_Faucet_Impl26_CAMBIOS_Corte6574.json"
ARCHIVE_PREFIX = DOC + "historical-cuts/6574/"
BASE_ZIP_SHA = "4000c5dcc81d30ddab6b12407b7110b83c2dcf6e7625c8f6bd4f8ec22ccddf90"
OLD_MANIFEST_SHA = "a1d66cb644076ffa15e63e6e8a8c3674f87c8e1c5620ad97a0aa8eb552bdbde9"
OLD_AUDIT_BYTES = 2814575
OLD_AUDIT_SHA = "d34ef8cfe570d4ba2c5ad42dda942536130234d84b4966ffe16568b46d70796d"
MODIFIED = {
    "cmd/scavium-faucet/internal/httpapi/cors.go": "b5ebec0cb1fe1c3fbf5f33eda25ecaa9e3a62a7fca89245c9089230705bd5302",
    "cmd/scavium-faucet/.agent/rules.md": "74709d692c263ecca7bd34c36f99e301ecfbb292cbe2771dcd767b59cd8327d4",
    "cmd/scavium-faucet/.agent/commands.md": "7f5495c6439f615eabb05c945f9bd1e1080ab1c0baecfaac4cc799a5380bc8a7",
}
EVIDENCE = {
    DOC+"evidence/6573-rc12/SCAVIUM_Faucet_Impl26_RC12_HANDOFF_Corte6573.md": "cbf2de31a917f188a402a69bdaa941171bb5f0741b1b7ffa9e5c6bdc25b40a32",
    DOC+"evidence/6573-rc12/SCAVIUM_Faucet_Impl26_RC12_TESTNET_Corte6573.log": "682589df7fb1333f08cde32807da9935a95013668d6decffedfc32a298711f01",
    DOC+"evidence/6573-rc12/SCAVIUM_Faucet_Impl26_RC12_verifier_local.log": "f39f5780d15cea25d0cef3ef4ff8ee5d91c7d9787a7f41d12a53992fd4dbe4cb",
    "scripts/scavium-scprov1-6573-rc12-readonly.py": "6041bc2789bcbcda0064a59691ab9db1ba49431e511fb16ed4350ffc8b397f9e",
}
NEW_FILES = {
    "cmd/scavium-faucet/internal/httpapi/rc_browser_roles_iter6574_test.go",
    "scripts/check-impl26-functional-6574.sh",
    "scripts/accept-impl26-rc-web-readonly-6574.py",
    "scripts/test_accept_impl26_rc_web_readonly_6574.py",
    "scripts/prepare-impl26-testnet-build-6574.sh",
    "scripts/impl26/verify_impl26_delivery_6574.py",
    DOC+"SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6574.log",
    *{DOC+f"SCAVIUM_Faucet_Impl26_{kind}_Corte6574.md" for kind in (
        "ENTREGA", "HANDOFF", "PROXIMA_TAREA", "PROMPT_MAESTRO", "X5", "RC_MATRIZ", "RC_RUNBOOK")},
    *EVIDENCE,
}
PREIMAGES = {ARCHIVE_PREFIX+n+".original.txt" for n in MODIFIED}
REQUIRED = set(MODIFIED) | NEW_FILES | PREIMAGES | {AUDIT, DELTA}
safe, require, digest, check_sha = previous.safe, previous.require, previous.digest, previous.check_sha


def archive(name):
    return ARCHIVE_PREFIX+name+".original.txt"


def read_manifest(root):
    values = {}
    for line in safe(root, MANIFEST).read_text("utf-8").splitlines():
        match = re.fullmatch(r"([a-f0-9]{64})  scavium-netgen/([A-Za-z0-9_./-]+)", line)
        require(match is not None, "manifest_invalid", MANIFEST)
        value, name = match.groups()
        require(name not in values, "manifest_duplicate", MANIFEST)
        values[name] = value
    require(set(values)==REQUIRED, "manifest_inventory_mismatch", MANIFEST)
    return values


def expected_delta(manifest):
    return dict(cut=CUT, base="6573", base_zip_sha256=BASE_ZIP_SHA,
                base_manifest_sha256=OLD_MANIFEST_SHA,
                base_audit_bytes=OLD_AUDIT_BYTES, base_audit_sha256=OLD_AUDIT_SHA,
                modified={n:dict(previous=h, current=manifest[n], archive=archive(n))
                          for n,h in sorted(MODIFIED.items())},
                new_files=sorted(NEW_FILES), frozen_contract="6572 r2",
                historical_6571_1_original_audit_available=False,
                rc12_evidence_sha256=EVIDENCE)


def verification_names(root):
    return previous.verification_names(root) | REQUIRED | {MANIFEST}


def verify(root=ROOT):
    root=Path(root).resolve()
    check_sha(root, previous.MANIFEST, OLD_MANIFEST_SHA)
    audit=safe(root, AUDIT).read_bytes()
    require(digest(audit[:OLD_AUDIT_BYTES])==OLD_AUDIT_SHA, "base_audit_prefix_changed", AUDIT)
    require(audit[OLD_AUDIT_BYTES:].startswith(b"\n\n## Corte 6574"), "audit_append_missing", AUDIT)
    manifest=read_manifest(root)
    for n,h in sorted(manifest.items()):
        check_sha(root,n,h)
    for n,h in sorted(MODIFIED.items()):
        check_sha(root,archive(n),h)
        require(manifest[n]!=h,"unchanged_modified_file",n)
    for n,h in EVIDENCE.items():
        check_sha(root,n,h)
    # Evidence is historical bytes, not a new operational run. Verify exit and
    # exact scoped count; do NOT execute the historical verifier remotely.
    log=safe(root, DOC+"evidence/6573-rc12/SCAVIUM_Faucet_Impl26_RC12_TESTNET_Corte6573.log").read_text("utf-8")
    require("PASS 52 checks" in log and "Resultado final: 0" in log and
            "SCPROV1 RC1/RC2 SCOPED READ-ONLY ACCEPTANCE: PASS" in log and
            len([l for l in log.splitlines() if l.endswith(": PASS")])==53,
            "historical_rc12_scope_invalid")
    actual_delta=json.loads(safe(root, DELTA).read_text("utf-8"),
                           object_pairs_hook=previous.previous.previous.strict_json.unique_pairs)
    require(actual_delta==expected_delta(manifest),"delta_scope_invalid",DELTA)
    # Reconstruct the prior projection with authentic preimages only, never
    # overwrite historical sealed files in the current repository.
    with tempfile.TemporaryDirectory(prefix="scavium-6574-shadow-") as tmp:
        shadow=Path(tmp)/"scavium-netgen"
        shadow.mkdir()
        for n in sorted(previous.verification_names(root)):
            data=safe(root,archive(n) if n in MODIFIED else n).read_bytes()
            p=shadow/n
            p.parent.mkdir(parents=True,exist_ok=True)
            p.write_bytes(data[:OLD_AUDIT_BYTES] if n==AUDIT else data)
        old=previous.verify(shadow)
        require(old.get("status")=="PASS" and old.get("frozen_contract")=="PASS",
                "historical_6573_shadow_failed")
    return dict(cut=CUT,status="PASS",verified_files=len(manifest),
                historical_6573_shadow="PASS",base_audit_prefix="PASS",
                rc12_evidence_bytes="PASS",rc12_operator_scope="52/52 PASS, exit 0",
                historical_6572_1_shadow=old["historical_6572_1_shadow"],
                historical_6572_shadow=old["historical_6572_shadow"],
                historical_6571_1_non_audit=old["historical_6571_1_non_audit"],
                historical_6571_1_original_audit=old["historical_6571_1_original_audit"],
                frozen_contract="PASS",remote_side_effects=False)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-cut-6574",action="store_true",required=True)
    parser.add_argument("--repo",default=str(ROOT))
    args=parser.parse_args()
    try:
        result,rc=verify(args.repo),0
    except Exception as exc:
        result,rc=dict(cut=CUT,status="FAIL",diagnostic=getattr(exc,"details",
                      dict(condition="verification_failed",type=type(exc).__name__,reason=str(exc)))),1
    print(json.dumps(result,sort_keys=True,indent=2))
    return rc


if __name__=="__main__":
    sys.exit(main())

#!/usr/bin/env python3
"""Impl26/6560.1: reconcile three operator-side changes without weakening checks."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT=Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0,str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6560 as v6560

AUDIT=v6560.AUDIT
SEALED_ORIGINAL='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560_ENTREGADO.txt'
REPAIRED=v6560.NEW
NEW='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560_1.txt'
ORIGINAL_SHA='d942293f0be4175e78b8aa42dc9c2e7749ad7524a869653b9612b5ff1dea8cef'
REPAIRED_SHA='7d21af034c9580d13058cc655f2cf94997981e753fe8b3c45f187338a18c96a8'
AUDIT_PREFIX_BYTES=2745276
AUDIT_PREFIX_SHA='7b2964e5f3d75d23ee9483b2df728ed3f02af6ac10b192d1ddedbc4a8c39af3a'
AUDIT_6560_1_BYTES=2747462
AUDIT_6560_1_SHA='6f4b0c6c648aa3df04b4418f92ef8d34988943e8d25768964d6ff76b7e77b02a'
CANONICAL_GO_TEST='scavium-netgen/cmd/scavium-faucet/internal/faucet/wallet_store_stage_iter6560_test.go'
CANONICAL_GO_SHA='2bd94c4e627e7ef395f78db27b22fdbf9705e29662df771bbddd39ae97c23f5e'
# Complete, fixed allowlist; no dynamic/digest auto-acceptance from working files.
APPROVED_CHANGES={
    'scavium-netgen/cmd/scavium-faucet/internal/faucet/wallet_store_stage_iter6560_test.go': ('bac1e12eda5f45b39c0540195cb78371b7c9da5519e8eea1eecfa8b018a00722', '336d4cf2024e9c2dbfba916cd05abfd2c31968763cb4afd5813ecafead9837ff'),
    'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite/wallet_busy_probe_iter6560_test.go': ('69c70825743a17d0a5a62eb2234047190fcda2d6dbead5485999e1cf4bbab0cd', '156585fa456de8a8671bbd37f2d5943bc012d5e706b58e6a8607d00253af3298'),
    'scavium-netgen/scripts/check-impl26-functional-6560.sh': ('d526b3ba3dbeff5770dd96417f8789712faee078f40218fb1eb78751570604b3', 'f192b4024eeba70d4478d3aae028ae34227d8a9c29402f21cd6d93a30c770b3e'),
}
REQUIRED_NEW={
 'scavium-netgen/cmd/scavium-faucet/internal/faucet/wallet_store_stage_iter6560_test.go',
 'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite/wallet_busy_probe_iter6560_test.go',
 'scavium-netgen/scripts/check-impl26-functional-6560.sh',
 'scavium-netgen/scripts/check-impl26-functional-6560-1.sh',
 'scavium-netgen/scripts/impl26/verify_impl26_delivery_6560_1.py',
 'scavium-netgen/scripts/impl26/test_verify_impl26_delivery_6560_1.py',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560.txt',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560_ENTREGADO.txt',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6560_1.md',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6560_1.md',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6560_1.md',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6560_1.log',
 'scavium-netgen/'+AUDIT,
}

def sha_bytes(content: bytes) -> str:
    return hashlib.sha256(content).hexdigest()

def validate_reconciliation(original,corrected):
    v6560.require(set(original)==set(corrected))
    diff={k:(original[k],corrected[k]) for k in original if original[k]!=corrected[k]}
    v6560.require(diff==APPROVED_CHANGES)

def check_6560_chain(root):
    previous=v6560.parse_manifest(root/v6560.OLD)
    expected=v6560.parse_manifest(root/REPAIRED)
    v6560.require(set(expected)=={v6560.ROOT_PART+x for x in v6560.REQUIRED})
    v6560.require(previous.get(v6560.ROOT_PART+AUDIT)==v6560.PREFIX_HASH)
    v6560.check_entries(root,previous,v6560.ROOT_PART+AUDIT)
    # Preserve the historical 6560 digest, and explicitly attest the sole
    # formatting-only variation found in the complete operator ZIP 6560.1.
    v6560.require(expected[CANONICAL_GO_TEST]=='336d4cf2024e9c2dbfba916cd05abfd2c31968763cb4afd5813ecafead9837ff')
    v6560.check_entries(root,{k:d for k,d in expected.items() if k != CANONICAL_GO_TEST},v6560.ROOT_PART+AUDIT)
    gp=root.joinpath(*Path(CANONICAL_GO_TEST).parts[1:])
    v6560.require(gp.is_file() and not gp.is_symlink() and v6560.sha(gp)==CANONICAL_GO_SHA)
    # The 6560 manifest sealed the original audit, whose exact byte prefix is
    # now checked independently; never rewrite or suppress historical audit data.
    v6560.require(expected.get(v6560.ROOT_PART+AUDIT)==AUDIT_PREFIX_SHA)

def verify(repo):
    root=Path(repo).resolve()
    v6560.require(root.is_dir())
    sealed=root/SEALED_ORIGINAL
    repaired=root/REPAIRED
    v6560.require(v6560.sha(sealed)==ORIGINAL_SHA)
    v6560.require(v6560.sha(repaired)==REPAIRED_SHA)
    original=v6560.parse_manifest(sealed)
    corrected=v6560.parse_manifest(repaired)
    validate_reconciliation(original,corrected)
    # History checks equivalent to the original 6560 verifier, but audit
    # is intentionally append-only and must be checked by sealed byte prefix.
    check_6560_chain(root)
    audit=root/AUDIT
    v6560.require(audit.is_file() and not audit.is_symlink() and audit.stat().st_size>AUDIT_PREFIX_BYTES)
    with audit.open('rb') as f:
        prefix=f.read(AUDIT_PREFIX_BYTES)
        suffix=f.read()
    v6560.require(sha_bytes(prefix)==AUDIT_PREFIX_SHA and b'6560.1' in suffix)
    current=v6560.parse_manifest(root/NEW)
    v6560.require(set(current)==REQUIRED_NEW)
    v6560.check_entries(root,current,v6560.ROOT_PART+AUDIT)
    v6560.require(audit.stat().st_size>=AUDIT_6560_1_BYTES)
    with audit.open('rb') as f:
        v6560.require(sha_bytes(f.read(AUDIT_6560_1_BYTES))==AUDIT_6560_1_SHA)
    return {'cut':'6560.1','status':'PASS','verified_files':len(current),
            'reconciled_6560_files':len(APPROVED_CHANGES),
            'original_6560_manifest_archived':True,
            '6560_manifest_chain':'PASS',
            'historical_6560_audit_prefix':'PASS',
            'remote_side_effects':False}

def main(argv=None):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6560-1',action='store_true',required=True)
    parser.add_argument('--repo',default=str(ROOT))
    args=parser.parse_args(argv)
    try:
        result=verify(args.repo)
    except (OSError,ValueError,UnicodeError,v6560.IntegrityError):
        result={'cut':'6560.1','status':'FAIL','reason':'6560.1 sealed reconciliation / integrity failure',
                'remote_side_effects':False}
    print(json.dumps(result,sort_keys=True,indent=2))
    return 0 if result['status']=='PASS' else 1

if __name__=='__main__':
    sys.exit(main())

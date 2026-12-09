#!/usr/bin/env python3
"""Impl26/6560.2: sealed, explicit formatting reconciliation with historical provenance."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT=Path(__file__).resolve().parents[2]
if str(ROOT) not in sys.path:
    sys.path.insert(0,str(ROOT))
from scripts.impl26 import verify_impl26_delivery_6560 as base
from scripts.impl26 import verify_impl26_delivery_6560_1 as previous

AUDIT=base.AUDIT
M1_ARCH='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560_1_ENTREGADO.txt'
V1_ARCH='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VERIFICADOR_Corte6560_1_ENTREGADO.txt'
M1_ARCH_SHA='87d11da093e4043578a2b005810ecb837c0a70558591c654130b1cdf6a6b093e'
V1_ARCH_SHA='1cde3bf3de69e8ac08ad1274fbf64157a868f91eb52bdcec1bf97b8cffea1156'
M1_NEW_SHA='2efe42a21757634d6f0d1d540f733a1bd34c316fdbe59783f77d3b9c0bffc693'
V1_NEW_SHA='702bb1e485efaf6abf54170930f269f902983c90abdb4b05ff2dca3f6428148f'
GO='scavium-netgen/cmd/scavium-faucet/internal/faucet/wallet_store_stage_iter6560_test.go'
GO_OLD='336d4cf2024e9c2dbfba916cd05abfd2c31968763cb4afd5813ecafead9837ff'
GO_NEW='2bd94c4e627e7ef395f78db27b22fdbf9705e29662df771bbddd39ae97c23f5e'
AUDIT_PREFIX_BYTES=2747462
AUDIT_PREFIX_SHA='6f4b0c6c648aa3df04b4418f92ef8d34988943e8d25768964d6ff76b7e77b02a'
NEW='docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560_2.txt'
REQUIRED_NEW={
 GO,
 'scavium-netgen/scripts/impl26/verify_impl26_delivery_6560_1.py',
 'scavium-netgen/scripts/impl26/verify_impl26_delivery_6560_2.py',
 'scavium-netgen/scripts/impl26/test_verify_impl26_delivery_6560_2.py',
 'scavium-netgen/scripts/check-impl26-functional-6560-2.sh',
 'scavium-netgen/'+M1_ARCH,
 'scavium-netgen/'+V1_ARCH,
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560_1.txt',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6560_2.md',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6560_2.md',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6560_2.md',
 'scavium-netgen/docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6560_2.log',
 'scavium-netgen/'+AUDIT,
}

def sha_bytes(b):return hashlib.sha256(b).hexdigest()

def validate_exact_difference(archived,current):
    base.require(set(archived)==set(current))
    changes={k:(archived[k],current[k]) for k in archived if archived[k]!=current[k]}
    base.require(changes=={
        GO:(GO_OLD,GO_NEW),
        'scavium-netgen/scripts/impl26/verify_impl26_delivery_6560_1.py':(V1_ARCH_SHA,V1_NEW_SHA),
    })

def check_history(repo):
    root=Path(repo).resolve()
    base.require(root.is_dir())
    base.require(base.sha(root/M1_ARCH)==M1_ARCH_SHA)
    base.require(base.sha(root/V1_ARCH)==V1_ARCH_SHA)
    base.require(base.sha(root/previous.NEW)==M1_NEW_SHA)
    v1=root/'scripts/impl26/verify_impl26_delivery_6560_1.py'
    base.require(base.sha(v1)==V1_NEW_SHA)
    old=base.parse_manifest(root/M1_ARCH)
    new=base.parse_manifest(root/previous.NEW)
    validate_exact_difference(old,new)
    # The historical 6560.1 chain still verifies every original entry,
    # its archived 6560-manifest, and its audit SHA256 prefix.
    base.require(previous.verify(root)['status']=='PASS')
    audit=root/AUDIT
    base.require(audit.is_file() and not audit.is_symlink() and audit.stat().st_size>AUDIT_PREFIX_BYTES)
    with audit.open('rb') as f:
        base.require(sha_bytes(f.read(AUDIT_PREFIX_BYTES))==AUDIT_PREFIX_SHA)
        suffix=f.read()
    base.require(b'6560.2' in suffix)
    return True

def verify(repo):
    root=Path(repo).resolve()
    check_history(root)
    current=base.parse_manifest(root/NEW)
    base.require(set(current)==REQUIRED_NEW)
    base.check_entries(root,current)
    return {'cut':'6560.2','status':'PASS','verified_files':len(current),
            'historical_6560_1_files_preserved':True,
            'historical_manifests_archived':True,
            'format_only_reconciled_files':1,
            'historical_audit_prefix':'PASS',
            'remote_side_effects':False}

def main(argv=None):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check-cut-6560-2',action='store_true',required=True)
    parser.add_argument('--repo',default=str(ROOT))
    args=parser.parse_args(argv)
    try:
        result=verify(args.repo)
    except (OSError,ValueError,UnicodeError,base.IntegrityError,KeyError):
        result={'cut':'6560.2','status':'FAIL','reason':'6560.2 SHA256 / sealed history failure',
                 'remote_side_effects':False}
    print(json.dumps(result,sort_keys=True,indent=2))
    return 0 if result['status']=='PASS' else 1

if __name__=='__main__':sys.exit(main())

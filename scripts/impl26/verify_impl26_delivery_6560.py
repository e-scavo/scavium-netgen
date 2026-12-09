#!/usr/bin/env python3
"""Impl26/6560: strict SHA256, preserved 6559 files, audit prefix and delivery."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

ROOT_PART = 'scavium-netgen/'
AUDIT = 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
OLD = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6559.txt'
NEW = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6560.txt'
# Values sealed from the exact complete 6559 operator ZIP (not generated from
# the current mutable files during validation).
PREFIX_BYTES = 2741173
PREFIX_HASH = '056e3fb0b1eb921297a43580579294793e4034f159ec57b473bb3f84643b8b1c'
REQUIRED = (
 'cmd/scavium-faucet/internal/faucet/persistent_service.go',
 'cmd/scavium-faucet/internal/faucet/wallet_store_stage_iter6560_test.go',
 'cmd/scavium-faucet/internal/httpapi/handler.go',
 'cmd/scavium-faucet/internal/httpapi/wallet_infra_diagnostic_iter6560.go',
 'cmd/scavium-faucet/internal/httpapi/wallet_infra_diagnostic_iter6560_test.go',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_busy_probe_iter6560_test.go',
 'scripts/check-impl26-functional-6560.sh',
 'scripts/impl26/verify_impl26_delivery_6560.py',
 'scripts/impl26/test_verify_impl26_delivery_6560.py',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_PROOF_503_Corte6560.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6560.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6560.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6560.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6560.log',
 AUDIT,
)
ENTRY = re.compile(r'^([0-9a-f]{64})  (scavium-netgen/(?:cmd/scavium-faucet/internal/(?:faucet|httpapi|store/sqlite)|scripts|docs/scavium-faucet)/[A-Za-z0-9_.\-/]+)$')

class IntegrityError(Exception):
 pass

def require(ok):
 if not ok: raise IntegrityError('6560 SHA256 / append-only verification failed')

def sha(path):
 h=hashlib.sha256()
 with path.open('rb') as f:
  for data in iter(lambda:f.read(1024*1024),b''): h.update(data)
 return h.hexdigest()

def parse_manifest(path):
 require(path.is_file() and not path.is_symlink() and path.stat().st_size<=1024*1024)
 out={}
 for line in path.read_text(encoding='utf-8').splitlines():
  if not line.strip() or line.startswith('#'): continue
  m=ENTRY.fullmatch(line)
  require(m is not None)
  digest,name=m.groups()
  parts=Path(name).parts
  require(name not in out and len(parts)>=3 and parts[0]=='scavium-netgen' and all(part not in ('.','..') for part in parts))
  out[name]=digest
 require(bool(out))
 return out

def check_entries(root,entries,except_path=''):
 for name,digest in entries.items():
  if name==except_path: continue
  p=root.joinpath(*Path(name).parts[1:])
  require(p.is_file() and not p.is_symlink() and p.resolve().is_relative_to(root.resolve()) and sha(p)==digest)

def verify(repo):
 root=Path(repo).resolve()
 require(root.is_dir())
 previous=parse_manifest(root/OLD)
 expected=parse_manifest(root/NEW)
 require(set(expected)=={ROOT_PART+x for x in REQUIRED})
 require(previous.get(ROOT_PART+AUDIT)==PREFIX_HASH)
 check_entries(root,previous,ROOT_PART+AUDIT)
 check_entries(root,expected)
 audit=root/AUDIT
 require(audit.is_file() and not audit.is_symlink() and audit.stat().st_size>PREFIX_BYTES)
 with audit.open('rb') as f:
  prefix=f.read(PREFIX_BYTES)
  suffix=f.read()
 require(hashlib.sha256(prefix).hexdigest()==PREFIX_HASH and b'6560' in suffix and len(suffix)>100)
 return {'cut':6560,'status':'PASS','verified_files':len(expected),'historical_6559_files_unchanged':True,'historical_audit_prefix':'PASS','remote_side_effects':False}

def main(argv=None):
 parser=argparse.ArgumentParser(description=__doc__)
 parser.add_argument('--check-cut-6560',action='store_true',required=True)
 parser.add_argument('--repo',default=str(Path(__file__).resolve().parents[2]))
 args=parser.parse_args(argv)
 try:
  result=verify(args.repo)
 except (OSError,ValueError,UnicodeError,IntegrityError):
  result={'cut':6560,'status':'FAIL','reason':'6560 SHA256 / append-only verification failed','remote_side_effects':False}
 print(json.dumps(result,indent=2,sort_keys=True))
 return 0 if result['status']=='PASS' else 1

if __name__=='__main__':sys.exit(main())

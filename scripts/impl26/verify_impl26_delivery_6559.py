#!/usr/bin/env python3
"""Impl26/6559: verify the differential and append-only history offline."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

PREFIX_BYTES = 2739447
PREFIX_HASH = '0dbfc2ef631601f206753760c754e665f888b6fc0916f4dde596e73f7d64811f'
AUDIT = 'docs/scavium-faucet/phasex-impl26-static-implementation-audit.md'
MANIFEST_OLD = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6558.txt'
MANIFEST_NEW = 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6559.txt'
ENTRY = re.compile(r'^([0-9a-f]{64})  (scavium-netgen/(?:cmd/scavium-faucet/internal/store/sqlite|scripts|docs/scavium-faucet)/[^\n]+)$')
REQUIRED = (
 'cmd/scavium-faucet/internal/store/sqlite/store.go',
 'cmd/scavium-faucet/internal/store/sqlite/wallet_challenge_atomic_update_iter6559_test.go',
 'scripts/check-impl26-functional-6559.sh',
 'scripts/impl26/verify_impl26_delivery_6559.py',
 'scripts/impl26/test_verify_impl26_delivery_6559.py',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_WALLET_PROOF_503_Corte6559.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6559.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6559.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6559.md',
 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_VALIDACIONES_Corte6559.log',
 AUDIT,
)

class IntegrityError(Exception):
 pass

def require(condition):
 if not condition:
  raise IntegrityError('6559 integrity or append-only check failed')

def sha(path):
 h = hashlib.sha256()
 with path.open('rb') as f:
  for chunk in iter(lambda: f.read(1024 * 1024), b''):
   h.update(chunk)
 return h.hexdigest()

def parse_manifest(path):
 require(path.is_file() and not path.is_symlink() and path.stat().st_size <= 1024 * 1024)
 entries={}
 for line in path.read_text(encoding='utf-8').splitlines():
  if not line.strip() or line.startswith('#'):
   continue
  m = ENTRY.fullmatch(line)
  require(m is not None)
  digest, name = m.groups()
  relative = Path(name)
  require(name not in entries and len(relative.parts) > 2 and relative.parts[0] == 'scavium-netgen')
  require(all(x not in ('.','..') for x in relative.parts))
  entries[name]=digest
 require(bool(entries))
 return entries

def check_entries(root, entries, except_path=''):
 for name, digest in entries.items():
  if name == except_path:
   continue
  relative = Path(name)
  f=root.joinpath(*relative.parts[1:])
  require(f.is_file() and not f.is_symlink() and f.resolve().is_relative_to(root.resolve()) and sha(f) == digest)

def verify(repo):
 root = Path(repo).resolve()
 require(root.is_dir())
 previous=parse_manifest(root/MANIFEST_OLD)
 expected=parse_manifest(root/MANIFEST_NEW)
 require(set(expected) == {'scavium-netgen/'+x for x in REQUIRED})
 check_entries(root, previous, 'scavium-netgen/'+AUDIT)
 check_entries(root, expected)
 audit=root/AUDIT
 require(audit.is_file() and not audit.is_symlink() and audit.stat().st_size > PREFIX_BYTES)
 with audit.open('rb') as f:
  prefix=f.read(PREFIX_BYTES)
  suffix=f.read()
 require(hashlib.sha256(prefix).hexdigest()==PREFIX_HASH and b'6559' in suffix and len(suffix)>100)
 require(previous['scavium-netgen/'+AUDIT] == PREFIX_HASH)
 return {'cut':6559,'status':'PASS','verified_files':len(expected),'historical_6558_files_unchanged':True,'historical_audit_prefix':'PASS','remote_side_effects':False}

def main(argv=None):
 p=argparse.ArgumentParser(description=__doc__)
 p.add_argument('--check-cut-6559',action='store_true',required=True)
 p.add_argument('--repo',default=str(Path(__file__).resolve().parents[2]))
 args=p.parse_args(argv)
 try:
  result=verify(args.repo)
 except (OSError,ValueError,UnicodeError,IntegrityError):
  result={'cut':6559,'status':'FAIL','reason':'6559 integrity or append-only check failed','remote_side_effects':False}
 print(json.dumps(result,indent=2,sort_keys=True))
 return 0 if result['status']=='PASS' else 1

if __name__=='__main__':
 sys.exit(main())

"""Impl26 6560.1 strict-manifest reconciler regression/negative checks."""
from pathlib import Path
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6560_1 as v
from scripts.impl26.verify_impl26_delivery_6560 import IntegrityError

class Reconcile65601Tests(unittest.TestCase):
 def sample(self):
  original={k:old for k,(old,new) in v.APPROVED_CHANGES.items()}
  corrected={k:new for k,(old,new) in v.APPROVED_CHANGES.items()}
  return original,corrected

 def test_exact_three_changes_accepted(self):
  old,new=self.sample();v.validate_reconciliation(old,new)

 def test_missing_change_rejected(self):
  old,new=self.sample(); key=next(iter(new));new[key]=old[key]
  with self.assertRaises(IntegrityError):v.validate_reconciliation(old,new)

 def test_unlisted_change_rejected(self):
  old,new=self.sample();old['scavium-netgen/scripts/other.sh']='a'*64
  new['scavium-netgen/scripts/other.sh']='b'*64
  with self.assertRaises(IntegrityError):v.validate_reconciliation(old,new)

 def test_missing_entry_rejected(self):
  old,new=self.sample();del new[next(iter(new))]
  with self.assertRaises(IntegrityError):v.validate_reconciliation(old,new)

 def test_swapped_digest_rejected(self):
  old,new=self.sample();k=next(iter(new));new[k]='0'*64
  with self.assertRaises(IntegrityError):v.validate_reconciliation(old,new)

 def test_original_manifest_archive_unchanged(self):
  path=v.ROOT/v.SEALED_ORIGINAL
  self.assertEqual(v.v6560.sha(path),v.ORIGINAL_SHA)

 def test_reconciled_manifest_sha_sealed(self):
  path=v.ROOT/v.REPAIRED
  self.assertEqual(v.v6560.sha(path),v.REPAIRED_SHA)

 def test_historical_audit_prefix_unchanged(self):
  with (v.ROOT/v.AUDIT).open('rb') as f:
   self.assertEqual(v.sha_bytes(f.read(v.AUDIT_PREFIX_BYTES)),v.AUDIT_PREFIX_SHA)

 def test_6560_manifest_chain_accepted(self):
  v.check_6560_chain(v.ROOT)

if __name__=='__main__': unittest.main()

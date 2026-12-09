"""Impl26 6560.2: archive, exact allowlist, and manifest regression."""
import hashlib
from pathlib import Path
import unittest
from scripts.impl26 import verify_impl26_delivery_6560_2 as v
from scripts.impl26.verify_impl26_delivery_6560 import IntegrityError

class Sealed65602Tests(unittest.TestCase):
 def sample(self):
  k=v.GO
  ver='scavium-netgen/scripts/impl26/verify_impl26_delivery_6560_1.py'
  return ({k:v.GO_OLD,ver:v.V1_ARCH_SHA}, {k:v.GO_NEW,ver:v.V1_NEW_SHA})

 def test_exact_format_diff_accepted(self):
  a,b=self.sample();v.validate_exact_difference(a,b)

 def test_unlisted_change_fails_closed(self):
  a,b=self.sample();a['scavium-netgen/x']='0'*64;b['scavium-netgen/x']='1'*64
  with self.assertRaises(IntegrityError):v.validate_exact_difference(a,b)

 def test_missing_entry_fails_closed(self):
  a,b=self.sample();b.pop(v.GO)
  with self.assertRaises(IntegrityError):v.validate_exact_difference(a,b)

 def test_unexpected_go_digest_fails_closed(self):
  a,b=self.sample();b[v.GO]='0'*64
  with self.assertRaises(IntegrityError):v.validate_exact_difference(a,b)

 def test_historical_manifest_archive(self):
  self.assertEqual(v.base.sha(v.ROOT/v.M1_ARCH),v.M1_ARCH_SHA)

 def test_historical_verifier_archive(self):
  self.assertEqual(v.base.sha(v.ROOT/v.V1_ARCH),v.V1_ARCH_SHA)

 def test_current_go_exact_sha(self):
  self.assertEqual(v.base.sha(v.ROOT.joinpath(*Path(v.GO).parts[1:])),v.GO_NEW)

 def test_audit_prefix_pinned(self):
  with (v.ROOT/v.AUDIT).open('rb') as f:
   self.assertEqual(hashlib.sha256(f.read(v.AUDIT_PREFIX_BYTES)).hexdigest(),v.AUDIT_PREFIX_SHA)

 def test_historical_chain_verified(self):
  self.assertTrue(v.check_history(v.ROOT))

 def test_full_delivery_manifest(self):
  self.assertEqual(v.verify(v.ROOT)['status'],'PASS')

if __name__=='__main__':unittest.main()

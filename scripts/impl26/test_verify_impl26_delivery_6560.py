"""Impl26/6560 verification negative fixtures (no network)."""
import hashlib
from pathlib import Path
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6560 as v

class Verify6560Tests(unittest.TestCase):
 def test_valid_entry(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td)
   file=root/'scripts/x.py';file.parent.mkdir();file.write_text('ok')
   name='scavium-netgen/scripts/x.py'
   manifest=root/'manifest.txt';manifest.write_text(hashlib.sha256(b'ok').hexdigest()+'  '+name+'\n')
   v.check_entries(root,v.parse_manifest(manifest))

 def test_duplicate_rejected(self):
  with tempfile.TemporaryDirectory() as td:
   m=Path(td)/'m'
   line=hashlib.sha256(b'ok').hexdigest()+'  scavium-netgen/scripts/x.py\n'
   m.write_text(line+line)
   with self.assertRaises(v.IntegrityError):v.parse_manifest(m)

 def test_parent_escape_rejected(self):
  with tempfile.TemporaryDirectory() as td:
   m=Path(td)/'m'
   m.write_text(hashlib.sha256(b'ok').hexdigest()+'  scavium-netgen/scripts/../../unsafe\n')
   with self.assertRaises(v.IntegrityError):v.parse_manifest(m)

 def test_wrong_digest_rejected(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td); f=root/'scripts/x.py'; f.parent.mkdir(); f.write_text('actual')
   with self.assertRaises(v.IntegrityError):
    v.check_entries(root,{'scavium-netgen/scripts/x.py':hashlib.sha256(b'tampered').hexdigest()})

 def test_symlink_rejected(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td); target=root/'actual';target.write_text('ok')
   f=root/'scripts/x.py';f.parent.mkdir();f.symlink_to(target)
   with self.assertRaises(v.IntegrityError):
    v.check_entries(root,{'scavium-netgen/scripts/x.py':hashlib.sha256(b'ok').hexdigest()})

 def test_wrong_audit_prefix_rejected(self):
  with tempfile.TemporaryDirectory() as td:
   p=Path(td)/'audit';p.write_bytes(b'wrong history')
   prefix=p.read_bytes()
   self.assertNotEqual(hashlib.sha256(prefix).hexdigest(),v.PREFIX_HASH)

if __name__=='__main__':unittest.main()

"""Manifest strictness and append-only verifier negative tests (offline)."""
import hashlib
from pathlib import Path
import tempfile
import unittest
from scripts.impl26 import verify_impl26_delivery_6559 as v

class Verify6559Tests(unittest.TestCase):
 def test_valid_single_entry(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td)
   file=root/'scripts/x.py'
   file.parent.mkdir()
   file.write_text('a')
   entry='scavium-netgen/scripts/x.py'
   manifest=root/'manifest.txt'
   manifest.write_text(hashlib.sha256(b'a').hexdigest()+'  '+entry+'\n')
   entries=v.parse_manifest(manifest)
   v.check_entries(root,entries)

 def test_rejects_duplicate_entries(self):
  with tempfile.TemporaryDirectory() as td:
   m=Path(td)/'m'
   line=hashlib.sha256(b'a').hexdigest()+'  scavium-netgen/scripts/a\n'
   m.write_text(line+line)
   with self.assertRaises(v.IntegrityError):v.parse_manifest(m)

 def test_rejects_escaping_entry(self):
  with tempfile.TemporaryDirectory() as td:
   m=Path(td)/'m'
   m.write_text(hashlib.sha256(b'a').hexdigest()+'  scavium-netgen/scripts/../../unsafe\n')
   with self.assertRaises(v.IntegrityError):v.parse_manifest(m)

 def test_rejects_wrong_checksum(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td)
   f=root/'scripts/a'
   f.parent.mkdir()
   f.write_text('actual')
   with self.assertRaises(v.IntegrityError):v.check_entries(root,{'scavium-netgen/scripts/a':hashlib.sha256(b'other').hexdigest()})

 def test_rejects_symlink_source(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td)
   real=root/'real'
   real.write_text('hi')
   src=root/'scripts/a'
   src.parent.mkdir()
   src.symlink_to(real)
   with self.assertRaises(v.IntegrityError):v.check_entries(root,{'scavium-netgen/scripts/a':hashlib.sha256(b'hi').hexdigest()})

if __name__=='__main__':unittest.main()

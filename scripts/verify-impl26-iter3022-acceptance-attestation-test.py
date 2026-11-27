#!/usr/bin/env python3
"""Adversarial tests for offline attestation; no blockchain or Go suite required."""
import importlib.util
from pathlib import Path
import tempfile
from unittest.mock import patch

script = Path(__file__).with_name('verify-impl26-iter3021-acceptance-attestation.py')
spec = importlib.util.spec_from_file_location('impl26_attestation', script)
a = importlib.util.module_from_spec(spec)
spec.loader.exec_module(a)

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    for rel in ('phasex-contract-ledger.json', 'phasex-x7-offline-evidence.json',
                'packages/normal/full.jsonl', 'packages/race/full.jsonl',
                'transversal/summary.txt', 'multiprocess/summary.txt', 'owner/summary.txt'):
        p = root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text('PASS\n')
    (root / 'acceptance.pass').write_text('PASS complete offline acceptance: ' + str(root) + '\n')
    with patch.object(a, 'source_fingerprint', return_value='fixed-source'):
        a.publish(root, 'fixed-source')
        a.verify(root)
        def rejected(fn):
            try:
                fn()
            except (ValueError, OSError):
                return
            raise AssertionError('corruption accepted')
        p = root / 'packages/normal/full.jsonl'
        p.write_text('CORRUPTED')
        rejected(lambda: a.verify(root))
        p.write_text('PASS\n')
        (root / 'owner/summary.txt').unlink()
        rejected(lambda: a.verify(root))
        (root / 'owner/summary.txt').write_text('PASS\n')
        (root / 'acceptance.pass').unlink()
        rejected(lambda: a.verify(root))
        (root / 'acceptance.pass').write_text('PASS complete offline acceptance: ' + str(root) + '\n')
        rejected(lambda: a.publish(root, 'stale-source'))
        (root / 'acceptance.pass').write_text('FORGED PASS\n')
        rejected(lambda: a.verify(root))
        (root / 'acceptance.pass').write_text('PASS complete offline acceptance: ' + str(root) + '\n')
        (root / 'owner/summary.txt').unlink()
        (root / 'owner/summary.txt').symlink_to(root / 'multiprocess/summary.txt')
        rejected(lambda: a.verify(root))
        (root / 'owner/summary.txt').unlink()
        (root / 'owner/summary.txt').write_text('PASS\n')
        (root / 'owner/nested').mkdir()
        (root / 'owner/nested/escape').symlink_to(root / 'multiprocess', target_is_directory=True)
        rejected(lambda: a.verify(root))
        (root / 'owner/nested/escape').unlink()
        (root / 'owner/nested').rmdir()
        a.verify(root)
        # Iter 3035: an unrelated run's marker must never attest this run.
        marker = root / 'acceptance.pass'
        marker.write_text('PASS complete offline acceptance: /unrelated/run\n')
        rejected(lambda: a.verify(root))
        marker.write_text('PASS complete offline acceptance: ' + str(root) + '\n')
        a.verify(root)
        # Iter 3037: trailing bytes on a marker invalidate it.
        marker.write_text('PASS complete offline acceptance: ' + str(root) + '\nEXTRA')
        rejected(lambda: a.verify(root))
        marker.write_text('PASS complete offline acceptance: ' + str(root) + '\n')
        a.verify(root)
        # Iter 3030: additional evidence is now covered by the manifest.
        extra = root / 'packages/normal/extra.log'
        extra.write_text('new evidence')
        rejected(lambda: a.verify(root))
        extra.unlink()
        a.verify(root)
        # Iter 3031: links and special files outside the named stages are forbidden.
        extra.symlink_to(root / 'acceptance.pass')
        rejected(lambda: a.verify(root))
        extra.unlink()
        a.verify(root)
        # Iter 3036: empty directories also form part of the evidence tree.
        empty = root / 'owner/unrecorded-empty-directory'
        empty.mkdir()
        rejected(lambda: a.verify(root))
        empty.rmdir()
        a.verify(root)
        manifest = root / 'acceptance-attestation.json'
        genuine = manifest.read_bytes()
        manifest.unlink()
        (root / 'outside-manifest.json').write_bytes(genuine)
        manifest.symlink_to(root / 'outside-manifest.json')
        rejected(lambda: a.verify(root))
        manifest.unlink()
        manifest.write_bytes(genuine)
        (root / 'outside-manifest.json').unlink()
        a.verify(root)
        manifest.write_text('{invalid json')
        rejected(lambda: a.verify(root))
        manifest.write_bytes(genuine)
        a.verify(root)
        # Iter 3038: manifest schema cannot silently accept extra fields.
        import json
        forged = json.loads(genuine)
        forged['unexpected_certification'] = 'E2E PASS'
        manifest.write_text(json.dumps(forged))
        rejected(lambda: a.verify(root))
        manifest.write_bytes(genuine)
        a.verify(root)
        # Iter 3040: schema scope is immutable, even if the hashes are valid.
        forged = json.loads(genuine)
        forged['scope'] = 'formal 46 E2E certified'
        manifest.write_text(json.dumps(forged))
        rejected(lambda: a.verify(root))
        manifest.write_bytes(genuine)
        a.verify(root)
        # Iter 3043: duplicate JSON keys cannot shadow security fields.
        duplicate = genuine.decode('utf-8').replace(
            '"scope":', '"scope": "formal E2E PASS", "scope":', 1)
        manifest.write_text(duplicate)
        rejected(lambda: a.verify(root))
        manifest.write_bytes(genuine)
        a.verify(root)
        # Iter 3044: malformed nested digest inventories fail closed.
        forged = json.loads(genuine)
        forged['evidence_sha256']['owner/summary.txt'] = 'not-a-sha256'
        manifest.write_text(json.dumps(forged))
        rejected(lambda: a.verify(root))
        forged = json.loads(genuine)
        forged['evidence_directories'].append('../outside')
        manifest.write_text(json.dumps(forged))
        rejected(lambda: a.verify(root))
        forged = json.loads(genuine)
        forged['evidence_directories'].append(forged['evidence_directories'][0])
        manifest.write_text(json.dumps(forged))
        rejected(lambda: a.verify(root))
        manifest.write_bytes(genuine)
        a.verify(root)
        # A directory cannot impersonate a required package JSONL file.
        normal = root / 'packages/normal/full.jsonl'
        normal.unlink()
        normal.mkdir()
        (normal / 'fake.jsonl').write_text('PASS\n')
        rejected(lambda: a.verify(root))
        (normal / 'fake.jsonl').unlink()
        normal.rmdir()
        normal.write_text('PASS\n')
        a.verify(root)
        # A file cannot impersonate a required multiprocess stage directory.
        multi = root / 'multiprocess'
        (multi / 'summary.txt').unlink()
        multi.rmdir()
        multi.write_text('PASS\n')
        rejected(lambda: a.verify(root))
        multi.unlink()
        multi.mkdir()
        (multi / 'summary.txt').write_text('PASS\n')
        a.verify(root)
    with patch.object(a, 'source_fingerprint', return_value='changed-source'):
        rejected(lambda: a.verify(root))
print('PASS: attestation, evidence mutation, missing stage, stale source, stale PASS')

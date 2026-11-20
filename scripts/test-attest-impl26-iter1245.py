#!/usr/bin/env python3
"""Adversarial tests for SQLite contract attestation (no Go source mutations)."""
import pathlib
import subprocess
import sys
import tempfile

if len(sys.argv) != 2:
    raise SystemExit('usage: test-attest-impl26-iter1245.py LOGDIR')
source = pathlib.Path(sys.argv[1]); script = pathlib.Path(__file__).with_name('attest-impl26-iter1244-sqlite-contracts.py')
with tempfile.TemporaryDirectory(prefix='scavium-1245-') as directory:
    root = pathlib.Path(directory)
    for name in source.iterdir():
        if name.is_file(): (root / name.name).symlink_to(name)
    def reject(label, filename, transform):
        path = root / filename
        original = path.read_text()
        path.unlink()
        path.write_text(transform(original))
        result = subprocess.run([sys.executable, str(script), str(root), str(root/'report.md')], capture_output=True, text=True)
        assert result.returncode != 0, f'{label}: corruption incorrectly accepted'
        path.unlink()
        path.symlink_to(source / filename)
        print('PASS reject', label)
    reject('missing required test', 'tests.txt', lambda s: '\n'.join(s.splitlines()[1:])+'\n')
    reject('duplicated inventory', 'tests.txt', lambda s: s+s.splitlines()[0]+'\n')
    filename = 'shard-00.jsonl'
    reject('missing JSON event', filename, lambda s: '\n'.join(line for line in s.splitlines() if not ('"Action":"run"' in line and '"Test"' in line))+'\n')
    reject('duplicate JSON event', filename, lambda s: s+next(line for line in s.splitlines() if '"Action":"run"' in line and '"Test"' in line)+'\n')
    reject('package mismatch', filename, lambda s: s.replace('scavium-netgen/cmd/scavium-faucet/internal/store/sqlite', 'invalid/package', 1))
print('PASS 5 adversarial SQLite attestation controls')

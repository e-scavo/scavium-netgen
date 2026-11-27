#!/usr/bin/env python3
"""Impl26/3047: resumable package cache uses fail-closed full fingerprint."""
import importlib.util
from pathlib import Path
import tempfile

root = Path(__file__).resolve().parent.parent
runner = (root / 'scripts/verify-impl26-iter1569-resumable-go-tests.sh').read_text()
snapshot = root / 'scripts/verify-impl26-iter1580-acceptance-snapshot.py'
spec = importlib.util.spec_from_file_location('impl26_snapshot_3047', snapshot)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
assert 'python3 scripts/verify-impl26-iter1580-acceptance-snapshot.py' in runner
assert 'source_digest=$(snapshot_digest)' in runner
with tempfile.TemporaryDirectory() as tmp:
    tree = Path(tmp)
    (tree / 'main.go').write_text('package main\n')
    def digest():
        return module.fingerprint(tree, 'go-test', 'env-test', 'example/pkg')
    original = digest()
    (tree / 'main.go').write_text('package main\n// changed\n')
    assert digest() != original, 'changed source reused old package cache'
    (tree / 'main.go').write_text('package main\n')
    assert digest() == original
    (tree / 'external.go').symlink_to(tree / 'main.go')
    try:
        digest()
    except ValueError as exc:
        assert 'symlink' in str(exc)
    else:
        raise AssertionError('linked source was accepted')
    (tree / 'external.go').unlink()
    assert module.fingerprint(tree, 'go-test', 'env-test', 'different/pkg') != original
    assert module.fingerprint(tree, 'go-test', 'different-env', 'example/pkg') != original
print('PASS resumable snapshot: source, symlink, packages, Go environment')

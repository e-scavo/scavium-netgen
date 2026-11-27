#!/usr/bin/env python3
"""Impl26/3049-3050: asset/script mutations invalidate acceptance fingerprint."""
import importlib.util
from pathlib import Path
import tempfile

script = Path(__file__).with_name('verify-impl26-iter1580-acceptance-snapshot.py')
spec = importlib.util.spec_from_file_location('snapshot_3049', script)
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    (root / 'main.go').write_text('package main\n')
    def fingerprint():
        return m.fingerprint(root, 'go-test', 'env-test', 'example/pkg')
    base = fingerprint()
    for rel in ('assets/logo.svg', 'assets/schema.proto', 'assets/readme.md',
                'tools/run.sh', 'tools/verify.py', 'config/service.conf',
                'assets/contract.customasset', 'assets/chain.abi', 'cmd/go-embed.fixture'):
        path = root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text('original\n')
        before = fingerprint()
        path.write_text('modified\n')
        assert fingerprint() != before, f'untracked asset mutation: {rel}'
        path.unlink()
    assert fingerprint() == base
    # Runtime output must not invalidate a PASS during a test run.
    for runtime in ('logs', 'test-artifacts', 'stress-artifacts'):
        (root / runtime).mkdir(exist_ok=True)
        (root / runtime / 'output.customasset').write_text('runtime-1')
        assert fingerprint() == base, f'runtime output changed snapshot: {runtime}'
        (root / runtime / 'output.customasset').write_text('runtime-2')
        assert fingerprint() == base
    # A nested source directory named 'logs' is NOT a top-level runtime tree.
    nested = root / 'cmd' / 'logs' / 'payload.customasset'
    nested.parent.mkdir(parents=True)
    nested.write_text('embedded-source')
    assert fingerprint() != base, 'nested source logs directory ignored'
    nested.unlink()
    assert fingerprint() == base
    (root / '.gitignore').write_text('*.secret\n')
    assert fingerprint() != base, 'hidden tracked configuration ignored'
    (root / '.gitignore').unlink()
    assert fingerprint() == base
    (root / 'assets').mkdir(exist_ok=True)
    (root / 'assets/logo.svg').symlink_to(root / 'main.go')
    try:
        fingerprint()
    except ValueError as exc:
        assert 'symlink' in str(exc)
    else:
        raise AssertionError('asset symlink was accepted')
print('PASS snapshot assets and process helpers are fingerprinted')

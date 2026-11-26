#!/usr/bin/env python3
"""Adversarial self-test of the historical PX1.3 evidence gate."""
import importlib.util
from pathlib import Path
import tempfile
import zipfile

path = Path(__file__).with_name('verify-impl26-iter2903-px13-historical-diff.py')
spec = importlib.util.spec_from_file_location('px13', path)
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
with tempfile.TemporaryDirectory() as tmp:
    base = Path(tmp)
    before, after = base / 'before', base / 'after'
    for root in (before, after):
        (root / 'cmd').mkdir(parents=True)
        (root / 'docs').mkdir()
        (root / 'cmd' / 'main.go').write_text('package main\n')
        (root / 'docs' / 'roadmap.md').write_text('old')
    (after / 'docs' / 'roadmap.md').write_text('new')
    assert m.verify(before, after)['px13_offline_historical_diff'] == 'PASS_NO_RUNTIME_CHANGES'
    (after / 'cmd' / 'main.go').write_text('package main // changed\n')
    assert m.verify(before, after)['px13_offline_historical_diff'] == 'FAIL_RUNTIME_CHANGES'
    (after / 'cmd' / 'main.go').write_text('package main\n')
    (after / 'go.mod').write_text('module changed\n')
    assert 'go.mod' in m.verify(before, after)['runtime_changes']
    (after / 'go.mod').unlink()
    with zipfile.ZipFile(base / 'partial.zip', 'w') as z:
        z.writestr('scavium-netgen/docs/roadmap.md', 'new')
    try:
        m.snapshot(base / 'partial.zip')
        raise AssertionError('partial archive accepted')
    except ValueError:
        pass
    with zipfile.ZipFile(base / 'duplicate.zip', 'w') as z:
        z.writestr('scavium-netgen/cmd/main.go', 'a')
        z.writestr('cmd/main.go', 'b')
    try:
        m.snapshot(base / 'duplicate.zip')
        raise AssertionError('duplicate archive accepted')
    except ValueError:
        pass
print('PX13_HISTORICAL_DIFF_GATE_TEST_PASS')

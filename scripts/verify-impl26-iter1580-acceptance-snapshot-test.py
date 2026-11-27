#!/usr/bin/env python3
"""Adversarial tests for the full acceptance snapshot and pass marker rules."""
import importlib.util
import tempfile
from pathlib import Path

script = Path(__file__).with_name('verify-impl26-iter1580-acceptance-snapshot.py')
spec = importlib.util.spec_from_file_location('acceptance_snapshot', script)
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
with tempfile.TemporaryDirectory() as td:
    root = Path(td)
    (root / 'scripts').mkdir()
    (root / 'cmd').mkdir()
    (root / 'cmd' / 'a.go').write_text('package main\n')
    (root / 'scripts' / 'verify.sh').write_text('echo PASS\n')
    def snap(go='go1.23.2', env='linux amd64', pkgs='a'):
        return mod.fingerprint(root, go, env, pkgs)
    baseline = snap()
    assert baseline == snap(), 'stable snapshot must be deterministic'
    assert baseline != snap(go='go1.24.0'), 'Go version change ignored'
    assert baseline != snap(env='linux arm64'), 'Go build environment change ignored'
    assert baseline != snap(pkgs='a\nb'), 'package inventory change ignored'
    (root / 'cmd' / 'a.go').write_text('package main\n// changed\n')
    assert baseline != snap(), 'source modification ignored'
    changed = snap()
    (root / 'scripts' / 'verify.sh').write_text('echo FAIL\n')
    assert changed != snap(), 'transversal script modification ignored'
    changed = snap()
    (root / 'scripts' / 'new-check.py').write_text('print(1)\n')
    assert changed != snap(), 'new script ignored'
    changed = snap()
    (root / 'cmd' / 'fixture.js').write_text('const fixture = 1;\n')
    assert changed != snap(), 'JavaScript fixture ignored'
    changed = snap()
    (root / 'Makefile').write_text('test:\n\t@true\n')
    assert changed != snap(), 'Makefile change ignored'
    changed = snap()
    (root / '.git').mkdir()
    (root / '.git' / 'noise.go').write_text('irrelevant\n')
    assert changed == snap(), 'ignored metadata changed snapshot'
    # 3025: a linked source, even a dangling link, is not a stable snapshot.
    (root / 'cmd' / 'linked.go').symlink_to(root / 'cmd' / 'a.go')
    try:
        snap()
    except ValueError:
        pass
    else:
        raise AssertionError('source symlink accepted')
    (root / 'cmd' / 'linked.go').unlink()
    (root / 'cmd' / 'dangling.go').symlink_to(root / 'missing.go')
    try:
        snap()
    except ValueError:
        pass
    else:
        raise AssertionError('dangling source symlink accepted')
    (root / 'cmd' / 'dangling.go').unlink()
    (root / 'cmd' / 'linked-dir').symlink_to(root / 'scripts', target_is_directory=True)
    try:
        snap()
    except ValueError:
        pass
    else:
        raise AssertionError('source directory symlink accepted')
    (root / 'cmd' / 'linked-dir').unlink()
    assert changed == snap(), 'symlink rejection altered fingerprint' 
print('PASS: acceptance snapshot adversarial cases')

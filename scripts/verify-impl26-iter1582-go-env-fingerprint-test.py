#!/usr/bin/env python3
"""Regression: acceptance fingerprints include Go workspace/debug and CGO knobs."""
from pathlib import Path
import os
import subprocess
import tempfile
root = Path(__file__).resolve().parent.parent
snapshot = root / 'scripts/verify-impl26-iter1580-acceptance-snapshot.py'
runner = root / 'scripts/verify-impl26-iter1569-resumable-go-tests.sh'
required = ('GOWORK', 'GOENV', 'GODEBUG', 'CGO_CFLAGS', 'CGO_CPPFLAGS', 'CGO_CXXFLAGS', 'CGO_LDFLAGS')
for variable in required:
    assert variable in runner.read_text(), ('package acceptance omitted', variable)
    assert variable in snapshot.read_text(), ('full acceptance omitted', variable)
with tempfile.TemporaryDirectory() as tmp:
    env = dict(os.environ, GOPROXY='off', GOSUMDB='off', GOTOOLCHAIN='local')
    baseline = subprocess.check_output(['python3', str(snapshot)], cwd=root, env=env, text=True).strip()
    for variable, value in (('GODEBUG', 'gocacheverify=1'), ('CGO_CFLAGS', '-O0')):
        changed = dict(env, **{variable: value})
        altered = subprocess.check_output(['python3', str(snapshot)], cwd=root, env=changed, text=True).strip()
        assert altered != baseline, ('fingerprint ignored', variable)
print('PASS: full/package fingerprints include workspace, debug, and CGO settings')

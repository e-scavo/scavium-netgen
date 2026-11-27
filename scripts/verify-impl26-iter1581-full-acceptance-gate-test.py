#!/usr/bin/env python3
"""Exercise real full-acceptance gate with stubbed costly subcommands.

Only the expensive external test stages are stubbed; the production orchestration
script, locking, snapshot comparison and PASS marker handling run unchanged.
"""
import os
from pathlib import Path
import subprocess
import tempfile

root = Path(__file__).resolve().parent.parent
runner = root / 'scripts/verify-impl26-iter1576-resumable-full-acceptance.sh'
with tempfile.TemporaryDirectory() as td:
    td = Path(td)
    bin_dir = td / 'bin'
    bin_dir.mkdir()
    py = bin_dir / 'python3'
    py.write_text('''#!/bin/sh
case "$1" in
  *1580-acceptance-snapshot.py)
    countfile="$SCAVIUM_ACCEPTANCE_LOGDIR/count"
    count=$(cat "$countfile" 2>/dev/null || echo 0)
    count=$((count+1))
    echo "$count" > "$countfile"
    if [ "${MOCK_CHANGE_SNAPSHOT:-0}" = 1 ] && [ "$count" -gt 1 ]; then echo changed; else echo stable; fi
    ;;
  *3021-acceptance-attestation.py)
    [ "${MOCK_FAIL_ATTESTATION:-0}" != 1 ] || exit 1
    if [ "${MOCK_FAIL_VERIFY:-0}" = 1 ] && [ "$2" = verify ]; then exit 1; fi
    ;;
  *) exit 0;;
esac
''')
    py.chmod(0o755)
    bash = bin_dir / 'bash'
    bash.write_text('''#!/bin/sh
case "$1" in
  *1377-transversal.sh) [ "${MOCK_FAIL_TRANSVERSAL:-0}" != 1 ];;
  *) exit 0;;
esac
''')
    bash.chmod(0o755)
    env = dict(os.environ, PATH=str(bin_dir) + os.pathsep + os.environ['PATH'])
    for name, overrides, expected_success in (
        ('success', {}, True),
        ('failed-transversal', {'MOCK_FAIL_TRANSVERSAL': '1'}, False),
        ('failed-attestation', {'MOCK_FAIL_ATTESTATION': '1'}, False),
        ('failed-verification', {'MOCK_FAIL_VERIFY': '1'}, False),
        ('changed-snapshot', {'MOCK_CHANGE_SNAPSHOT': '1'}, False),
    ):
        case_dir = td / name
        case_dir.mkdir()
        (case_dir / 'acceptance.pass').write_text('STALE SUCCESS\n')
        local = dict(env, SCAVIUM_ACCEPTANCE_LOGDIR=str(case_dir), **overrides)
        result = subprocess.run(['/bin/bash', str(runner)], cwd=root, env=local, capture_output=True, text=True, timeout=20)
        assert (result.returncode == 0) == expected_success, (name, result.stdout, result.stderr)
        assert (case_dir / 'acceptance.pass').exists() == expected_success, (name, 'stale PASS marker survived')
        if name == 'changed-snapshot':
            assert 'changed during full acceptance' in result.stderr, result.stderr
print('PASS: full acceptance success, failure and changed-source gate cases')

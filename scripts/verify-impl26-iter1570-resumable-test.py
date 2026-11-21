#!/usr/bin/env python3
"""Adversarial smoke tests for resumable acceptance: resume and corrupt cache."""
import os
from pathlib import Path
import subprocess
import tempfile

root = Path(__file__).resolve().parents[1]
script = root / 'scripts/verify-impl26-iter1569-resumable-go-tests.sh'
with tempfile.TemporaryDirectory() as tmp:
    d = Path(tmp)
    bindir = d / 'bin'
    bindir.mkdir()
    fake = bindir / 'go'
    fake.write_text('''#!/bin/sh
case "$1" in
  version) printf 'go version %s linux/amd64\\n' "${FAKE_GO_VERSION:-fake1}";;
  env) printf '%s\\n' "${FAKE_GO_ENV:-default}";;
  list) if [ -f "${FAKE_LIST_CHANGE_MARKER:-/dev/null}" ]; then printf 'example/one\\nexample/three\\n'; else printf 'example/one\\nexample/two\\n'; fi;;
  test)
    for last; do :; done
    echo "$last" >> "$FAKE_GO_CALLS"
    if [ "${FAKE_GO_FAIL_PACKAGE:-}" = "$last" ]; then exit 1; fi
    if [ -n "${FAKE_MUTATE_FILE:-}" ]; then printf "changed\n" >> "$FAKE_MUTATE_FILE"; fi
    if [ -n "${FAKE_LIST_CHANGE_MARKER:-}" ]; then : > "$FAKE_LIST_CHANGE_MARKER"; fi
    printf '{"Action":"start","Package":"%s"}\\n' "$last"
    printf '{"Action":"run","Package":"%s","Test":"TestA"}\\n' "$last"
    printf '{"Action":"pass","Package":"%s","Test":"TestA"}\\n' "$last"
    printf '{"Action":"pass","Package":"%s"}\\n' "$last";;
  *) exit 99;;
esac
''')
    fake.chmod(0o755)
    env = dict(os.environ, PATH=str(bindir) + os.pathsep + os.environ['PATH'],
               SCAVIUM_RESUMABLE_LOGDIR=str(d / 'logs'), FAKE_GO_CALLS=str(d / 'calls'))
    def run():
        result = subprocess.run(['bash', str(script)], cwd=root, env=env, capture_output=True, text=True)
        assert result.returncode == 0, result.stdout + result.stderr
        assert 'PASS complete normal package evidence' in result.stdout
    run()
    assert (d / 'calls').read_text().splitlines() == ['example/one', 'example/two']
    run()
    assert len((d / 'calls').read_text().splitlines()) == 2, 're-ran verified packages'
    corrupt = d / 'logs/normal/packages/0002.jsonl'
    corrupt.write_text('{"Action":"start","Package":"example/two"}\n')
    run()
    assert (d / 'calls').read_text().splitlines() == ['example/one', 'example/two', 'example/two']
    # A failed rerun must revoke the old aggregate, even when the fingerprint
    # remains unchanged and the other package caches are still reusable.
    corrupt.write_text('{"Action":"start","Package":"example/two"}\n')
    env['FAKE_GO_FAIL_PACKAGE'] = 'example/two'
    failed = subprocess.run(['bash', str(script)], cwd=root, env=env,
                            capture_output=True, text=True)
    assert failed.returncode != 0, 'injected package failure was accepted'
    assert not (d / 'logs/normal/full.jsonl').exists(), 'stale global PASS survived failed run'
    env.pop('FAKE_GO_FAIL_PACKAGE')
    run()
    # A changed compiler must invalidate even previously valid evidence.
    env['FAKE_GO_VERSION'] = 'fake2'
    run()
    assert (d / 'calls').read_text().splitlines()[-2:] == ['example/one', 'example/two']
    # Changed build environment must invalidate prior package evidence.
    env['FAKE_GO_ENV'] = 'GOFLAGS=-tags=integration'
    run()
    assert (d / 'calls').read_text().splitlines()[-2:] == ['example/one', 'example/two']
    # A changed test fixture (not Go source) must invalidate cached results.
    fixture = root / 'scripts/.iter1577-fixture.txt'
    try:
        fixture.write_text('changed fixture\n')
        run()
        assert (d / 'calls').read_text().splitlines()[-2:] == ['example/one', 'example/two']
    finally:
        fixture.unlink(missing_ok=True)
    # A changing source snapshot during a package run cannot certify an aggregate.
    mutating_fixture = root / 'scripts/iter1578-midrun-fixture.txt'
    try:
        mutating_fixture.write_text('before\n')
        env['FAKE_MUTATE_FILE'] = str(mutating_fixture)
        rejected = subprocess.run(['bash', str(script)], cwd=root, env=env,
                                  capture_output=True, text=True)
        assert rejected.returncode != 0 and 'changed during acceptance' in rejected.stderr, rejected.stderr
        assert not (d / 'logs/normal/full.jsonl').exists(), 'stale aggregate remained after mutation'
    finally:
        env.pop('FAKE_MUTATE_FILE', None)
        mutating_fixture.unlink(missing_ok=True)
    # Package inventory must remain stable through the final acceptance step.
    inventory_marker = d / 'inventory-changed'
    env['FAKE_LIST_CHANGE_MARKER'] = str(inventory_marker)
    try:
        rejected = subprocess.run(['bash', str(script)], cwd=root, env=env,
                                  capture_output=True, text=True)
        assert rejected.returncode != 0 and 'package inventory changed' in rejected.stderr, rejected.stderr
        assert not (d / 'logs/normal/full.jsonl').exists(), 'invalid inventory aggregate survived'
    finally:
        env.pop('FAKE_LIST_CHANGE_MARKER', None)
        inventory_marker.unlink(missing_ok=True)
    # A second process must not modify evidence while the first owns the lock.
    lockfile = d / 'logs/normal/runner.lock'
    holder = subprocess.Popen(['flock', '-x', str(lockfile), 'sleep', '3'])
    try:
        import time
        time.sleep(0.2)
        rejected = subprocess.run(['bash', str(script)], cwd=root, env=env,
                                  capture_output=True, text=True)
        assert rejected.returncode != 0 and 'already running' in rejected.stderr, rejected.stderr
    finally:
        holder.terminate()
        holder.wait()

print('PASS resumable acceptance: first run, verified resume, corrupt cache rerun')

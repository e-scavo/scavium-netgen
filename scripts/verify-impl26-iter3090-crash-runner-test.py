#!/usr/bin/env python3
"""Impl26/3090: exercise the real shell runner with a deterministic fake Go.

This validates failure handling, not SQLite crash semantics.
"""
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
RUNNER = ROOT / 'scripts/verify-impl26-iter3061-crash-witness.sh'
NAMES = ('TestVersionedPrepare2596And2597CrashBoundary',
         'TestJournal2661And2662KilledPrepareCommitBoundaries',
         'TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses',
         'TestFence2913MultiProcessSingleWinner',
         'TestFence2914CrossProcessReleaseAndSuccessor',
         'TestAck2425CrashBeforeAndAfterCommitConverges')
PACKAGE = 'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite'

def event(action, test=None):
    value = {'Package': PACKAGE, 'Action': action}
    if test is not None:
        value['Test'] = test
    return json.dumps(value)

with tempfile.TemporaryDirectory() as tmp:
    base = Path(tmp)
    binpath = base / 'bin'
    binpath.mkdir()
    fake = binpath / 'go'
    events = [event('start')]
    for name in NAMES:
        events.extend((event('run', name), event('pass', name)))
    events.append(event('pass'))
    good = '\n'.join(events) + '\n'
    fake.write_text('#!/bin/sh\ncat "$FAKE_GO_EVENTS"\nexit "${FAKE_GO_EXIT:-0}"\n')
    fake.chmod(0o755)
    source = base / 'events.jsonl'
    source.write_text(good)
    output = base / 'results'
    env = dict(os.environ, PATH=str(binpath) + ':' + os.environ['PATH'],
               GOMODCACHE=str(base), FAKE_GO_EVENTS=str(source))
    def run():
        return subprocess.run(['bash', str(RUNNER), str(output)], cwd=ROOT,
                              env=env, capture_output=True, text=True)
    assert run().returncode == 0
    assert (output / 'crash.witness.json').exists()
    assert run().returncode == 0  # repeated success
    env['FAKE_GO_EXIT'] = '1'
    assert run().returncode != 0
    assert not (output / 'crash.witness.json').exists()
    assert (output / 'crash.jsonl').read_text() == good
    env['FAKE_GO_EXIT'] = '0'
    source.write_text(good.replace('"pass"', '"fail"', 1))
    assert run().returncode != 0
    assert not (output / 'crash.witness.json').exists()
    source.write_text(good)
    assert run().returncode == 0
    (output / 'crash.jsonl').unlink()
    (output / 'crash.jsonl').symlink_to(source)
    assert run().returncode != 0
    assert (output / 'crash.jsonl').is_symlink()
    assert not (output / 'crash.witness.json').exists()  # prior PASS revoked
    # Impl26/3095: nested symlink and traversal must fail before creating
    # evidence under an unrelated directory.
    source.write_text(good)
    external = base / 'external'
    external.mkdir()
    linked_dir = base / 'linked-dir'
    linked_dir.symlink_to(external, target_is_directory=True)
    assert subprocess.run(['bash', str(RUNNER), str(linked_dir / 'nested')],
                          cwd=ROOT, env=env, capture_output=True).returncode != 0
    assert not (external / 'nested').exists()
    assert subprocess.run(['bash', str(RUNNER), str(base / 'safe' / '..' / 'other')],
                          cwd=ROOT, env=env, capture_output=True).returncode != 0
    assert not (base / 'other').exists()
    # A directory at a JSONL path must not be deleted or overwritten.
    output2 = base / 'blocked'
    output2.mkdir()
    (output2 / 'crash.jsonl').mkdir()
    assert subprocess.run(['bash', str(RUNNER), str(output2)],
                          cwd=ROOT, env=env, capture_output=True).returncode != 0
    assert (output2 / 'crash.jsonl').is_dir()
print('PASS: runner success, failed Go, invalid JSONL, symlink preflight')

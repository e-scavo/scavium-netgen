#!/usr/bin/env python3
"""Impl26/3085: adversarial proof that crash witnesses bind exact evidence."""
import importlib.util
import json
import pathlib
import subprocess
import sys
import tempfile

source = pathlib.Path(__file__).with_name('verify-impl26-iter3060-crash-witness.py')
spec = importlib.util.spec_from_file_location('witness', source)
witness = importlib.util.module_from_spec(spec)
spec.loader.exec_module(witness)

def event(action, name=None):
    row = {'Package': witness.PACKAGE, 'Action': action}
    if name is not None:
        row['Test'] = name
    return json.dumps(row)

with tempfile.TemporaryDirectory() as tmp:
    base = pathlib.Path(tmp)
    events = base / 'events.jsonl'
    manifest = base / 'witness.json'
    lines = [event('start')]
    for name in witness.ALL_NAMES:
        lines.extend([event('run', name), event('pass', name)])
    lines.append(event('pass'))
    original = '\n'.join(lines) + '\n'
    events.write_text(original)
    def run(*args):
        return subprocess.run([sys.executable, str(source), str(events), '--profile', 'combined', '--repetitions', '1', '--race', '1', *args], capture_output=True).returncode
    assert run('--output', str(manifest)) == 0
    assert run('--check-manifest', str(manifest)) == 0
    data = json.loads(manifest.read_text())
    assert data['race'] and data['profile'] == 'combined' and len(data['evidence_sha256']) == 64
    for changed in [original + '\n', original.replace('"run"', '"run" ', 1)]:
        events.write_text(changed)
        assert run('--check-manifest', str(manifest)) != 0
    events.write_text(original)
    for key, value in [('race', False), ('profile', 'core'), ('repetitions', 2), ('evidence_sha256', '0'*64)]:
        altered = dict(data)
        altered[key] = value
        manifest.write_text(json.dumps(altered))
        assert run('--check-manifest', str(manifest)) != 0, key
    manifest.write_text(json.dumps(data))
    assert run('--check-manifest', str(manifest)) == 0
    # Impl26/3091: symlink substitutions must never be trusted, even when
    # their bytes match a previously accepted evidence/manifest exactly.
    evidence_link = base / 'linked-events.jsonl'
    evidence_link.symlink_to(events)
    linked_cmd = [sys.executable, str(source), str(evidence_link), '--profile', 'combined',
                  '--repetitions', '1', '--race', '1', '--check-manifest', str(manifest)]
    assert subprocess.run(linked_cmd, capture_output=True).returncode != 0
    manifest_link = base / 'linked-witness.json'
    manifest_link.symlink_to(manifest)
    assert run('--check-manifest', str(manifest_link)) != 0
    assert run('--output', str(manifest_link)) != 0
print('PASS: crash witness evidence binding and tamper detection')

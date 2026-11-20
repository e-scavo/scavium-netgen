#!/usr/bin/env python3
"""Adversarial checks: partial, missing and tampered race logs must never attest."""
import json
import pathlib
import shutil
import subprocess
import tempfile

root = pathlib.Path(__file__).resolve().parent.parent
source = pathlib.Path('/mnt/data/scavium-impl26-1252')
attestor = root / 'scripts/attest-impl26-iter1252-race-shards.py'
with tempfile.TemporaryDirectory(prefix='scavium-race-1255-') as d:
    dest = pathlib.Path(d)
    (dest/'shards').mkdir()
    shutil.copy2(source/'shards/shard-02.regex',dest/'shards/shard-02.regex')
    lines = (source/'race-2.jsonl').read_text().splitlines()
    def check(label, rows, expect):
        (dest/'race-2.jsonl').write_text('\n'.join(rows)+'\n')
        p = subprocess.run(['python3',str(attestor),str(dest/'shards'),str(dest),'2'],capture_output=True,text=True)
        assert (p.returncode == 0) == expect, (label,p.stdout,p.stderr)
        print('PASS',label)
    check('complete source',lines,True)
    check('truncated JSON',lines[:-1],False)
    top_run = next(i for i,line in enumerate(lines) if json.loads(line).get('Action')=='run' and json.loads(line).get('Test') and '/' not in json.loads(line)['Test'])
    check('missing top-level RUN',lines[:top_run]+lines[top_run+1:],False)
    check('duplicate top-level RUN',lines[:top_run]+[lines[top_run]]+lines[top_run:],False)
    check('missing package PASS',[line for line in lines if not (json.loads(line).get('Action')=='pass' and not json.loads(line).get('Test'))],False)

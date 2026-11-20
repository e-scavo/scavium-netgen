#!/usr/bin/env python3
"""Fail-closed attestation against foreign package and hidden failed test events."""
import json
import pathlib
import shutil
import subprocess
import tempfile
root = pathlib.Path(__file__).resolve().parent.parent
source = pathlib.Path('/mnt/data/scavium-impl26-1252')
attestor = root / 'scripts/attest-impl26-iter1252-race-shards.py'
with tempfile.TemporaryDirectory(prefix='scavium-race-1258-') as d:
    dest = pathlib.Path(d)
    (dest/'shards').mkdir()
    shutil.copy2(source/'shards/shard-02.regex',dest/'shards/shard-02.regex')
    original = [json.loads(line) for line in (source/'race-2.jsonl').read_text().splitlines()]
    def check(label, events, should_pass):
        (dest/'race-2.jsonl').write_text(''.join(json.dumps(e)+'\n' for e in events))
        result = subprocess.run(['python3',str(attestor),str(dest/'shards'),str(dest),'2'],capture_output=True,text=True)
        assert (result.returncode == 0) == should_pass, (label,result.stdout,result.stderr)
        print('PASS',label)
    check('valid original',original,True)
    tampered = [dict(e) for e in original]
    tampered[0]['Package'] = 'other/module'
    check('foreign package rejected',tampered,False)
    tampered = [dict(e) for e in original]
    tampered.insert(1,{'Action':'fail','Package':'scavium-netgen/cmd/scavium-faucet/internal/store/sqlite','Test':'TestHiddenFailure'})
    check('hidden failure rejected',tampered,False)

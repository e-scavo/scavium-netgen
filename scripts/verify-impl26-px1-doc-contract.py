#!/usr/bin/env python3
"""Read-only PX1.1/PX1.2/PX1.3 traceability audit; not runtime certification."""
import json
from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[1]
roadmap = root / 'docs/scavium-faucet/phasex-extensions-roadmap.md'
historical = root / 'docs/scavium-faucet/phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md'
results = []

def check(req, label, ok, evidence):
    results.append(dict(requirement=req, criterion=label, passed=bool(ok), evidence=evidence))

r = roadmap.read_text(encoding='utf-8')
h = historical.read_text(encoding='utf-8')
check('PX1.1', 'PhaseX roadmap exists and declares extension track',
      '# PhaseX' in r and 'permanent extensions and correction track' in r,
      str(roadmap.relative_to(root)))
for i in range(1, 8):
    check('PX1.2', f'PhaseX.{i} scope documented',
          bool(re.search(r'^## PhaseX\.' + str(i) + r'\s', r, re.M)),
          str(roadmap.relative_to(root)))
check('PX1.3', 'Original contract states PhaseX.1 introduced no runtime changes',
      'PhaseX.1 itself introduced no runtime behavior changes' in r and
      '| PhaseX.1 | PX1.3 | No runtime behavior changes |' in h,
      'roadmap + iter1227-1229 historical matrix (documentation only)')
check('PX1.3', 'Runtime-diff certification since original PhaseX.1 baseline',
      False, 'UNVERIFIED: requires original PhaseX.1 commit/baseline diff, not available in this audit')
report = dict(scope='PX1 documentation static traceability',
              limitations=['PX1.3 runtime non-change is not proven by a present-day source scan',
                           'This verifier does not certify external E2E or historical commit diff'],
              checks=results)
print(json.dumps(report, indent=2, ensure_ascii=False))
sys.exit(0 if all(x['passed'] for x in results if x['criterion'] != 'Runtime-diff certification since original PhaseX.1 baseline') else 1)

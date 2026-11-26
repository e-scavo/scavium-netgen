#!/usr/bin/env python3
"""Offline semantic PX1.1/PX1.2 witness; does not certify historical PX1.3 or E2E."""
import argparse
import json
import re
from pathlib import Path

ROADMAP = 'docs/scavium-faucet/phasex-extensions-roadmap.md'
MATRIX = 'docs/scavium-faucet/phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md'
REQUIRED = {
  1: ('Goal:', 'Acceptance checklist:', 'no runtime behavior changes', 'Phase 30', 'PhaseX'),
  2: ('Goal:', 'Expected scope:', 'Non-goals for PhaseX.2:', 'Required validation:', 'Bearer-token', 'No secret editing'),
  3: ('Goal:', 'Expected scope:', 'Required validation:', 'SQLite', 'in-memory'),
  4: ('Goal:', 'Expected scope:', 'wallet'),
  5: ('Goal:', 'Expected scope:', 'campaign'),
  6: ('Goal:',),
  7: (),
}

def inspect(root):
    roadmap = (root / ROADMAP).read_text(encoding='utf-8')
    matrix = (root / MATRIX).read_text(encoding='utf-8')
    headings = list(re.finditer(r'^## PhaseX\.(\d+)\s+—\s+([^\n]+)$', roadmap, re.M))
    if [int(m.group(1)) for m in headings] != list(range(1, 8)):
        raise ValueError('seven ordered and unique PhaseX scope headings required')
    sections = {}
    for i, m in enumerate(headings):
        sections[i + 1] = roadmap[m.end():headings[i+1].start() if i < 6 else len(roadmap)]
    for n, tokens in REQUIRED.items():
        for token in tokens:
            if token.casefold() not in sections[n].casefold():
                raise ValueError(f'PhaseX.{n} missing semantic contract: {token}')
    preface = roadmap[:headings[0].start()]
    for token in ('permanent extensions', 'Phase 30', 'PhaseX invariants', 'legacy/native claims', 'SQLite', 'admin', 'transactional'):
        if token.casefold() not in preface.casefold():
            raise ValueError('missing PhaseX boundary/invariant: ' + token)
    contracts = {}
    for line in matrix.splitlines():
        if not line.startswith('| PhaseX.1 |'):
            continue
        cells = [x.strip() for x in line.strip().strip('|').split('|')]
        if len(cells) != 6 or cells[1] in contracts:
            raise ValueError('duplicate or malformed PhaseX.1 contract row')
        contracts[cells[1]] = cells
    for identifier, phrase in [('PX1.1', 'roadmap'), ('PX1.2', 'scopes')]:
        if identifier not in contracts or phrase not in contracts[identifier][2].casefold():
            raise ValueError('missing or semantically mismatched matrix contract ' + identifier)
    return {'PX1.1': 'PASS_OFFLINE_SEMANTIC_SCOPE', 'PX1.2': 'PASS_OFFLINE_SEVEN_PHASE_SCOPE',
            'PX1.3': 'PENDING_HISTORICAL_SNAPSHOTS', 'formal_e2e_certified': 0}

def main():
    p = argparse.ArgumentParser()
    p.add_argument('--root', type=Path, default=Path(__file__).resolve().parent.parent)
    args = p.parse_args()
    try:
        print(json.dumps(inspect(args.root), sort_keys=True))
    except (ValueError, OSError) as exc:
        print(json.dumps({'status':'FAIL', 'reason':str(exc)}))
        return 1
    return 0

if __name__ == '__main__':
    raise SystemExit(main())

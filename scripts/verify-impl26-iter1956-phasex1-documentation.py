#!/usr/bin/env python3
"""Offline structural evidence for PX1.1/PX1.2; never certifies PX1.3 or E2E."""
import argparse
import json
from pathlib import Path
import re
import sys

ROADMAP = Path('docs/scavium-faucet/phasex-extensions-roadmap.md')
MATRIX = Path('docs/scavium-faucet/phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md')


def inspect(root):
    roadmap = (root / ROADMAP).read_text(encoding='utf-8')
    matrix = (root / MATRIX).read_text(encoding='utf-8')
    # Iter1958: parse bounded sections by heading positions. Splitting on the
    # title text could accidentally select an earlier prose mention and attest
    # the wrong scope. A valid section must have its own nonempty Goal and
    # acceptance/validation content, not just 100 arbitrary characters.
    matches = list(re.finditer(r'^## PhaseX\.(\d+)\s+—\s+(.+)$', roadmap, re.M))
    found = [int(m.group(1)) for m in matches]
    if found != list(range(1, 8)):
        raise ValueError(f'expected exactly one ordered heading for each X.1–X.7: {found}')
    if not re.search(r'^# PhaseX\s+—\s+.+$', roadmap, re.M):
        raise ValueError('PhaseX roadmap title missing')
    invariants = re.search(r'^## PhaseX invariants\s*$', roadmap, re.M)
    if not invariants or invariants.start() >= matches[0].start():
        raise ValueError('PhaseX invariants missing or misplaced')
    for i, heading in enumerate(matches):
        end = matches[i+1].start() if i + 1 < len(matches) else len(roadmap)
        section = roadmap[heading.end():end]
        if i < 6 and not re.search(r'^Goal:\s+\S', section, re.M):
            raise ValueError(f'X.{i+1} goal missing')
        if len(section.strip()) < 100:
            raise ValueError(f'X.{i+1} scope unexpectedly empty')
    # Iter1959: inventory is an actual Markdown table; match all contract IDs,
    # require exactly the known 46 unique rows and per-phase counts, and reject
    # malformed/duplicate IDs rather than trusting three handpicked rows.
    expected = {1:4, 2:3, 3:6, 4:6, 5:5, 6:4, 7:18}
    counts = {i:0 for i in expected}
    seen = set()
    for line in matrix.splitlines():
        if not line.startswith('| PhaseX.'):
            continue
        cells = [c.strip() for c in line.strip().strip('|').split('|')]
        if len(cells) != 6:
            raise ValueError('invalid contract inventory row shape')
        phase_match = re.fullmatch(r'PhaseX\.(\d+)', cells[0])
        contract_match = re.fullmatch(r'PX(\d+)\.(\d+)', cells[1])
        if not phase_match or not contract_match:
            raise ValueError('invalid contract inventory identifier')
        phase = int(phase_match.group(1))
        if phase not in expected or int(contract_match.group(1)) != phase:
            raise ValueError('contract assigned to wrong phase')
        if cells[1] in seen:
            raise ValueError('duplicate contract identifier')
        if not cells[2] or not cells[3] or not cells[4] or not cells[5]:
            raise ValueError('empty contract evidence field')
        seen.add(cells[1])
        counts[phase] += 1
    if counts != expected:
        raise ValueError(f'contract inventory count mismatch: {counts}')
    if not {'PX1.1','PX1.2','PX1.3','PX6.1'}.issubset(seen):
        raise ValueError('required pending contracts missing')
    return {'PX1.1': 'PASS_OFFLINE_DOCUMENT_STRUCTURE', 'PX1.2': 'PASS_OFFLINE_SCOPE_STRUCTURE',
            'PX1.3': 'PENDING_HISTORICAL_DIFF_REVIEW', 'PX6.1': 'PENDING_EXECUTED_ACCEPTANCE',
            'formal_e2e_certified': 0}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--root', type=Path, default=Path(__file__).resolve().parent.parent)
    args = parser.parse_args()
    try:
        print(json.dumps(inspect(args.root), sort_keys=True))
    except (OSError, ValueError) as exc:
        print(f'FAIL: {exc}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())

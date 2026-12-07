#!/usr/bin/env python3
"""6548: read-only local completeness + SHA256 verification for an applied cut.

Protects against accidentally omitting modules when unpacking/repacking a
SCAVIUM incremental. Does not read or print secrets from an environment file.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import sys

SHA = re.compile(r'^([0-9a-f]{64})  (scavium-netgen/(?:scripts|docs/scavium-faucet)/[^\n]+)$')
REQUIRED = (
    'scripts/impl26/attest_px61_dual_evidence_6546.py',
    'scripts/impl26/test_attest_px61_dual_evidence_6546.py',
    'scripts/impl26/inspect_px61_qbft_seals_6547.py',
    'scripts/impl26/test_inspect_px61_qbft_seals_6547.py',
    'scripts/impl26/verify_impl26_delivery_6548.py',
    'scripts/impl26/test_verify_impl26_delivery_6548.py',
    'scripts/check-impl26-functional-6546-6548.sh',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_HANDOFF_Corte6548.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROMPT_MAESTRO_Corte6548.md',
    'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_PROXIMA_TAREA_Corte6548.md',
)


class DeliveryError(Exception):
    pass


def require(ok, msg):
    if not ok:
        raise DeliveryError(msg)


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as fd:
        for chunk in iter(lambda: fd.read(1024 * 1024), b''):
            h.update(chunk)
    return h.hexdigest()


def verify(repo, manifest, check_required=False):
    repo = Path(repo).absolute()
    manifest = Path(manifest).absolute()
    require(repo.is_dir() and not repo.is_symlink(), 'repository path invalid')
    require(manifest.is_file() and not manifest.is_symlink() and manifest.stat().st_size <= 1024*1024,
            'manifest unavailable or malformed')
    seen = set()
    for line in manifest.read_text(encoding='utf-8').splitlines():
        if line.startswith('#') or not line.strip():
            continue
        match = SHA.fullmatch(line)
        require(match is not None, 'manifest entry invalid')
        expected, archive_path = match.groups()
        require(archive_path not in seen, 'manifest duplicate entry')
        seen.add(archive_path)
        part = Path(archive_path)
        require(part.parts[0] == 'scavium-netgen' and
                all(p not in ('.', '..') for p in part.parts) and not part.is_absolute(),
                'manifest path invalid')
        candidate = repo.joinpath(*part.parts[1:])
        require(candidate.is_file() and not candidate.is_symlink(),
                'manifest file absent or symlinked')
        require(candidate.resolve().is_relative_to(repo.resolve()),
                'manifest path escapes repository')
        require(digest(candidate) == expected, 'manifest SHA256 differs from local file')
    require(bool(seen), 'manifest contains no files')
    if check_required:
        require(all('scavium-netgen/' + key in seen for key in REQUIRED),
                'cut 6548 required files not all present in manifest')
    return {'status': 'PASS', 'scope': 'local incremental application completeness',
            'verified_files': len(seen), 'remote_side_effects': False}


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--repo', default=str(Path(__file__).resolve().parents[2]))
    ap.add_argument('--manifest')
    ap.add_argument('--check-cut-6548', action='store_true')
    args = ap.parse_args(argv)
    manifest = args.manifest or str(Path(args.repo) / 'docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6548.txt')
    try:
        result = verify(args.repo, manifest, args.check_cut_6548)
    except (DeliveryError, OSError, UnicodeError) as err:
        result = {'status': 'FAIL', 'reason': str(err) if isinstance(err, DeliveryError)
                  else 'cannot read local manifest or file'}
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0 if result['status'] == 'PASS' else 1


if __name__ == '__main__':
    sys.exit(main())

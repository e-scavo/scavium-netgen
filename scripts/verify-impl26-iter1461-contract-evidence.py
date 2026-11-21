#!/usr/bin/env python3
"""Iter1461-1463: execute explicit offline contract witnesses, fail closed.

This is deliberately NOT a 46-contract certificate. Only individually mapped
witnesses can be attested, and a passing package alone is insufficient.
"""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

from importlib.machinery import SourceFileLoader
ROOT = Path(__file__).resolve().parent.parent
ledger_module = SourceFileLoader('phase_ledger', str(ROOT / 'scripts/verify-impl26-iter1458-contract-inventory.py')).load_module()
PACKAGE = './cmd/scavium-faucet/internal/chain'
# Iter1464: cross-package witnesses are independently executed and attributed.
EXTRA_WITNESSES = {
    'PX7.9': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestVerifiedTokenRegistrationAtomicAndDisabled', 'TestVerifiedRegistrationChallengeRollbackAndReplayIter47')),
    'PX7.10': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestVerifiedTokenRegistrationAtomicAndDisabled', 'TestTokenAuditBoundariesIter1040')),
    'PX7.13': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestVerifiedTokenRegistrationAtomicAndDisabled', 'TestAutoApprovedTokenCampaignCannotBeEnabledByCreateOrUpdate')),
    'PX7.15': ('./cmd/scavium-faucet/internal/config', ('TestTokenAutoApproveExplicitOptIn',)),
    'PX7.18': ('./cmd/scavium-faucet/internal/admin', ('TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate', 'TestInMemoryAdminServiceRegistrationApprovalRejectsDuplicateDynamicToken')),
}

WITNESSES = {
    'PX7.2': ('TestAuthority1011RejectsNetworkDriftAfterPositiveOwner', 'TestAuthority1011RoleRejectsFinalChainAndDepthDrift'),
    'PX7.3': ('TestVerifyERC20Owner', 'TestAuthority1031RejectsInconsistentOwner'),
    'PX7.4': ('TestAuthority1032MetadataRecheckedBeforeEvidence', 'TestAuthority1107RejectsWellFormedERC20ValueDrift'),
    'PX7.5': ('TestAuthority1031RejectsProxyStorageDrift', 'TestAuthority1029RejectsLegacyProxySlots'),
    'PX7.6': ('TestVerifyERC20Role', 'TestAuthority1013RoleCanonicalDriftAndStable'),
    'PX7.8': ('TestVerifyERC20Role', 'TestAuthority1112MalformedOwnerWithoutRoleFailsClosed'),
    'PX7.12': ('TestAuthority1103RejectsLateNetworkDriftAndOutage', 'TestAuthority1109DoesNotFallbackAfterOwnerRPCFailure'),
}


def validate_events(lines, witnesses, package):
    """Iter1465: only exact package/test events may attest a contract.

    A package PASS with an unrelated test, duplicate event, skipped subtest,
    or a different package must never be promoted to contract evidence.
    """
    events = [json.loads(line) for line in lines.splitlines() if line.strip()]
    package_suffix = package.removeprefix('./')
    scoped = [e for e in events if e.get('Package', '').endswith(package_suffix)]
    packages = [e for e in scoped if not e.get('Test')]
    if len([e for e in packages if e.get('Action') == 'pass']) != 1:
        raise ValueError('expected exactly one successful package: ' + package)
    if any(e.get('Action') in ('fail', 'skip') for e in events):
        raise ValueError('failed or skipped test/package')
    if any(e.get('Test') and not e.get('Package', '').endswith(package_suffix) for e in events):
        raise ValueError('foreign package test in witness log')
    for test in witnesses:
        matching = [e for e in scoped if e.get('Test') == test]
        if len([e for e in matching if e.get('Action') == 'run']) != 1 or len([e for e in matching if e.get('Action') == 'pass']) != 1:
            raise ValueError(f'absent, incomplete or duplicated witness: {test}')
    return True


def run_package(root, package, tests):
    cmd = ['go', 'test', '-json', '-count=1', '-timeout=900s', '-run', '^(' + '|'.join(map(re.escape, sorted(tests))) + ')$', package]
    proc = subprocess.run(cmd, cwd=root, capture_output=True, text=True,
                          env={**os.environ, 'GOPROXY':'off','GOSUMDB':'off','GOTOOLCHAIN':'local'})
    if proc.returncode:
        raise ValueError(f'go test failed ({proc.returncode}) in {package}: {proc.stderr[-1000:]}')
    validate_events(proc.stdout, sorted(tests), package)
    return proc.stdout


def attest(root, output):
    ledger = ledger_module.audit(root)
    mapping = {key: (PACKAGE, names) for key, names in WITNESSES.items()}
    mapping.update(EXTRA_WITNESSES)
    grouped = {}
    for package, names in mapping.values():
        grouped.setdefault(package, set()).update(names)
    logs = {package: run_package(root, package, tests) for package, tests in sorted(grouped.items())}
    by_id = {row['id']: row for row in ledger['contracts']}
    for key, (package, names) in mapping.items():
        row = by_id[key]
        row['impl26_certification'] = 'OFFLINE_TEST_PASS_LIVE_PENDING'
        row['impl26_evidence'] = [{'package': package, 'tests': list(names),
                                   'json_sha256': hashlib.sha256(logs[package].encode()).hexdigest()}]
    ledger['offline_test_attested'] = len(mapping)
    ledger['pending'] = ledger['total'] - len(mapping)
    ledger['certified'] = 0  # offline tests cannot waive live/manual requirements
    ledger['generated_utc'] = datetime.datetime.now(datetime.timezone.utc).isoformat()
    ledger['witness_log_sha256'] = {package: hashlib.sha256(log.encode()).hexdigest() for package, log in logs.items()}
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(ledger, ensure_ascii=False, indent=2) + '\n')
    for package, log in logs.items():
        output.with_name(output.stem + '-' + package.rsplit('/', 1)[-1] + '.jsonl').write_text(log)
    print(f'PASS {len(mapping)} individually mapped offline PhaseX witnesses; 0 fully certified')


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--root', type=Path, default=ROOT)
    p.add_argument('--output', type=Path, required=True)
    args = p.parse_args()
    try:
        attest(args.root, args.output)
    except (ValueError, OSError, json.JSONDecodeError) as exc:
        print('FAIL witness attestation:', exc, file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())

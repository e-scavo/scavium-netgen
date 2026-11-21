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
    """Fail closed on exact Go JSON test/package identity and lifecycle.

    Iter1466: suffix matching allowed a forged module prefix to impersonate
    the intended package. An unrelated passing test or a package PASS without
    its RUN could also contaminate an otherwise valid witness transcript.
    Only the expected module path and explicitly selected tests are admissible.
    """
    expected_package = 'scavium-netgen/' + package.removeprefix('./')
    expected_tests = set(witnesses)
    if not expected_tests or len(expected_tests) != len(witnesses):
        raise ValueError('empty or duplicate witness selection')
    events = [json.loads(line) for line in lines.splitlines() if line.strip()]
    lifecycle = {}
    package_actions = []
    ordered = []
    for event in events:
        if not isinstance(event, dict):
            raise ValueError('malformed event')
        action = event.get('Action')
        if action not in ('start', 'run', 'pass', 'output'):
            raise ValueError('unexpected or failing action')
        if event.get('Package') != expected_package:
            raise ValueError('foreign or spoofed package')
        test = event.get('Test')
        if action == 'start' and test is not None:
            raise ValueError('test-level start event')
        if test is None:
            if action != 'output':
                package_actions.append(action)
            continue
        # Go reports t.Run children as TestParent/child. They are admissible
        # only beneath an explicitly selected root, and must complete their
        # own RUN/PASS lifecycle. Never treat an arbitrary child as a root.
        root = test.split('/', 1)[0]
        if root not in expected_tests or (test != root and not test.split('/', 1)[1]):
            raise ValueError('unselected test or subtest')
        if action != 'output':
            lifecycle.setdefault(test, []).append(action)
            ordered.append((test, action))
    if package_actions not in (['pass'], ['run', 'pass'], ['start', 'pass'], ['start', 'run', 'pass']):
        raise ValueError('incomplete package lifecycle')
    if any(actions != ['run', 'pass'] for actions in lifecycle.values()):
        raise ValueError('incomplete or duplicated witness lifecycle')
    if any(lifecycle.get(name) != ['run', 'pass'] for name in expected_tests):
        raise ValueError('incomplete or duplicated witness lifecycle')
    # A t.Run label may itself contain '/' (for example t.Run('case/variant')).
    # Go does not emit an event for every textual slash component. Require
    # an actually executed ancestor and correctly nested event chronology,
    # rather than inventing synthetic intermediate test events.
    positions = {}
    for index, (name, action) in enumerate(ordered):
        positions.setdefault(name, {})[action] = index
    for name in lifecycle:
        if '/' not in name:
            continue
        ancestors = [ancestor for ancestor in lifecycle if name.startswith(ancestor + '/')]
        if not ancestors:
            raise ValueError('orphan subtest lifecycle')
        parent = max(ancestors, key=len)
        if not (positions[parent]['run'] < positions[name]['run'] < positions[name]['pass'] < positions[parent]['pass']):
            raise ValueError('invalid subtest chronology')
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

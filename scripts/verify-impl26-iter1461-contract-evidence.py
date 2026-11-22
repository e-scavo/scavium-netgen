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
    # Iter1645: actual embedded admin UI and JS are served, with no server-secret editor.
    # Browser isolation and all possible secrets are not certified by this witness.
    'PX2.3': ('./cmd/scavium-faucet/internal/frontend', ('TestAdmin1643NoSecretEditing', 'TestAdmin1644StaticDispatch')),
    # Iter1641: no deployer-history or EIP-1271 wallet-only auto-approval.
    # Narrow unsupported-mechanism witness, not a live EIP-1271 integration.
    'PX7.7': ('./cmd/scavium-faucet/internal/chain', ('TestAuthority1640RejectsDeployerAndContractWalletWithoutOwnerGrant',)),
    # Iter1638: cooperative trusted RPC obeys deadline and produces no authority.
    # Does not certify transport timeout or a live provider.
    'PX7.17': ('./cmd/scavium-faucet/internal/chain', ('TestAuthority1637DeadlineDuringTrustedChainIDFailsClosed',)),
    # Iter1636: both backends execute the same cooldown contract in one test.
    # This is one narrow parity witness, not a blanket storage parity certificate.
    'PX6.3': ('./cmd/scavium-faucet/internal/faucet', ('TestParity1635AddressCooldownAcrossBackends',)),
    # Iter1633: independently execute route/method/Allow precedence against
    # malformed and valid HTTP resources. This is an offline semantics witness,
    # not a browser or full API acceptance certificate.
    'PX6.2': ('./cmd/scavium-faucet/internal/httpapi', ('TestAdminQueueDispatchPath1622', 'TestAdminClaimDispatchInvalidActions1625', 'TestAdminTokenDispatchRoutePrecedence1627')),
    # Iter1634: a human administrator can approve a pending registration and
    # repeated approval is rejected; this is NOT an on-chain authority override
    # or a certificate for every admin activation path.
    'PX7.14': ('./cmd/scavium-faucet/internal/admin', ('TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate', 'TestRegistrationReviewRequiresAtomicStoreIter38')),
    # Iter1629: both primary and secondary operator RPC endpoints reject
    # malformed schemes, missing hosts, embedded credentials and fragments.
    # This does not certify the remote RPC provider or on-chain authority.
    'PX7.1': ('./cmd/scavium-faucet/internal/config', ('TestRPCURL1629RejectsAmbiguousEndpoints',)),
    # Iter1611: legacy claims without wallet proof remain accepted for native-token
    # backward compatibility. Narrow test: does not certify the full Phase30 UI.
    'PX1.4': ('./cmd/scavium-faucet/internal/faucet', ('TestInMemoryWalletProofIsOptionalForLegacyClaim',)),
    # Iter1612: canonical block evidence is required before an atomic verified
    # registration can persist anything. This is a TOCTOU boundary witness,
    # not a live-chain or full three-stage freshness certificate.
    'PX7.11': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestVerifiedRegistration1016RejectsMissingCanonicalBlockWithoutSideEffects',)),
    # Iter1608-1610: independently exercised schema, runtime precedence and audit rollback.
    # These are narrow offline witnesses, not complete contract certification.
    'PX3.1': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestMigrateCreatesRequiredTables', 'TestMigrateCreatesIndexes')),
    'PX3.3': ('./cmd/scavium-faucet/internal/faucet', ('TestPersistentReadServiceRuntimeTokenBudgetOverridesEnv', 'TestPersistentReadServiceDynamicTokenBudgetResolution')),
    'PX3.6': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestTokenAuditBoundariesIter1040', 'TestLifecycleRollback1043TokenAuditAndReferences')),
    # Iter1605-1607: named, independently executed contract witnesses.
    # These remain focused offline evidence, not full CRUD/state/API certification.
    'PX3.2': ('./cmd/scavium-faucet/internal/admin', ('TestInMemoryAdminServiceReservedTokenIDsCannotBeShadowed', 'TestInMemoryListTokensLargeOffset')),
    'PX4.3': ('./cmd/scavium-faucet/internal/admin', ('TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate', 'TestInMemoryAdminServiceReservedRegistrationReviewRollsBackStatus')),
    'PX5.1': ('./cmd/scavium-faucet/internal/httpapi', ('TestAdminCampaignEndpointsRequireAuth', 'TestAdminCampaignUpdateEndpoint', 'TestAdminCampaignDispatchRejectsUnsupportedMethods')),
    # Iter1603: real signed HTTP registration and single-use challenge replay.
    'PX4.1': ('./cmd/scavium-faucet/internal/httpapi', ('TestWalletRegistrationHTTP1603', 'TestWalletRegistrationHTTPGuards1604')),
    # Iter1598-1600: HTTP rejection semantics, registration review authorization,
    # and disabled-token claim budget enforcement are separately witnessed.
    'PX2.2': ('./cmd/scavium-faucet/internal/httpapi', ('TestAdminRequiresToken', 'TestAdminWrongToken', 'TestAdminGetClaimNotFound')),
    'PX4.4': ('./cmd/scavium-faucet/internal/admin', ('TestRegistrationReviewRequiresAtomicStoreIter38', 'TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate')),
    'PX3.5': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestDynamicBudgetRejectsDisabledTokenInsideClaimTransaction',)),
    # Iter1595-1597: independent wallet registration proof, owner proof replay,
    # and owner-scoped mutation authorization witnesses. Offline only.
    'PX4.2': ('./cmd/scavium-faucet/internal/faucet', ('TestTokenRegistrationRequiresWalletProofIter44',)),
    'PX5.2': ('./cmd/scavium-faucet/internal/faucet', ('TestPersistentOwnerWalletProofConsumesOnceIter51',)),
    'PX5.3': ('./cmd/scavium-faucet/internal/admin', ('TestInMemoryOwnerCampaignRequiresOwnedToken', 'TestOwnerCampaignMutationsRequireAtomicStoreIter1287')),
    # Iter1475: HTTP bearer policy is exercised with absent, incorrect and disabled credentials.
    'PX2.1': ('./cmd/scavium-faucet/internal/httpapi', ('TestAdminRequiresToken', 'TestAdminWrongToken', 'TestAdminDisabledWhenNoToken')),
    # Iter1476: public catalog handler and its wallet alias are exercised independently.
    'PX3.4': ('./cmd/scavium-faucet/internal/httpapi', ('TestPublicTokens', 'TestWalletTokensAlias')),
    # Iter1477: registration audit rollback is observed against the durable SQLite store.
    'PX4.5': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestCreateTokenRegistrationWithAuditRollback',)),
    # Iter1478: campaign audit writes and rollback share a transactional boundary.
    'PX5.4': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestOwnerCampaign1295AuditFailureRollsBackCreateUpdateDisable',)),
    # Iter1479: explicit rollback injection is covered by a named SQLite regression.
    'PX6.4': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestLifecycleRollback1043CampaignAuditBoundary', 'TestLifecycleRollback1043TokenAuditAndReferences')),
    # Iter1472: wallet proof is verified before any trusted authority RPC.
    'PX7.16': ('./cmd/scavium-faucet/internal/faucet', ('TestPersistentTokenRegistrationAuthenticatesBeforeAuthorityRPC',)),
    # Iter1473: a wallet challenge is single-use even with concurrent submissions.
    'PX4.6': ('./cmd/scavium-faucet/internal/store/sqlite', ('TestRegistrationChallengeConcurrentSingleUseIter48', 'TestRegistrationChallengeOwnerAndExpiryIter48')),
    # Iter1474: owner mutations must fail closed without the atomic store capability.
    'PX5.5': ('./cmd/scavium-faucet/internal/admin', ('TestOwnerCampaignMutationsRequireAtomicStoreIter1287',)),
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
    # Iter1602: a package PASS must follow every selected test PASS, and
    # no test may start after the package terminates. Checking only the
    # per-test lifecycle allowed reordered or fabricated JSON transcripts.
    package_terminal = [i for i, event in enumerate(events)
                        if event.get('Test') is None and event.get('Action') == 'pass']
    if len(package_terminal) != 1 or package_terminal[0] != len(events) - 1:
        raise ValueError('package terminal PASS must be the final event')
    package_start = [i for i, event in enumerate(events)
                     if event.get('Test') is None and event.get('Action') in ('start', 'run')]
    if package_start != sorted(package_start) or (package_start and package_start[-1] >= package_terminal[0]):
        raise ValueError('invalid package lifecycle chronology')
    for name in lifecycle:
        test_events = [(i, event['Action']) for i, event in enumerate(events)
                       if event.get('Test') == name and event.get('Action') != 'output']
        if len(test_events) != 2 or test_events[0][0] >= test_events[1][0]:
            raise ValueError('invalid witness lifecycle chronology')
        if package_start and test_events[0][0] <= package_start[-1]:
            raise ValueError('test began before package execution')
        if test_events[-1][0] >= package_terminal[0]:
            raise ValueError('test finished after package PASS')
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

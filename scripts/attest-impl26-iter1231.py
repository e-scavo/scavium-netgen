#!/usr/bin/env python3
"""Conservative per-requirement evidence attestation; never equate a test to full acceptance."""
import collections
import json
import pathlib
import re
import sys

if len(sys.argv) != 3:
    raise SystemExit('usage: attest-impl26-iter1231.py go-test.jsonl report.md')
source, target = map(pathlib.Path, sys.argv[1:])
# Exact package/test identities, with deliberately limited claims.
base = 'scavium-netgen/cmd/scavium-faucet/internal/'
evidence = {
    'PX1.4': [('faucet', 'TestIdempotencyOmittedTokenMustMatchConfiguredDefault')],
    'PX2.1': [('httpapi', 'TestAdminRequiresToken'), ('httpapi', 'TestAdminWrongToken')],
    'PX2.2': [('httpapi', 'TestPublicTokensRejectsUnsupportedMethod')],
    'PX3.4': [('httpapi', 'TestPublicTokens')],
    'PX4.6': [('httpapi', 'TestWalletChallengeEndpoint'), ('faucet', 'TestInMemoryInvalidTokenDoesNotConsumeWalletChallenge')],
    'PX4.3': [('admin', 'TestPhaseXInMemoryRegistrationSharedReviewAndDuplicate')],
    'PX4.4': [('admin', 'TestInMemoryAdminServiceRegistrationApprovalRejectsDuplicateDynamicToken')],
    'PX5.1': [('httpapi', 'TestAdminCampaignEndpointsRequireAuth')],
    'PX5.3': [('admin', 'TestInMemoryOwnerCampaignRequiresOwnedToken')],
    'PX5.4': [('admin', 'TestSQLiteReadAdminServiceRollsBackCampaignDisableWhenAuditFails')],
    'PX5.5': [('admin', 'TestSQLiteReadAdminServiceRollsBackCampaignCreateWhenAuditFails')],
    'PX7.2': [('chain', 'TestValidateChainIDMatch'), ('chain', 'TestValidateChainIDMismatch')],
    'PX7.5': [('chain', 'TestAuthority1027RejectsDelegatedAndPush0ProxyBytecode')],
    'PX7.6': [('chain', 'TestVerifyERC20Role')],
    'PX7.11': [('chain', 'TestAuthority1102RejectsReorgAfterFinalGrant')],
    'PX7.14': [('httpapi', 'TestVerifiedActivationHTTPWithSQLiteAndRPC')],
    'PX3.5': [('faucet', 'TestPersistentReadServiceRejectsInvalidTokenBeforeCaptcha')],
    'PX3.6': [('httpapi', 'TestAdminSensitiveActionsEmitStructuredAuditLog')],
    'PX4.1': [('httpapi', 'TestPhaseXHandlerWiresInMemoryRegistrationToAdmin')],
    'PX4.2': [('faucet', 'TestTokenRegistrationRequiresWalletProofIter44')],
    'PX5.2': [('faucet', 'TestInMemoryInvalidTokenDoesNotConsumeWalletChallenge')],
    'PX7.16': [('faucet', 'TestPersistentTokenRegistrationAuthenticatesBeforeAuthorityRPC')],
    'PX7.3': [('chain', 'TestVerifyERC20Owner')],
    'PX7.4': [('chain', 'TestAuthority1032MetadataRecheckedBeforeEvidence')],
    'PX7.12': [('chain', 'TestAuthority1109DoesNotFallbackAfterOwnerRPCFailure')],
    'PX4.5': [('admin', 'TestAuditLogAppendAndRecent')],
    'PX7.17': [('chain', 'TestAuthority972CancelAtLastMetadataRPCFailsClosed')],
    'PX7.18': [('faucet', 'TestInMemoryReadServiceRejectsNativeWalletRegistrationBeforeProof'), ('faucet', 'TestPersistentReadServiceRejectsNativeWalletRegistrationBeforeProof')],
    # Iter1248: additional exact, previously executed functional contracts.
    'PX6.2': [('httpapi', 'TestAdminRuntimePolicyRequiresAuthAndValidJSON')],
}
all_ids = [f'PX1.{i}' for i in range(1, 5)] + [f'PX2.{i}' for i in range(1, 4)] + [f'PX3.{i}' for i in range(1, 7)] + [f'PX4.{i}' for i in range(1, 7)] + [f'PX5.{i}' for i in range(1, 6)] + [f'PX6.{i}' for i in range(1, 5)] + [f'PX7.{i}' for i in range(1, 19)]
assert len(all_ids) == 46
runs, passes = collections.Counter(), collections.Counter()
skips, fails = set(), set()
packages = set()
for line in source.read_text().splitlines():
    event = json.loads(line)
    key = (event.get('Package'), event.get('Test'))
    action = event.get('Action')
    if key[1] and '/' not in key[1] and key[1].startswith('Test'):
        if action == 'run': runs[key] += 1
        elif action == 'pass': passes[key] += 1
        elif action == 'skip': skips.add(key)
        elif action == 'fail': fails.add(key)
    elif not key[1] and action == 'pass':
        packages.add(key[0])
assert packages == {base + name for name in ('admin', 'chain', 'faucet', 'httpapi')} and runs and runs == passes and not skips and not fails
assert all(v == 1 for v in runs.values())
# Require the known complete four-package inventory, not merely a few selected tests.
# A minimum count alone is insufficient: one unrelated new test can conceal a missing old test.
manifest = pathlib.Path(__file__).with_name('impl26-iter1237-required-tests.json')
required = {(entry['package'], entry['test']) for entry in json.loads(manifest.read_text())}
assert len(required) == 569, 'required test manifest is malformed or incomplete'
missing = sorted(required - set(runs))
assert not missing, f'missing required top-level tests: {missing}'
assert len(runs) >= len(required), 'incomplete test inventory'
lines = ['# Impl26 iter1231–1232 — atestación individual conservadora', '',
         f'- Paquetes Go PASS: {len(packages)}; pruebas top-level ejecutadas y PASS: {len(runs)}; SKIP: {len(skips)}.',
         '- **Evidencia focalizada** no significa aceptación integral del requisito. Requisitos no vinculados permanecen pendientes.',
         '- Se valida la identidad exacta de cada test y sus eventos RUN/PASS; no se atribuye cobertura por nombres aproximados.', '',
         '| Requisito | Evidencia comprobada | Estado |', '|---|---|---|']
for req in all_ids:
    cases = evidence.get(req, [])
    missing = [(pkg, test) for pkg, test in cases if runs[(base + pkg, test)] != 1 or passes[(base + pkg, test)] != 1]
    if missing:
        raise AssertionError((req, 'missing required evidence', missing))
    state = 'EVIDENCIA FOCALIZADA (no cierre)' if cases else 'PENDIENTE de atestación individual'
    names = ', '.join(f'`{pkg}/{test}`' for pkg, test in cases) or '—'
    lines.append(f'| {req} | {names} | {state} |')
lines += ['', f'**Resultado:** {len(evidence)}/46 requisitos con evidencia focalizada ejecutada; {46-len(evidence)}/46 pendientes de mapeo; **0/46 certificados integralmente por esta ejecución**.',
          '', 'No incluye navegador, Wallet externa, RPC EVM real, SQLite completo ni interrupción dentro de COMMIT.']
target.write_text('\n'.join(lines) + '\n')
print(f'PASS {len(runs)} tests; {len(evidence)}/46 requirements with exact focused evidence, 0 full certifications; report {target}')

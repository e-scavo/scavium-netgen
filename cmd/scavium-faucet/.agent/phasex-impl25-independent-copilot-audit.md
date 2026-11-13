# Copilot independent audit — SCAVIUM Faucet PhaseX impl25

You are an **independent, read-only auditor**. Treat this checkout as the sole source of truth. Do not assume earlier assistant findings are correct; do not read another auditor's report until you have completed your own findings. Do not modify source, tests, configuration or documentation during this first pass. Never print secrets or `.env` values.

## Mandatory reading

Read `.agent/rules.md`, `.agent/commands.md`, `docs/scavium_faucet_public_features.md`, `docs/scavium_faucet_public_phase-roadmap-post14.md`, `docs/scavium-faucet/implementation-roadmap-after-phase19.md`, `docs/scavium-faucet/phasex-extensions-roadmap.md`, `docs/scavium-faucet/phasex7-onchain-authority.md`, `docs/scavium-faucet/phase30-wallet-integration.md`, `docs/scavium-faucet/configuration.md`, `docs/scavium-faucet/openapi.yaml`, `docs/scavium-faucet/deployment-phase30-migration.md`, relevant source, migrations and tests.

## Objective

Audit **every defined requirement** in PhaseX.1–X.7, including sub-iterations and cross-cutting invariants, and verify runtime wiring rather than simply counting files or trusting completion prose. Explicitly distinguish code completeness from production acceptance and Wallet integration. PhaseX is a permanent track; assess the currently specified baseline, not hypothetical future extensions.

## Required work

1. Build a requirements matrix from source documents; assign unique IDs, required behavior, implementation path:line, tests path:line, status `PASS`, `FAIL`, or `BLOCKED`, and reason.
2. Trace public, admin, and owner HTTP routes to handlers, interfaces, services, SQLite/in-memory implementations and migrations. Check authentication, challenge expiry/single-use, origin policy, token ownership, disabled tokens, campaign authorization, error contracts and legacy claims.
3. Trace ERC20 on-chain authority: Ownable, AccessControl, ERC165, proxies, role policy, metadata, chain ID, timeouts, stale evidence, revocation, optimistic concurrency, atomic audit, activation and cascade disable. Check fail-closed and default-off behavior. Unsupported proxy/EIP-1271/deployer methods must remain manual-only as specified.
4. Verify SQLite transactionality, migrations, fallback parity, idempotency, concurrent writes, budget and campaign accounting, audit failure rollback, and config-defined reserved token IDs.
5. Check deployment/config/documentation/OpenAPI against real code, including `SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE` default, effective policy and operator rollout gates. Do not infer production values from repository templates.
6. Execute, with Go 1.24+ and dependencies available: `bash scripts/verify-scavium-faucet-phasex7.sh`, `go test -count=1 ./...`, `go test -race -count=1 ./cmd/scavium-faucet/...`. Capture exact commands, exit codes and failures. If unavailable, mark BLOCKED; do not claim PASS.
7. Identify missing integration tests requiring a trusted RPC, real ERC20 contracts or the updated Wallet; propose a reproducible acceptance plan with safety constraints, not live mutations without operator approval.
8. Search for TODO/FIXME, stub/no-op paths, undocumented flags, unreachable routes, mismatched schema, unsafe defaults, accidental credential logging, and stale docs. Verify every finding from code, not search matches alone.

## Output contract

Write a **single Markdown audit report** at `docs/scavium-faucet/phasex-impl25-copilot-independent-findings.md` only after completing the read-only investigation. Include:

- Executive decision: `CLOSED`, `NOT CLOSED`, or `INSUFFICIENT EVIDENCE`, with explicit criteria.
- Requirement-by-requirement matrix with path:line evidence and corresponding test evidence.
- Findings ordered CRITICAL/HIGH/MEDIUM/LOW with reproduction, impact, minimal correction, regression test.
- Executed commands, exit codes and complete summary; separate observed from claimed historical tests.
- Runtime, config, OpenAPI and documentation consistency issues.
- Trusted-RPC and Wallet integration acceptance gates.
- Remaining blocked items and recommended smallest complete correction batch.

Do not implement corrections or change production. Report disagreements and uncertainties explicitly. Do not mark PhaseX.7 closed solely because its source or unit tests exist.

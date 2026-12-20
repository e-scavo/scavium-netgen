# SCAVIUM Faucet — Agent Rules After Phase 19

## Current context

Project: SCAVIUM Faucet inside `scavium-netgen`.

This is the only active project context. Do not mix assumptions, plans, code, or documentation from any other project.

The software is in production. Treat every change as production-impacting.

The current source ZIP/worktree is the only source of truth. Do not assume structure, behavior, or status from memory. Read the real files before changing anything.

## Canonical planning documents

Read these before every new phase:

- `docs/scavium_faucet_public_features.md`
- `docs/scavium_faucet_public_phase-roadmap-post14.md`
- `docs/scavium-faucet/implementation-roadmap-after-phase19.md`
- relevant files under `docs/scavium-faucet/*.md`
- relevant deployment files under `docs/scavium-faucet/deployment/*`
- relevant scripts under `scripts/*`

## Phase ordering

The post-Phase-14 roadmap must be completed before broader feature expansion.

Closed baseline:

- Phase 15: closed.
- Phase 16: closed.
- Phase 17: closed.
- Phase 18: closed with documented in-memory admin limitations.
- Phase 19: closed with post-audit hardening fixes.

Next required phases:

1. Phase 20 — SQLite-backed Admin State and Enforcement.
2. Phase 21 — Operator Observability and Alerting Baseline.
3. Phase 22 — Blockchain and Runtime Resilience.
4. Phase 23 — Operational Runbooks, Backup/Restore, and Wallet Procedures.
5. Phase 24 — Post-14 Roadmap Closure Audit.

Only after Phase 24 closure may work proceed to the broader feature backlog in `docs/scavium_faucet_public_features.md`.

Stage/Phase 4 professional-scale features are deferred temporarily and partially unless explicitly reactivated.

## Hard constraints

- Preserve public API contracts.
- Preserve the main claim endpoint: `POST /api/v1/claim`.
- Preserve normalized error envelopes: `code`, `message`, `details`, `request_id` where applicable.
- Preserve known error codes such as `captcha_failed`, `claim_rejected`, `rate_limited`, and `daily_budget_exceeded`.
- Preserve request headers: `Idempotency-Key`, `X-Request-ID`, `X-Correlation-ID`.
- Do not introduce large refactors.
- Do not introduce heavy dependencies.
- Prefer standard library and current internal packages.
- Do not add secrets, private keys, production RPC credentials, or real domains.
- Do not log secrets, bearer tokens, captcha tokens, raw request bodies, idempotency keys, private keys, or raw sensitive values.
- Maintain backward compatibility for clients that omit optional fields.
- Keep admin endpoints protected.
- Keep deployment topology: nginx terminates TLS and proxies to localhost Go backend.

## Delivery contract

Every delivery must be a partial ZIP containing only files that were created or modified for that phase/step. Never include the full project ZIP.

Every response to a completed step must include:

1. Files read.
2. Short analysis.
3. ZIP partial link.
4. Validation commands and results.
5. Complete Git commands.

## Documentation contract

Project docs live under `docs/scavium-faucet/*.md` and must be maintained incrementally.

Roadmap/source docs:

- `docs/scavium_faucet_public_features.md` is the feature backlog.
- `docs/scavium_faucet_public_phase-roadmap-post14.md` is the post-14 roadmap and must be completed before broader backlog work.
- `docs/scavium-faucet/implementation-roadmap-after-phase19.md` is the execution guardrail after Phase 19.

When a phase changes behavior, update the relevant docs in the same phase. Do not leave code and docs misaligned.

## Deployment/scripts contract

- `docs/scavium-faucet/deployment/*` contains maintained templates/configuration for the software and third-party services.
- `scripts/*` contains deployment and operations scripts.
- Any deployment/script change must be safe, idempotent where reasonable, and documented.

## Renewed 24-hour coding budget

The previous 24-hour coding window was consumed. Every new phase must be split into small steps that fit safely into a renewed 24-hour coding budget.

If a step appears too large, stop before coding and split it into smaller sequential steps. Do not push through a risky oversized change.

## Required execution pattern per step

1. Read the real files from the ZIP/worktree.
2. Confirm files read.
3. Implement the smallest complete change.
4. Add or update tests for code changes.
5. Update docs incrementally.
6. Run `gofmt` for Go files.
7. Run validation.
8. Package only changed/created files into a partial ZIP.
9. Provide complete Git commands.

## Architecture guardrails

Main code stays under:

```text
cmd/scavium-faucet/
├─ main.go
├─ internal/
│  ├─ app/
│  ├─ config/
│  ├─ domain/
│  ├─ httpapi/
│  ├─ store/sqlite/
│  ├─ faucet/
│  ├─ chain/
│  ├─ abuse/
│  ├─ admin/
│  ├─ frontend/
│  ├─ observability/
│  └─ ready/
└─ migrations/
```

Avoid moving packages unless a step explicitly requires it and the risk is justified.

## Git policy

Every step must use a branch.

Start:

```bash
git checkout main
git pull --ff-only
git checkout -b phase-XX.Y-short-name
```

Close:

```bash
git status --short
git add <changed-files>
git commit -m "phase XX.Y short description"
git checkout main
git merge phase-XX.Y-short-name
git branch -d phase-XX.Y-short-name
```

## Published canonical block identity — mandatory from Impl26 6565

- The operational SCAVIUM network uses Besu/QBFT. A generic Ethereum
  `types.Header.Hash()` or `types.Block.Hash()` is not a canonical block identity.
- Financial verification, watchers, authority checks, recovery, reconciliation,
  finality observations and CLI genesis/anchor pins must use the published RPC
  hash and a header from the same response through `internal/canonicalrpc` or the
  historical chain API that delegates to it. A missing capability, RPC error or
  contradictory response must fail closed; never compute a fallback hash.
- Concrete wrappers must forward the published-block capability explicitly.
  Narrow interface embeddings can hide methods of the underlying real client.
- `types.Transaction.Hash()` remains valid for transaction identity. The sole
  product header-hash exception is the reviewed, filtered QBFT proof algorithm
  in `scripts/impl26/qbftproof:hashFiltered`, pinned by the architectural guard.
  Generic Ethereum hash publication in historical mocks belongs in `_test.go`.
- Run `make check-canonicality GO_TEST_TIMEOUT=180s` for every incremental touching
  chain identity, funding, recovery, watchers or adapters. It performs type-aware
  static analysis and focused guard tests; it does not run the integral suite.
  `make test` and releases also require this guard. Do not silence violations
  with new broad allowlists, receiver-name matching or a production mock fallback.
- Format Go and organize imports before sealing an incremental. Validate the
  exact ZIP applied on a fresh operator base. Historical temporary trees use
  file copies, never hardlinks. Configure timeouts through environment variables
  rather than modifying sealed scripts or recomputing accepted hashes at runtime.

## Asset-aware ACK and terminal funding — mandatory from Impl26 6568

- An ERC20 transaction has two different identities: its EVM destination/value
  are contract/zero, while the economic payout is beneficiary/token amount.
  ACK, durable ACK inspection, restart recovery and public reporting must bind
  both to the same reserved claim and canonical signed transfer calldata.
- Every funded terminal writer must settle actual receipt gas inside the SAME
  SQLite transaction as the terminal claim/transaction. Recovery must persist
  full token metadata. Missing receipt/fee/event evidence is not free gas and
  must not be replaced by a reservation quote or transaction fee cap.
- A postcommit HTTP failure does not prove a rejected claim. Preserve its key
  and durable identity; recover using GET by claim ID or the read-only original
  key lookup. Never create a replacement claim to discover an existing result.
- Historic confirmed accounting may be corrected only through the explicit
  receipt-bound maintenance plan/apply operation with audit and idempotency.
  No manual SQLite edits, startup sweeps, journal deletion or retransmission.
- Validate cut 6568 with its focused runner and canonicality guard; preserve
  historical manifests and audit prefixes. A local PASS does not certify
  operational historical repair or authorize a new claim.

## Focused test timing — Impl26 6568.1

- The timeout of one `go test` process is shared by all selected tests. Do not
  treat an aggregate package timeout as proof that the final subtest deadlocked.
  Inspect its stack and the preceding successful tests first.
- Preserve the exact focal inventory. The 6568.1 runner compiles once per
  package and executes every original top-level test with all its subtests in
  a separate process, with a fresh bounded timeout and uncached results.
- Schema-only test images may be copied into independent temporary files to
  avoid replaying the complete migration history for every corruption case.
  ACK/restart/accounting fixtures must then use the production `Open(path)`
  configuration, with WAL, FULL synchronization and the existing busy timeout.
  Retain real close/reopen calls and tests whose purpose is running migrations.
- Never fix a test timeout by weakening runtime SQLite durability, deleting
  security assertions, silently skipping cases, changing production migrations
  or rewriting a historical manifest. Deliver and verify the new subcut.

## Classified static diagnostics — Impl26 6569.5

- Deliberate nil-context inputs in negative tests must retain their literal
  nil values, assertions and production guards. The 108 reviewed SA1012 sites
  are individually documented in `scripts/impl26/warnings_inventory_6569_5.json`.
  This is a fixed reviewed inventory, not permission to accept new warnings.
- Never replace an invalid context with a valid one, introduce opaque helpers,
  or disable an analyzer to make a negative test disappear from a report.
  Raw analyzer diagnostics remain visible and their exit statuses are retained.
- A source-inventory PASS does not mean Staticcheck or gopls ran. Fresh analyzer
  reports must contain exactly the reviewed sites; unexpected, missing or
  malformed findings fail the report check and require explicit review.
- Cut 6569.5 uses 600s for each focal top-level test and all its subtests, and
  a separate 600s build budget. Override through environment variables; never
  edit a historical sealed runner to change its defaults.


## Complete-suite test preparation — Impl26 6569.6

- General validation runs all compiled tests in the normal Go process per
  package, uncached. Do not equate independent focal test processes with a
  full-suite run: package globals and schema caches must coexist normally.
- For behavioral fixtures that only need the current empty schema, migrate
  once per package process and copy into a new independent temporary file.
  Preserve production Open, WAL/FULL/busy timeout, migrations themselves,
  explicit reopen/second-handle calls, crash paths and upgrade/DSN fixtures.
- Keep stale tests meaningful: fund campaign fixtures through the real funding
  API, provide complete receipt evidence and explicit published RPC identity.
  To test historical corrupt data, alter only a private test DB, verify the
  current guard rejects the mutation, restore exact original trigger DDL
  before reading/reopening, and assert the intended reader rejection.
- The current strict runner is scripts/impl26/run_go_integral_6569_6.py. It
  obtains the compiled inventory, preserves JSON events and rejects missing
  completions, failures, deadlines and any skipped test/subtest. A Go exit of
  zero with a SKIP is reported as INCOMPLETE. Install test prerequisites such
  as nginx instead of silently waiving those cases.
- TEST_TIMEOUT applies to the whole package (default 1800s). Package concurrency
  defaults to TEST_PACKAGE_PARALLELISM=1 to reduce competing DB writes.
  GO_TEST_TIMEOUT remains the separate focal/guard budget; changing it does
  not override the complete suite. Never use an unlimited timeout.
- Use the 6569.6 warning inventory for current source hashes/positions; all
  108 reviewed literal nil inputs and production guards remain. Earlier
  sealed inventories/runners are historical and replay through the current
  delivery verifier, not by modifying their accepted hashes.

## Impl26 6572.1 — SQLite queue contention and delivery continuity

- Only received recovery and exclusive payout reservation may explicitly attest
  precommit SQLite BUSY after failed BEGIN or successful ROLLBACK. Accept the
  concrete driver's primary/extended BUSY codes 5/261/517/773, not LOCKED,
  arbitrary Code() providers, text matching, or mixed causes.
- A failed COMMIT or rollback is not replay authorization. Keep the
  connection pinned until cleanup and discard it if the outcome is uncertain.
  Do not retry Send, signed attempts, broadcast, ACK, post-reservation guards
  or fence cleanup at the worker/supervisor level. Preserve all prior
  canonicality, signed journal, reservation and accounting controls.
- A positively unwound queue poll may defer twice, with a full configured
  poll interval before each fresh preflight; the third consecutive failure
  remains fail-stop. Cancellation is clean only after proven rollback.
- Preserve both historical branches 6571.1 and 6572; 6572 was sealed against
  6571, while the applied source also contains 6571.1 test corrections.
  Validate those tests/preimages separately; do not revert them in the
  current tree. Replay 6572 in a shadow with 6571.1 preimages only. The
  original 6571.1 audit snapshot is not in the supplied base; do not claim
  its original SHA passed or rewrite a historical manifest.
- The SCPROV1 original claim and reconciliation have independent operational
  acceptance. Never repeat the original payment or deposit for regression.

## Impl26 6573 — TESTNET Release Candidate, product completion

- Read `docs/scavium-faucet/SCAVIUM_Faucet_Impl26_TESTNET_RC.md` from repository
  root before selecting the next cut. This is the agreed completion objective;
  the current X.5 and handoff track evidence without silently changing scope.
- Close complete functional gates first. Fix P0 (security, accounting, fund
  loss, unauthorized access) and P1 (essential workflow blocked) in the same
  development cycle. Record P2/P3 with evidence, impact and post-RC owner;
  do not keep expanding hardening instead of delivering the product.
- Preserve the frozen Faucet-Wallet 6572 r2 contract, accepted SCPROV1 payment,
  append-only history, and prior security invariants. No live economic replay.
- Treat TESTNET RC and Mainnet acceptance separately. Do not waive critical
  controls; do not make a second Faucet VPS or deferred historical authority
  an unconditional TESTNET RC blocker. Keep these pending in X.5.
- An administrator hold/release and publication moderation are distinct;
  release never reactivates managed authorization. Browser pending markers are
  session-scoped, not server receipts. Do not auto-replay a mutation.

## Impl26 6574 — RC12 accepted, Web transport and coordinated closure

- The operator applied DEV/TESTNET 6573 and accepted SCPROV1 RC12 52/52 PASS.
  Read the complementary evidence under docs/scavium-faucet/evidence/6573-rc12;
  do not rerun its economic or administrative operations. Preserve historical seals.
- Fix RC3-WEB-01 only at the two existing Wallet edit routes (token metadata and
  campaign update, both aliases): exact-origin CORS PUT preflight, without
  credentialed CORS or any admin route exposure. Actual authorization stays
  in existing owner proof / managed LP1 CAS and SQLite guards.
- Prior roles identity acceptance (6533), actual RC12 transitions and local
  6574 negative role matrix are complementary evidence. Do not generate live
  privileged mutations solely to certify a matrix. Complete the remaining
  private scopes/edition and platform smoke on a separate approved fixture.
- Use RC_MATRIZ and RC_RUNBOOK 6574 for RC1–RC4; defer P2/P3 and keep the
  global X.5 historical percentage until a weighted re-assessment. No new
  Wallet cut unless there is a demonstrated defect requiring that repository.
- RC4 prepared build is not external RC. The delivery manifest digest
  identifies the delta, not a Git commit. Require strict integral/race,
  platform builds/smoke and operator acceptance before external distribution.


## Coordinación documental 6575 — entrada vigente
Leer obligatoriamente `docs/scavium_coordination_register.md` antes de seleccionar cualquier tarea. Registro revisión 1 compartido Wallet 26.5.2 / Faucet 6575; los procedimientos y restricciones de seguridad históricos se conservan. En caso de estados históricos incompatibles prevalece evidencia más reciente únicamente en el alcance acreditado; nunca convertir diferidos en PASS. IDs permanentes, etapas, dependencias, criterios de retorno y protocolo de continuidad allí definidos. No reabrir Phase 10, no repetir SCPROV1/SCTEST1, no tags/deploy/publicación/operaciones económicas por este corte. Verificar el incremental documental con `python3 -B scripts/impl26/verify_impl26_delivery_6575.py`. Antes de modificar runtime identificar ID y autorización, actualizar estado con evidencia y reconciliar contraparte antes de acta conjunta. Las tareas anteriores son historia, no nuevas órdenes de ejecución.

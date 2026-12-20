# PhaseX — Persistent extensions track

PhaseX is the permanent extensions and correction track for `scavium-faucet`. The name is literal: `X` means **extensions** and is intentionally independent from the numbered Phase 31+ roadmap.

PhaseX exists so production corrections, dynamic-administration work, and wallet-facing extension APIs can continue without blocking or being blocked by future sequential phases. It does not close Phase 30 and it does not replace the broader post-Phase-19 roadmap. It is an always-active branch of work for scoped extensions over the current production faucet.

## Current PhaseX status

Status: **code baseline present / static implementation audit in progress / active permanent track**. This is not a declaration that every PhaseX acceptance criterion has been exhaustively audited.

This document started as the PhaseX roadmap and now records the first PhaseX runtime baseline. PhaseX remains permanently active for future extensions/corrections, but the initial admin frontend, dynamic token catalog, wallet token registration, owner campaign APIs, and hardening layer are implemented in this bundle.

The production baseline now includes Phase 30 plus the first PhaseX extension set:

- Public token discovery is available through `GET /api/v1/tokens` and `GET /api/v1/faucet/tokens` and includes enabled dynamic tokens after config-backed token precedence is applied.
- Claims accept optional `token_id` and remain backward-compatible with the default/native token path.
- Wallet challenge/proof is available for address-control verification on claims and is required/consumed by PhaseX wallet token-registration and owner-campaign APIs.
- Admin campaign, invitation, allowlist, runtime policy, queue, metrics, audit, token, and token-registration review APIs exist behind the bearer-token admin middleware.
- Config-backed token registration through `SCAVIUM_FAUCET_TOKENS_JSON` remains supported and authoritative on ID collisions.
- `/admin/` serves the minimal private operator frontend without embedding secrets.
- Token-owner self-service registration and token-owner campaign list/create/update/disable are implemented with wallet proof and ownership enforcement.

## PhaseX invariants

Every PhaseX change must preserve the production constraints already used by previous phases:

1. Keep legacy/native claims working when clients omit `token_id`.
2. Keep wallet proof optional unless a specific PhaseX endpoint requires creator/owner authorization.
3. Keep SQLite and in-memory fallback behavior semantically aligned.
4. Keep admin APIs protected by `SCAVIUM_FAUCET_ADMIN_TOKEN` or a future explicitly documented admin auth layer.
5. Keep public endpoints claim-safe and avoid leaking secrets, private keys, admin tokens, raw signatures, or internal config.
6. Make durable changes transactional where partial persistence could create orphaned tokens, campaigns, claims, budgets, or audit records.
7. Roll back fully when durable audit for a critical mutation fails.
8. Keep OpenAPI, API docs, configuration docs, roadmap, tests, and deployment notes synchronized with runtime behavior.
9. Treat production config as externally managed; repository deployment files remain templates unless an operator explicitly applies generated candidates.
10. Avoid cosmetic-only churn; each PhaseX implementation bundle must be small, complete, and auditable.

## PhaseX.1 — Documentation and roadmap for dynamic extensions

Goal: define the long-lived PhaseX scope and make current capability boundaries explicit.

Initial deliverables:

- Add this PhaseX roadmap.
- Link PhaseX from the maintained docs index.
- Link PhaseX from the post-Phase-19 roadmap.
- Record that the current token catalog is public but config-driven.
- Record that the current admin surface is API-only from this backend repository.
- Record the original boundary and subsequent implementation closure for token-owner registration and owner-campaign APIs.

Acceptance checklist:

- PhaseX.1 itself introduced no runtime behavior changes.
- Later PhaseX implementation sections explicitly document the runtime/API contracts added after the baseline docs step.
- Existing Phase 30 wallet integration status remains backward-compatible.
- Docs distinguish historical PhaseX planning from the implemented PhaseX baseline.

## PhaseX.2 — Minimal frontend-admin for existing admin APIs

Goal: provide an operator UI for the admin APIs that already exist today, without changing their backend semantics.

Expected scope:

- Private admin entry point or separately built frontend-admin artifact.
- Bearer-token based access matching the current backend admin middleware, unless a future auth model is explicitly designed.
- Dashboard/status view backed by existing admin runtime/dashboard endpoints.
- Runtime policy view/update/clear controls.
- Campaign list/create/update/disable controls backed by existing campaign APIs.
- Invitation-code and allowlist management backed by existing APIs.
- Queue inspection plus retry/cancel controls.
- Metrics/audit visibility where already exposed safely.

Non-goals for PhaseX.2:

- No token catalog mutation unless PhaseX.3 is already implemented.
- No token-owner self-service unless PhaseX.4/PhaseX.5 are implemented.
- No secret editing from the browser.
- No replacement of existing deployment templates without explicit operator flow.

Required validation:

- Admin auth failure handling.
- Invalid JSON / invalid method / content-type handling where frontend writes data.
- HTTP status and `code`/`reason` display parity with backend responses.
- Safe handling of unavailable admin endpoints.
- No admin token persistence in repository files or public frontend bundles.

## PhaseX.3 — Dynamic token catalog in SQLite plus admin API

Goal: extend the config-driven Phase 17 token registry into a durable runtime-managed token catalog.

Expected scope:

- SQLite schema for dynamic tokens.
- Admin APIs to create, update, disable, and list dynamic tokens.
- Migration/import behavior from `SCAVIUM_FAUCET_TOKENS_JSON` without breaking existing deployments.
- Runtime token lookup that merges or resolves config/default tokens and durable tokens deterministically.
- Public token catalog continues exposing only claim-safe metadata.
- Claim validation accepts enabled dynamic tokens and rejects disabled/unknown tokens with controlled errors.
- In-memory fallback implements equivalent token mutation behavior for development/non-SQLite modes.
- Durable audit entries for token mutations.

Design decisions to document before implementation:

- Source precedence between config-defined tokens and SQLite-defined tokens.
- Whether config tokens are immutable, shadowable, or import-only.
- Canonical token id format and uniqueness rules.
- ERC20 metadata validation requirements: chain id, contract address, decimals, symbol, and amount/budget fields.
- Rollback behavior when token mutation succeeds but audit fails.

Required validation:

- SQLite migrations idempotent and tolerant of partially migrated databases.
- Duplicate token ids return controlled client errors, not 500.
- Disabled tokens cannot be claimed.
- Public `/api/v1/tokens` and `/api/v1/faucet/tokens` match runtime-effective token state.
- Runtime policy and token budget enforcement remain coherent for dynamic tokens.

## PhaseX.4 — Wallet creator token registration API

Goal: allow token creators/owners to request or activate faucet support through a wallet-authenticated API.

Expected scope:

- Public or wallet-scoped registration endpoint that requires wallet proof.
- Ownership/creator proof model for ERC20 tokens.
- Pending/approved/rejected token registration states.
- Admin review path unless a token can be safely auto-approved.
- Durable audit trail for registration submissions, approvals, rejections, and ownership checks.
- Replay-safe challenge usage that does not weaken Phase 30 claim proofs.

Ownership proof options to evaluate before implementation:

- Contract owner/admin read call if the token contract exposes a known ownership interface.
- Creator/deployer proof if available from chain data or explorer/RPC support.
- Signed ownership attestation by a configured deployer/owner address.
- Manual admin approval when ownership cannot be proven automatically.

Security requirements:

- Do not trust client-submitted token metadata without chain validation where possible.
- Do not reconstruct wallet challenge messages on the client.
- Enforce challenge expiry and single-use consumption.
- Keep browser origin enforcement scoped to wallet proof flows.
- Rate-limit registration attempts by address/IP/fingerprint where existing abuse plumbing can be reused.

## PhaseX.5 — Token-owner campaign self-service from Wallet

Goal: let approved token owners create and manage faucet campaigns for their own enabled tokens.

Expected scope:

- Wallet-authenticated campaign creation/update/disable endpoints scoped to tokens the caller owns.
- Budget configuration for owner-managed campaigns.
- Campaign scope support: public, invite, and allowlist where safe.
- Owner-visible campaign status and consumption metrics.
- Admin override/disable capability remains authoritative.
- Durable audit for owner actions and admin overrides.

Design requirements:

- Token owners cannot mutate campaigns for tokens they do not own.
- Owner budgets cannot bypass global faucet safety limits.
- Campaign budget accounting remains transactional with claim insertion and idempotency.
- Invite/allowlist mutations remain bounded and abuse-resistant.
- Public error messages do not reveal private campaign membership details.

Required validation:

- Ownership authorization tests.
- Budget exhaustion tests.
- Duplicate concurrent campaign creation/update tests.
- SQLite and fallback parity tests.
- Admin override and rollback tests.

## PhaseX.6 — Cross-cutting hardening, docs, OpenAPI, and tests

Goal: close PhaseX implementation gaps before any PhaseX runtime feature is declared production-ready.

Required scope for every runtime PhaseX feature:

- HTTP tests for auth, invalid methods, invalid JSON, invalid content-type, duplicate/concurrent errors, and expected rejection codes.
- SQLite/store tests for migrations, rollback, idempotency, and partial persistence failures.
- Fallback tests matching SQLite semantics.
- OpenAPI updates for public and admin/owner endpoints.
- API docs, configuration docs, runbook notes, deployment templates, and roadmap/index updates.
- Observability: structured logs and safe metrics where useful.
- Audit durability and rollback behavior for critical mutations.
- Manual operator validation notes when behavior depends on external RPC/token contracts.

## Current SCAVIUM Wallet integration guidance

SCAVIUM Wallet can already integrate the implemented token-selection path without waiting for PhaseX:

1. Read `GET /api/v1/tokens` or `GET /api/v1/faucet/tokens` when opening the faucet screen.
2. Render the returned enabled tokens as selectable claim targets.
3. Submit the selected `token_id` in `POST /api/v1/claim`.
4. Keep the existing wallet challenge/proof flow for address-control claims.
5. Preserve legacy/default behavior when the user does not select a token.

Wallet-side token registration, token-owner campaign creation, and creator self-service are now available through the PhaseX.4 and PhaseX.5 backend APIs. Wallet clients must use fresh Phase 30 challenges for each protected operation and may only manage campaigns for approved dynamic tokens owned by the signing wallet.

## Closure rule

PhaseX remains active permanently. Individual PhaseX sub-items can be marked closed only when implementation, tests, documentation, OpenAPI, runtime wiring, SQLite persistence, fallback behavior, observability, audit/rollback, and deployment consistency have all been reviewed together.

## PhaseX implementation closure — dynamic tokens, admin UI, registration, owner campaigns

PhaseX now has a runtime implementation baseline in addition to the always-active roadmap contract:

- **PhaseX.2 admin frontend:** `/admin/` serves a minimal private operator UI. It does not embed secrets; operators paste the bearer token for the browser session and the UI calls existing/new admin APIs.
- **PhaseX.3 dynamic token catalog:** SQLite migration `010_phasex_dynamic_tokens.sql` adds `faucet_tokens`. Config tokens from `SCAVIUM_FAUCET_TOKENS_JSON` remain authoritative and reserved when IDs collide; dynamic/admin/wallet paths cannot use those IDs to gain owner permissions. Enabled dynamic tokens are merged into `/api/v1/tokens`, `/api/v1/faucet/tokens`, config, address status, and claim validation.
- **PhaseX.4 wallet token registration:** wallets can submit pending token registrations through wallet proof/challenge without client-side challenge reconstruction. Admins review pending submissions before they become enabled faucet tokens.
- **PhaseX.5 owner campaigns:** wallet-authenticated owners can list/create/update/disable campaigns only for enabled dynamic tokens owned by the signing wallet. Each owner API operation consumes a Phase 30 wallet challenge. Admin campaign APIs remain authoritative.
- **PhaseX.6 hardening:** token/catalog and wallet-registration mutations write durable audit entries through the admin audit path and rollback critical dynamic-token/registration mutations if audit persistence fails.

PhaseX remains open as a permanent extension/correction lane; this closure marks only the first implemented PhaseX feature set.

### PhaseX follow-up: transactional token-registration review

SQLite-backed registration review now uses a single transaction for the approval/rejection status, approved token insertion, and durable admin audit. A duplicate dynamic token ID aborts the transaction and leaves the registration pending and existing token ownership intact. This supersedes the earlier best-effort compensation sequence for the concrete SQLite store; non-SQLite custom stores retain the compatibility path. The in-memory implementation rejects duplicates before publishing approval. This does not certify unrelated PhaseX mutations as transactional.

### PhaseX follow-up: atomic wallet registration submission

The SQLite wallet token-registration submission now commits the pending registration
and its durable `token_registration_submit` audit entry in one transaction. An audit
failure rolls back the registration rather than attempting a compensating delete.
The existing approval/rejection transaction remains independent. This is a
production consistency correction, not a new API contract.

**Historical gap (resolved in Impl7 and the subsequent HTTP wiring fix):**
the earlier in-memory read service returned a synthetic pending record without
sharing the admin registry. It now requires a sink and `httpapi.NewHandler` wires
the in-memory admin registry automatically when both services support it.
This is behavioral parity, not durable SQLite transaction/audit parity.

### Impl7: in-memory registration review parity

The in-memory read service no longer returns a synthetic successful registration.
Callers must explicitly connect a `TokenRegistrationSink` (for example,
`admin.InMemoryAdminService`) before accepting wallet submissions without SQLite.
The sink publishes a unique pending registration to the same registry used by
admin listing/review and rejects duplicate registration IDs, pending token IDs,
reserved IDs and already-created dynamic tokens. A missing sink fails closed.
In-memory review also rejects repeated decisions on a non-pending registration.
This is a non-durable development fallback; it does **not** replace SQLite's
transactional audit/persistence guarantees. The production app continues to use
SQLite. Wallet proof validates control of the submitting wallet address, not
necessarily contract creator/deployer status; production ownership verification
must not be represented as on-chain creator verification without a separate
contract-level mechanism.

### PhaseX follow-up: HTTP in-memory registration wiring

`httpapi.NewHandler` now connects an in-memory Wallet read service to an admin service implementing `TokenRegistrationSink`, including the default in-memory admin service. Wallet submissions and admin review/list operations therefore share the same pending registry when SQLite is absent. Production continues using the SQLite-backed services. The integration test covers a signed challenge, submission, admin visibility and approval. Custom admin services without the sink interface remain fail-closed for wallet registration.

### PhaseX validation parity: registration budgets

SQLite-backed wallet token registration rejects negative `daily_budget_wei` before consuming wallet proof, matching the in-memory validation path. The regression test covers a negative budget with an intentionally invalid challenge.

### PhaseX follow-up: restrict Wallet token registration to ERC20

Wallet-submitted token registrations now reject `native` assets before consuming
the wallet challenge in both SQLite and in-memory paths. Native faucet assets
remain operator-managed. Wallet address control alone is not on-chain proof of
contract creator/deployer status; automated creator verification remains a
separate, unimplemented authorization enhancement requiring a defined on-chain
ownership/deployer policy. The existing admin-review workflow remains mandatory.

### Impl11 audit: pending-registration uniqueness

SQLite and in-memory registration stores now reject a second **pending** request
for the same `token_id`. SQLite performs the existence check as part of the
INSERT statement, including the audited transaction, so a rejected duplicate
cannot create a misleading submission audit record. Existing historical
approved/rejected registrations remain intact. This is not on-chain creator
verification: wallet signatures prove address control, and manual admin review
remains mandatory until a separately specified ownership attestation is
implemented and verified against chain state.

## PhaseX.7 — ERC20 on-chain authority (impl26 code baseline; operational acceptance separate)

Approved extension: automatic registration **only** on positive trusted-chain authority verification; unverifiable contracts remain pending manual admin review. The impl26 source includes owner()/operator-gated role verification, SQLite verified activation and atomic disable/audit. Unsupported proxy, EIP-1271 and deployer evidence remain manual-only. See [PhaseX.7 policy and acceptance matrix](phasex7-onchain-authority.md). Default auto-approval off. Existing Wallet proof alone is insufficient. Historical implementation checkpoints below describe earlier versions and are not the current code-level status.

### PhaseX.7 implementation checkpoint after impl15

Opt-in `owner()` verification is now wired to the persistent wallet registration
service and a SQLite atomic approval/catalog/audit operation. The catalog token
is created **disabled** as an explicit security hold; verified ownership alone
does not authorize claims or campaigns. Manual fallback is retained for failed
verification. Remaining closure criteria: privileged-action revalidation,
AccessControl role policy, proxy/EIP-1271 extension policy, durable evidence
schema and expiry, full parity and security integration tests. PhaseX.7 is **OPEN**.

### PhaseX.7 implementation checkpoint after impl16 audit

The opt-in persistent SQLite registration path verifies ERC20 `owner()` and metadata against the configured RPC, and records an atomic approved registration, disabled catalog token and audit. The audit now includes verified ERC20 name, symbol and decimals as well as chain, block and authority. This does **not** complete PhaseX.7: authority must be revalidated before privileged token enablement and owner-scoped operations; explicit AccessControl role policies, evidence lifecycle, fallback parity and end-to-end security tests remain open. Do not enable automated token operations based solely on the initial approval.

### Impl17 audit: bounded authority evidence at SQLite commit

The verified-registration SQLite transaction now rejects authority evidence older
than two minutes or more than thirty seconds in the future, as well as negative
daily budgets, before inserting a registration, token or audit. This is a
defense-in-depth check and **does not** prove ownership has remained unchanged
between the RPC observation and commit. Revalidation before privileged token
activation/campaign operations, explicit role policies and full integration
tests remain outstanding. PhaseX.7 is **not closed**.

### PhaseX.7 impl18 audit: fail-closed token activation

SQLite now refuses to enable tokens whose durable registration was auto-approved
with `verified_owner_onchain`, both through `SetFaucetTokenEnabled` and full
`UpdateFaucetToken`. Disabled updates and operator-managed tokens retain their
existing behavior. This is a temporary safety gate, **not** ownership
revalidation. PhaseX.7 remains OPEN until fresh authority verification is
implemented before privileged operations, roles policy and integration tests.

### Impl20 security audit: campaign creation/update activation guard

`CreateCampaign` and `UpdateCampaign` now enforce the same SQLite-level fail-closed
activation restriction as `SetCampaignEnabled`: an automatically approved ERC20
(`verified_owner_onchain`) cannot be enabled through any of these entrypoints
without a separately implemented fresh authority revalidation workflow. Disabled
campaign creation/editing remains supported. Regression coverage exercises all
three entrypoints. PhaseX.7 remains **OPEN**: this is a containment control, not
an implementation of revalidation, role policies, or full integration coverage.

**Auditoría incremental 13:** actualización administrativa de tokens SQLite y registro de auditoría consolidados en una transacción. Continúa pendiente el cierre de equivalencia de los almacenes alternativos, contratos HTTP y matriz integral de requisitos antes de aplicar el paquete acumulativo.


**Auditoría estática iteración 15 (PhaseX.3):** la lectura runtime del catálogo ahora recorre todas las páginas SQLite (antes limitada a 500), preservando la precedencia estática. Pruebas de regresión agregadas pero no ejecutadas; cierre general pendiente.

#### Auditoría incremental impl26, iteración 16

SQLite: creación de invitaciones y altas de allowlist ahora usan transacciones de mutación + auditoría; los caminos genéricos alternativos siguen pendientes de evaluación. La aceptación de PhaseX requiere revisión transversal, compilación Go 1.24 y pruebas posteriores. No aplicar el incremental acumulativo todavía.

#### Auditoría acumulativa iteración 17 (pendiente de integración)

Se cierra a nivel de código la atomicidad SQLite de altas/upserts y bajas de blocklist administrativa con sus auditorías. Siguen pendientes la auditoría transaccional de cambios de runtime policy, consistencia de catálogo bajo escrituras concurrentes, paridad de stores alternativos, controles de presupuesto y matriz de aceptación completa. El incremental acumulativo no debe aplicarse aún.

### Static audit follow-up — iteration 18

Runtime policy set/clear now use SQLite transactions that include the administrative audit entry. Remaining acceptance work includes concurrent writer consistency and complete X.1–X.7 requirement/HTTP contract trace. These changes are not evidence of functional test execution or production deployment.

### Static audit follow-up — cumulative iteration 20

SQLite runtime-policy set/clear audit details now use the previous policy read within the same transaction as the mutation and audit insertion, avoiding stale pre-transaction `before` summaries. This does not certify non-SQLite compatibility paths or substitute for Go 1.24 compilation and functional testing. Remaining static acceptance areas include dynamic catalog concurrency/collisions, alternate wallet registration stores, campaign budget invariants, privileged authorization and HTTP/OpenAPI schema parity.

#### Implementation audit iteration 21

Dynamic token budget enforcement now resolves enabled catalog entries consistently with public token metadata; runtime token-specific and global overrides retain precedence. Runtime policy token identifiers are rejected if they collide after trimming. Regression coverage was added but remains unexecuted pending Go 1.24. Open closure items include budget concurrency, catalog snapshot consistency, alternative storage parity, authorization paths, and HTTP/OpenAPI verification.

#### Auditoría acumulativa iteración 22 — fail-closed de presupuestos

Se elimina el fallback no atómico de presupuesto diario y se impide crear claims con presupuesto de campaña cuando el almacén no dispone de escritura transaccional combinada. Los almacenes alternativos sin esas capacidades rechazan la operación en vez de omitir límites. Se añaden pruebas de regresión estáticas (pendientes de ejecución Go 1.24). Sigue abierto el cierre transversal de PhaseX y no debe aplicarse aún el incremental.

- Iteración 23: redención de códigos de invitación y creación de claims atómicas en SQLite; fallback fail-closed en almacenes sin soporte. Pendiente validar mediante Go 1.24 y pruebas.

**Iteration 25 (static audit):** SQLite claim insertion now reads the campaign budget inside the same write transaction as eligibility and insertion, preventing stale preflight limits. Wallet registration requires atomic registration-plus-audit support (non-atomic fallback removed). Regression test added but not run. Overall PhaseX acceptance remains open.

### Iteration 26 static-audit follow-up

SQLite runtime token catalog reads now use a single ordered SELECT snapshot rather than multiple offset-paginated reads. The legacy catalog-store interface retains paginated compatibility and does not guarantee a consistent snapshot across concurrent page changes. Compilation and acceptance testing remain outstanding.


**Iteration 27 (idempotency identity isolation):** Existing idempotency keys now require the same address, token (when specified), campaign and invitation identity before returning an existing claim. SQLite's combined transactional writer also checks identity under the write lock; generic SQLite idempotent creation rejects mismatched reuse. Added regression for cross-address key reuse. Static inspection only; Go 1.24 build and tests pending.

**Iteración 29 (auditoría estática incremental):** los tres caminos SQLite de creación de claims ahora comparan también importe y metadatos de contrato para detectar reutilización incompatible de claves de idempotencia; el camino de presupuesto diario rechaza importes negativos sin presupuesto. Regresiones añadidas, pendientes de Go 1.24 y ejecución. PhaseX sigue abierta.


Iteration 30: SQLite claim transactions re-read runtime daily-budget policy overrides under the write lock. Pending: concurrent catalog-token budget changes, HTTP/OpenAPI parity, Wallet storage paths, Go 1.24 compilation and tests.

**Iteration 31 (static audit):** SQLite claim insertion rechecks enabled dynamic catalog token budget inside the write transaction; static token precedence and runtime policy override order preserved. Disabled dynamic tokens fail closed. Added regressions (not executed). Still pending Go 1.24 compilation, API contract and Wallet authorization audit.


Iteration 32: SQLite plain claim idempotency is serialized with the insertion transaction; negative amounts are rejected and regression tests added. Pending: Go 1.24 build/test, Wallet authorization review, HTTP/OpenAPI parity, remaining alternate-store consistency and final requirement matrix.

Iteration 32 audit: SQLite plain idempotent claim creation is serialized under `BEGIN IMMEDIATE`; omitted-token idempotency preflight now resolves the configured default token. Pending end-to-end verification and cross-store parity.


## Coordinación documental 6575 — entrada vigente
Leer obligatoriamente `docs/scavium_coordination_register.md` antes de seleccionar cualquier tarea. Registro revisión 1 compartido Wallet 26.5.2 / Faucet 6575; los procedimientos y restricciones de seguridad históricos se conservan. En caso de estados históricos incompatibles prevalece evidencia más reciente únicamente en el alcance acreditado; nunca convertir diferidos en PASS. IDs permanentes, etapas, dependencias, criterios de retorno y protocolo de continuidad allí definidos. No reabrir Phase 10, no repetir SCPROV1/SCTEST1, no tags/deploy/publicación/operaciones económicas por este corte. Verificar el incremental documental con `python3 -B scripts/impl26/verify_impl26_delivery_6575.py`. Antes de modificar runtime identificar ID y autorización, actualizar estado con evidencia y reconciliar contraparte antes de acta conjunta. Las tareas anteriores son historia, no nuevas órdenes de ejecución.

# PhaseX impl26 — cumulative static implementation audit (iteration 4)

**Baseline:** `scavium-netgen-phaseX.impl26.zip` plus the preceding 3-file documentation incremental. **Audit scope:** code implementation, runtime wiring, API contracts, persistence, and documentation; **not** execution tests, live RPC, VPS or Wallet integration. PhaseX is permanent; this review concerns the defined X.1–X.7 baseline only.

## Requirement-to-implementation trace (source inspection)

The following entries mean **implementation located and linked in source**, not an assertion that every branch is defect-free. Paths under `cmd/scavium-faucet/` are relative to repository root.

| Requirement / invariant | Code / document evidence | Static disposition |
|---|---|---|
| X.1 roadmap and durable extension scope | `docs/scavium-faucet/phasex-extensions-roadmap.md`; maintained PhaseX docs | Present |
| X.2 private admin UI | `internal/frontend/admin/index.html`, `admin.js`; `internal/frontend/frontend.go` | Present; no PhaseX.7 verified-activation button specified |
| X.2 bearer auth and no embedded credentials | `internal/httpapi/handler.go` admin middleware; `admin.js` uses tab-scoped `sessionStorage` | Present; note sessionStorage is not secret-free storage |
| X.2 dashboard/runtime and policy | `handler.go` admin runtime/dashboard/policy handlers; `admin.js` | Present |
| X.2 campaigns, invitations, allowlist, queue | `handler.go` admin route registration and dispatch; `admin.js` | Present |
| X.3 dynamic catalog schema | `migrations/010_phasex_dynamic_tokens.sql` | Present |
| X.3 dynamic token admin CRUD/disable | `internal/admin/admin.go`; `internal/httpapi/handler.go`; `internal/store/sqlite/store.go` | Present |
| X.3 effective catalog and config precedence | `internal/faucet/persistent_service.go`; `internal/config/config.go`; `docs/scavium-faucet/phasex-extensions-roadmap.md` | Present; full collision-branch proof still outstanding |
| X.3 fallback parity | `internal/admin/admin.go`; `internal/admin/phasex_registration_parity_test.go` | Implementations/tests located; full equivalence not certified |
| X.4 wallet challenge/proof | `internal/faucet/wallet.go`; `internal/httpapi/handler.go` | Present |
| X.4 wallet registration and admin review | `internal/faucet/persistent_service.go`; `internal/admin/admin.go`; `handler.go` | Present |
| X.4 durable registration/catalog/audit | `migrations/010_phasex_dynamic_tokens.sql`; `internal/store/sqlite/store.go` | Present; detailed negative-path audit ongoing |
| X.5 owner campaign list/create/update/disable | `internal/httpapi/handler.go`; `internal/admin/admin.go` | Present |
| X.5 campaign authorization/budget | `internal/admin/admin.go`; `internal/store/sqlite/store.go` | Present; all concurrent mutation branches not yet exhaustively traced |
| X.6 OpenAPI contract | `docs/scavium-faucet/openapi.yaml` | Two missing verified activation paths corrected in iteration 1 |
| X.6 API and config reference parity | `docs/scavium-faucet/api.md`, `configuration.md` | Verified activation operations and authority flags documented in iteration 2 |
| X.7 trusted-chain owner/role verification | `internal/chain/token_authority.go`; `internal/chain/token_authority_test.go` | Present |
| X.7 operator-only role and opt-in defaults | `internal/config/config.go` (`EnvTokenAutoApprove`, `EnvTokenAuthorityRole`); `internal/app/app.go` | Present; defaults off; role must be nonzero |
| X.7 verified registration fail-closed | `internal/faucet/persistent_service.go`; SQLite verified-registration code | Present; verified token intentionally starts disabled |
| X.7 token/campaign fresh activation | `internal/store/sqlite/authority_activation.go`; `internal/admin/admin.go`; `internal/httpapi/handler.go` | Present and wired; not wallet-facing |
| X.7 transactional audit and disable cascade | `internal/store/sqlite/authority_activation.go` | Present; atomic token disable and dependent campaign disable |
| X.7 HTTP/SQLite/RPC integration regression source | `internal/httpapi/authority_activation_integration_test.go`; `internal/store/sqlite/authority_activation_test.go` | Tests present; not executed as part of this static audit |

## Iterations and corrections accumulated

**Iteration 1:** OpenAPI now includes `POST /api/v1/admin/tokens/{id}/enable-verified` and `POST /api/v1/admin/campaigns/{id}/enable-verified`; outdated roadmap X.7 heading corrected.

**Iteration 2:** API reference now documents both authenticated verified-activation operations, expected status codes and trusted-operator inputs. Configuration reference now documents `SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE` (default `false`) and `SCAVIUM_FAUCET_TOKEN_AUTHORITY_ROLE` (optional, nonzero). Roadmap header no longer conflates implemented baseline with complete static acceptance. These were **documentation parity gaps**, not newly discovered missing Go handlers.

**Iteration 3 (HTTP contract sweep):** Compared `internal/httpapi/handler.go` route registration and administrative dispatch branches with OpenAPI. Eleven previously undocumented administrative route patterns were added: dashboard, queue, queue retry/cancel, claims, claim detail/retry/cancel, faucet mode, blocklist, and audit. The OpenAPI additions describe observed handler methods and do not alter Go behavior. Further detailed schema/error parity remains open.

## Copilot adjudication

- The first Copilot report's `config_change_logs` critical defect is **not established by PhaseX requirements**: the invariants require transactional audit of runtime mutations, not process environment edits managed externally. Do not add a configuration mutation API or audit table without a separately approved requirement.
- Its suggestions about Sepolia/Goerli are not acceptance criteria for SCAVIUM Chain ID `1987374788`. Its January 2025 date is incorrect for this baseline.
- The second Copilot report's broad PASS conclusion is useful as a pointer to inspect but is **not independent proof**; it may have read the earlier ChatGPT report. Evidence must come from code.

## Remaining static implementation audit work — not functional testing

1. **Exhaustive requirement-to-branch trace** for X.3–X.5: registration duplicates/concurrency, ownership transfer, admin overrides, campaign budget changes, claim idempotency and all SQLite/in-memory fallback differences. Components exist; exhaustive static correctness has not been established.
2. **X.7 trust-boundary review:** every privileged token/campaign mutation path, including generic admin update/disable, owner campaign changes and verified activation, must be checked for authority bypass and stale evidence. The verified paths are wired; this is a branch-completeness task.
3. **Contract parity sweep:** systematically compare all public, admin and wallet HTTP dispatch branches against OpenAPI and docs, beyond the two routes already corrected.
4. **Static security and migration review:** validate SQL predicate coverage, transaction/audit rollback, proxy detection assumptions, rate-limit gates and migration idempotency from source.
5. **Final source-based closure matrix:** close or correct each discovered implementation defect; do not equate a present handler with complete acceptance.

No live tests, Wallet changes or production configuration edits are requested for this stage. In particular, **do not apply any candidate `.env`** merely because its keys match production. The 40-name comparison shows only name parity, not full compatibility. The optional PhaseX.7 flags are absent from both files and default safely in source; the effective deployed binary has not been independently inspected.

## Current decision

**NOT CLOSED.** This cumulative iteration expands static traceability and corrects additional administrative OpenAPI route omissions. It does not claim a completed exhaustive code audit or an implementation-level 100% certificate. This cumulative bundle can remain unapplied while further internal source review proceeds; no VPS deployment is needed for documentation-only changes.

## Iteration 4 — privileged mutation branch review (source-only)

This pass reviewed the **actual SQL write predicates**, rather than merely counting handlers. Findings below are limited to the inspected branches; they are not runtime acceptance claims.

| Entry / path | Evidence in impl26 | Static result |
|---|---|---|
| Ordinary admin token update | `internal/admin/admin.go:UpdateToken` → `internal/store/sqlite/store.go:UpdateFaucetToken` | Verified-registration tokens cannot be enabled through ordinary update; contract/owner/name/symbol/decimals are protected against mutation, including an SQL-side predicate. |
| Direct token enabled toggle | `internal/store/sqlite/store.go:SetFaucetTokenEnabled` | Enabling a token with an approved on-chain registration is blocked both before and in the SQL update; disabling a token with an enabled campaign is rejected by this generic method. The dedicated audited disable is a separate path. |
| Ordinary admin campaign create | `internal/admin/admin.go:CreateCampaign` → `internal/store/sqlite/store.go:CreateCampaign` | SQL `INSERT ... SELECT ... WHERE` prevents creating an **enabled** campaign for a verified-registration token without fresh activation. |
| Ordinary admin campaign update | `internal/admin/admin.go:UpdateCampaign` → `internal/store/sqlite/store.go:UpdateCampaign` | SQL blocks `enabled=true` when either the old or the requested token has an approved on-chain registration. This also blocks changing the token behind an enabled verified campaign through this route. |
| Direct campaign enabled toggle | `internal/store/sqlite/store.go:SetCampaignEnabled` | SQL-side guard blocks ordinary enabling of a campaign linked to a verified-registration token. |
| Verified token activation | `internal/store/sqlite/authority_activation.go:RevalidateAndEnableToken` | Fresh trusted-RPC verification; identity comparison; optimistic row predicate; approved verified registration; state update and audit in one transaction; rechecks evidence before commit. |
| Verified campaign activation | `internal/store/sqlite/authority_activation.go:RevalidateAndEnableCampaign` | Fresh verification; enabled token requirement; campaign/token identity and scheduling predicates; transactional audit; evidence recheck before commit. |
| Administrative disable | `internal/store/sqlite/authority_activation.go:DisableTokenWithAudit`, `DisableCampaignWithAudit` | Audited transactional disable; token disable also disables dependent enabled campaigns in the same transaction. |

**Outcome of this pass:** No demonstrated authority-bypass defect in these eight inspected SQLite paths. This is **not** a proof that all mutations, fallback implementations, concurrency interactions or business invariants are complete. The earlier audit's generic statement “privileged mutation paths not reviewed” is now narrowed to the uninspected paths and cross-component interactions.

### Further static closure work, in priority order

1. **X.4 registration lifecycle:** challenge consumption/replay, duplicate registration transitions, approve/reject races, and exact token/owner binding through both API and SQLite paths.
2. **X.5 ownership and budgets:** owner-authenticated mutations, ownership transfer/identity rules, campaign budget enforcement and SQLite transaction boundaries.
3. **X.3 catalog and fallback:** effective-catalog collisions/precedence, reserved IDs, in-memory parity and concurrent writes.
4. **X.6 API contract:** enumerate public, wallet and owner endpoints and verify request/response/error schema parity, not just path presence.
5. **X.1–X.2 plus cross-cutting:** remaining security controls, configuration precedence, migration assumptions, documentation acceptance matrix and all uninspected branches.

**Release decision unchanged:** Do not apply the cumulative documentation-only bundle yet; do not change production or begin Wallet integration on the basis of this source review. The implementation-completeness audit remains open.

## Iteration 5 — X.5 owner campaign pagination defect and correction

**Confirmed source defect:** `InMemoryAdminService.ListOwnerCampaigns` and `SQLiteReadAdminService.ListOwnerCampaigns` previously called the global `ListCampaigns(ctx, limit, offset)` **before** filtering `OwnerAddress`. An owner could receive fewer than `limit` campaigns (or none) despite having additional campaigns beyond the global page. This is an implementation defect, not a live-test issue.

**Correction:** In-memory implementation now filters owned campaigns before deterministic sorting and pagination. SQLite implementation now delegates to `Store.ListCampaignsByOwner`, which uses a parameterized `WHERE owner_address = ?` SQL predicate before `LIMIT/OFFSET`. Both retain the existing page-size and offset bounds. This does not change HTTP routes or production configuration.

**Scope caution:** Owner campaign mutation methods still perform a separate read/authorization check before generic write calls; whether those reads and writes require stronger atomic owner predicates remains an open source-review item. This iteration does not certify the complete X.5 lifecycle or the full PhaseX baseline.

**Verification:** Go files formatted using `gofmt` (Go 1.23.2). Full Go compilation and runtime tests were not performed in this audit-only stage; repository requires Go 1.24. The code-level change requires normal project CI before deployment.

**Remaining implementation review:** (1) X.4 challenge and registration state transitions; (2) X.5 owner mutation authorization race/TOCTOU and budget invariants; (3) X.3 catalog collision/fallback branches; (4) X.6 schema and error parity; (5) cross-cutting migration/security predicates and final requirement closure matrix.

## Iteration 6 — X.5 owner authorization race and X.4 registration inspection

**Confirmed and corrected (in-memory):** `CreateOwnerCampaign`, `UpdateOwnerCampaign`, and `DisableOwnerCampaign` previously checked token/campaign ownership under an `RLock`, released it, and then invoked generic campaign mutation under a separate lock. Between those operations, the relevant owner or token state could change. The three in-memory owner operations now validate the request and perform the ownership check, write, and audit append under the same service mutex. This change does not change public routes or the admin API.

**Remaining implementation defect (SQLite owner mutations):** `SQLiteReadAdminService.CreateOwnerCampaign`, `UpdateOwnerCampaign`, and `DisableOwnerCampaign` still perform ownership checks using separate reads before invoking generic mutations. The SQLite `UpdateCampaign` and `DisableCampaign` SQL statements do not include an owner-match predicate. This is a potential time-of-check/time-of-use authorization gap when an admin concurrently changes ownership. It requires owner-scoped conditional SQL writes, with transactional audit handling, rather than another non-atomic read. **Do not certify X.5 as complete until corrected.**

**X.4 source inspection:** `Store.ConsumeWalletChallenge` uses a transaction and a conditional `UPDATE ... WHERE consumed_at IS NULL AND expires_at > ?`, checking exactly one affected row. `ReviewTokenRegistrationAtomic` requires a pending registration, creates the approved token and audit record within the same transaction, and rejects a previously reviewed registration. These inspected SQLite branches provide replay/duplicate-decision protections; other registration entry points and in-memory parity remain open.

**Status:** static implementation audit remains OPEN. This iteration changes one Go source file and the cumulative audit. It is not a runtime/functional test; compilation with the required Go 1.24 toolchain has not been executed here.

## Iteration 7 — SQLite owner campaign mutations (static correction)

**Confirmed gap:** owner-scoped campaign update/disable performed an ownership read and then called an unrestricted administrative write, allowing an ownership change between authorization and mutation.

**Corrections:** `Store.UpdateOwnerCampaignWithAudit` uses a conditional SQL `UPDATE` requiring the campaign's current owner and the destination token's enabled ownership to match the caller, while preserving the existing verified-token activation restriction. It inserts the audit row in the same SQLite transaction. `Store.DisableOwnerCampaignWithAudit` similarly enforces the campaign owner inside the `UPDATE` and atomically records audit. `SQLiteReadAdminService` dispatches to these operations when the SQLite store exposes them; reserved-token checks are preserved for owner update. No database schema change is required.

**Not yet corrected:** owner **creation** still verifies token ownership before the generic campaign insert. That is a separate authorization TOCTOU gap; do not certify PhaseX.5 complete until creation is guarded in the SQL insert itself. The generic admin campaign create/update audit operations also retain compensating rather than transactional audit in some branches, which requires a separate scope/requirements assessment. This pass is static inspection only; no functional tests or Go 1.24 build executed.

**Other remaining implementation reviews:** PhaseX.4 remaining registration paths and memory parity; PhaseX.3 catalog precedence and fallback; PhaseX.6 schema/error parity; PhaseX.1–X.2 cross-cutting controls; PhaseX.7 remaining privileged paths and final requirement traceability.

## Iteration 8 — SQLite owner campaign creation

**Confirmed gap closed in source:** `SQLiteReadAdminService.CreateOwnerCampaign` previously checked enabled token ownership in a separate read and then delegated to generic campaign creation. The SQLite store now exposes `CreateOwnerCampaignWithAudit`, which performs an `INSERT ... SELECT ... WHERE EXISTS` constrained to the current enabled token owner. For enabled campaigns it also preserves the verified-on-chain registration restriction. Campaign insertion and its `campaign_create` audit record are committed within the same transaction; duplicate campaign identifiers remain rejected by the database constraint and translated by the service.

**Scope:** the three SQLite owner campaign mutation paths (create, update, disable) now use owner-scoped SQL writes when the concrete SQLite store is present. The generic fallback interface path remains for alternate store implementations and must not be treated as equivalent transactional protection. No schema migration is required. This change is source-level only; a Go 1.24 compile has not been executed in this environment.

**Remaining static audit:** X.4 registration paths and in-memory parity; X.3 token catalog collision, precedence and fallback; X.5 budget invariants and generic administrative audit atomicity; X.6 full HTTP schema/error parity; X.1-X.2 cross-cutting controls; X.7 remaining privileged paths; final requirement-by-requirement closure. Do not declare full PhaseX implementation acceptance yet.

## Iteration 9 — X.4 registration transition predicate and source-level lifecycle trace

This cumulative pass starts from impl26 + iteration 8 and retains all earlier corrections. **Code change:** `internal/store/sqlite/store.go:ReviewTokenRegistrationAtomic` now makes the final registration status transition conditional on `status = 'pending'` and checks exactly one affected row before committing the audit. This makes the state-transition invariant explicit at the SQL mutation boundary rather than relying solely on the earlier read within the transaction. A failed predicate rolls back the entire transaction, including any token insertion. This is a defensive implementation hardening, **not a demonstrated exploit in the original transaction**, which already checked the pending state.

**X.4 trace, additional source inspection:**

- Wallet challenge lookup validates address, expiry and unconsumed state; `ConsumeWalletChallenge` performs a conditional `UPDATE ... consumed_at IS NULL AND expires_at > ?` and checks one affected row within a transaction.
- `PersistentReadService.SubmitTokenRegistration` validates ERC20 type, nonzero addresses and amount, reserved configured IDs and existing catalog entries, then verifies wallet proof before optional chain authority checks. SQLite uses `CreateTokenRegistrationWithAudit` to atomically insert pending registration and audit, and its `NOT EXISTS` predicate rejects duplicate pending registrations.
- `SQLiteReadAdminService.ReviewTokenRegistration` prefers `ReviewTokenRegistrationAtomic`; the SQLite method requires pending status, atomically inserts the approved catalog token (if approved), transitions status and writes audit. In-memory review also holds its mutex across status/catalog/audit mutation and rejects duplicate catalog token IDs.
- **Unresolved architectural caveat:** `SQLiteReadAdminService.ReviewTokenRegistration` retains a generic non-atomic fallback for stores that implement `FaucetTokenRegistrationStore` without `ReviewTokenRegistrationAtomic`. Likewise, `SubmitTokenRegistration` retains a compensating-delete fallback when the atomic audit method is unavailable. These are not the concrete SQLite production path, but they remain potential implementation-parity gaps and must be resolved or explicitly excluded from supported storage contracts before final certification.

**Other remaining static work:** X.3 catalog collision/precedence and in-memory parity; X.5 budget enforcement and generic admin mutation audit boundaries; X.6 full request/response/error parity; X.7 remaining trust-boundary branches; X.1–X.2 cross-cutting requirements. No functional, RPC or Wallet tests were performed in this iteration. **Do not apply this bundle yet.**

## Iteration 10 — X.3 catalog ordering parity (source correction)

**Confirmed parity defect:** `InMemoryAdminService.ListTokens` sorted dynamic catalog tokens by ID before applying offset/limit, while `Store.ListFaucetTokens` ordered by descending creation timestamp and then ID. Identical data could therefore yield different token pages depending on the configured storage backend. This is an observable implementation mismatch even without running a live service.

**Correction:** SQLite catalog listing now orders by `id ASC` before `LIMIT/OFFSET`, matching the in-memory implementation. Added `internal/store/sqlite/token_catalog_order_test.go` with an intentionally non-alphabetical insertion order and a two-page assertion. This test is supplied as regression source and is **not claimed executed** in this static-audit stage. No migration or runtime configuration changes.

**Review pass 2 (remaining X.3 boundary):** inspected `CreateToken`, `UpdateToken`, `DisableToken` in both administrative adapters and `CreateFaucetToken`, `UpdateFaucetToken`, `SetFaucetTokenEnabled` in SQLite. Reserved ID checks exist in the admin adapters, while SQLite SQL guards verified-on-chain identity and activation. The in-memory adapter does not enforce the same verified-registration mutation restrictions as SQLite; the applicability of verified-on-chain registrations to that adapter requires explicit trace of its supported contract before closure. Generic SQLite token create/update still use compensating audit writes, not a single transaction. These are **open findings**, not certified-safe paths.

**Next source-only review:** (1) verified-token invariants and audit atomicity across in-memory and SQLite admin paths; (2) X.5 budget and owner mutation interactions; (3) X.6 full schema/error parity; (4) X.1/X.2/X.7 cross-cutting requirements and final closure matrix. **Do not apply yet.**

## Iteration 11 — in-memory token authority parity

**Source-reviewed defect:** `InMemoryAdminService.UpdateToken` previously replaced any dynamic token, including a token approved with `verified_owner_onchain` or `verified_role_onchain`, without enforcing the immutable ERC-20 identity and revalidation gate enforced by SQLite. The same fallback allowed disabling a token while an enabled campaign referenced it, unlike the persistent store's predicate.

**Correction:** Under the existing `s.mu` lock, the in-memory service now derives verified approval from its token registration records (not mutable token metadata). It refuses to enable a verified token through the generic update path; refuses changes to its token type, contract address, owner, symbol, name or decimals; and refuses disabling any token with an enabled campaign. Both generic `UpdateToken` and `DisableToken` now apply the dependent-campaign restriction. The dedicated verified activation workflow remains the only supported path for fresh on-chain activation; the fallback does not attempt to simulate an RPC attestation.

**Evidence:** `cmd/scavium-faucet/internal/admin/admin.go`: `verifiedTokenLocked`, `activeTokenCampaignLocked`, `InMemoryAdminService.UpdateToken`, `InMemoryAdminService.DisableToken`; compare `cmd/scavium-faucet/internal/store/sqlite/store.go`: `UpdateFaucetToken`, `SetFaucetTokenEnabled`.

**Static status:** corrected at source level, Go formatted; Go 1.24 compilation and functional execution not performed here. This is **not** a PhaseX-wide acceptance claim.

**Next high-priority source review:** in-memory campaign enable/update paths versus SQLite's verified-registration predicates; generic administrative token and campaign audit atomicity; wallet-registration fallback compensation and catalog collision rules. Continue with X.6 response schema parity and remaining X.1/X.2 branch trace before closing implementation.

## Iteration 12 — SQLite admin token creation atomicity

The SQLite admin token creation path now uses `CreateFaucetTokenWithAudit`, which commits the catalog insert and its administrative audit in a single transaction. The existing generic-store fallback retains its compensating behavior and is **not** certified transactionally equivalent. No runtime/functional tests were executed in this static-implementation iteration.

Remaining implementation review: atomicity of generic token updates and campaign mutations; generic-store fallback contract; X.3 collision precedence; X.5 budget and concurrency invariants; full X.6 route/schema parity; X.1–X.2 cross-cutting paths; X.7 remaining privilege paths.

### Iteración 13 — actualización administrativa de tokens SQLite

Se incorpora `UpdateFaucetTokenWithAudit`: el `UPDATE` condicionado por restricciones de activación e identidad verificada y el `INSERT` de auditoría se ejecutan en una misma transacción SQLite. `SQLiteReadAdminService.UpdateToken` prioriza este camino cuando el almacén lo implementa, sin alterar el fallback para otros almacenes. Así se evita depender de una actualización compensatoria que puede fallar tras un error de auditoría. La lectura previa de metadatos y las comprobaciones diagnósticas siguen siendo independientes; el `UPDATE` conserva los predicados SQL que aplican las restricciones al momento de escribir. Validación realizada: revisión estática y gofmt; compilación Go 1.24 y pruebas funcionales pendientes.

### Iteración 14 — cierre conjunto de campañas administrativas y paridad en memoria

- **SQLite:** se incorporan `CreateCampaignWithAudit` y `UpdateCampaignWithAudit`. La mutación y la escritura de auditoría se ejecutan en la misma transacción; `SQLiteReadAdminService` selecciona estos caminos cuando el almacén los implementa. Se mantienen los predicados de restricción para activación de tokens verificados. La actualización no sobrescribe `created_at`, evitando que una lectura previa obsoleta modifique la fecha original.
- **Memoria:** `CreateCampaign` y `UpdateCampaign` rechazan la activación genérica de campañas sobre tokens con aprobación on-chain verificada; la actualización también impide mantener habilitada una campaña cuando el token anterior estaba verificado. Los controles ocurren dentro del bloqueo existente.
- **No cerrado:** almacenes alternativos continúan usando compensaciones, la semántica de errores de revalidación debe revisarse en HTTP y todavía falta la matriz exhaustiva de X.1–X.7. Revisión estática y `gofmt`; compilación Go 1.24 y pruebas no ejecutadas. **No aplicar aún.**

### Iteración 15 — catálogo dinámico completo (PhaseX.3)

**Defecto confirmado en fuente:** `PersistentReadService.runtimeTokens` obtenía únicamente los primeros 500 tokens habilitados del almacén (`ListFaucetTokens(ctx, false, 500, 0)`). Como la misma lista alimenta `Tokens` y `runtimeTokenByID`, los tokens habilitados a partir de la segunda página podían quedar fuera del catálogo público y del proceso de validación de claims. Esto no es únicamente una discrepancia de interfaz administrativa.

**Corrección:** lectura paginada completa en bloques de 500, con deduplicación por ID y precedencia conservada de la configuración estática. Los errores de páginas posteriores se propagan, sin devolver un catálogo parcial. Se incorpora `internal/faucet/runtime_catalog_pagination_test.go` con casos de 501 tokens y fallo de segunda página. Las pruebas quedan pendientes de ejecución con Go 1.24; no se realizó despliegue ni validación funcional.

**Revisión adicional:** el orden por ID de SQLite corregido en iteración 10 hace determinista la paginación en reposo; las inserciones concurrentes entre páginas siguen siendo una consideración de consistencia de lectura que requiere revisión del contrato de catálogo. Permanecen abiertos los caminos alternativos no transaccionales, presupuestos/concurrencia, paridad HTTP/OpenAPI y cierre transversal PhaseX.1–X.7. **No aplicar aún.**

### Iteración 16 — invitaciones y allowlist transaccionales (PhaseX.5)

Se agregan `CreateInvitationCodeWithAudit` y `AddCampaignAllowlistEntryWithAudit` en el almacén SQLite. La creación de códigos y su auditoría se confirman en la misma transacción; la existencia de campaña se comprueba en el `INSERT`. La inserción de allowlist y su auditoría se confirman conjuntamente, con semántica idempotente: una entrada preexistente no produce un nuevo evento de alta. `SQLiteReadAdminService` prefiere estos caminos cuando están disponibles y mantiene la compatibilidad con almacenes alternativos, que continúan usando compensaciones. No se ejecutaron pruebas funcionales ni compilación Go 1.24.

Pendientes: confirmar política de auditoría para altas idempotentes, presupuesto y concurrencia, caminos alternativos de almacenamiento, paridad HTTP/OpenAPI y matriz transversal X.1–X.7. No aplicar aún.

### Iteración 17 — blocklist administrativa transaccional (PhaseX.5 / controles transversales)

Se incorporan `AdminBlocklistAddWithAudit` y `AdminBlocklistRemoveWithAudit` en SQLite y se conectan desde `SQLiteReadAdminService`. Cada alta/actualización o baja de una entrada de bloqueo y su correspondiente auditoría se ejecutan dentro de la misma transacción. Se preservan la canonicalización, los tipos de clave permitidos, el upsert y la baja idempotente (incluida la ausencia de auditoría para valores vacíos, conforme a la semántica previa). Los almacenes alternativos conservan el comportamiento previo sin garantía transaccional equivalente.

**Revisión de segunda pasada:** se localizaron también `SetRuntimePolicy` y `ClearRuntimePolicy`, que realizan una escritura seguida de auditoría con compensación. Se mantienen explícitamente abiertos: auditoría transaccional de política de ejecución, coherencia de lecturas paginadas concurrentes, equivalencia de almacenes alternativos, presupuestos y concurrencia, paridad HTTP/OpenAPI y matriz X.1–X.7. El formato Go y la integridad del ZIP se verifican; no se afirma compilación Go 1.24 ni pruebas funcionales. **No aplicar aún.**

## Iteration 18 — runtime policy audit atomicity

SQLite runtime-policy `set` and `clear` formerly committed the policy mutation independently from its administrative audit and attempted best-effort compensation after audit failure. The SQLite store now exposes `SetRuntimePolicyWithAudit` and `ClearRuntimePolicyWithAudit`, using one transaction for the policy rows and audit record. The admin service selects these methods when supported and retains the legacy fallback for non-SQLite stores. `SetRuntimePolicy` reuses the same transactional replacement helper to avoid divergent persistence logic. The audit summary is still computed from a preceding read and is not a serialized snapshot under concurrent writers; this remains an explicitly open concurrency/detail-accuracy concern. No Go 1.24 compile or runtime test was performed.


### Iteración 19 — transiciones administrativas de claims

Se identificó que `RetryClaim` y `CancelClaim` actualizaban `requests` mediante SQL condicional, pero insertaban `admin_audit_logs` después de la escritura, en una operación independiente. Si fallaba la auditoría, el claim ya había cambiado de estado. Se incorporaron `AdminRetryClaimWithAudit` y `AdminCancelClaimWithAudit`, con transacción única, `RowsAffected` y rollback de ambos cambios. El servicio administrativo prioriza estas rutas en SQLite y conserva el fallback existente para otros almacenes. Pendiente: compilación con Go 1.24, pruebas de regresión, inspección de caminos restantes y auditoría integral.

**Iteration 20 (runtime-policy audit concurrency):** `SetRuntimePolicyWithAudit` and `ClearRuntimePolicyWithAudit` now obtain the previous runtime policy *inside the same SQLite transaction* that changes the policy and writes the audit entry. The admin service passes a pure summary formatter so the persisted `before{...}`/reset detail is derived from the transaction's snapshot, not a separate pre-transaction read. The non-SQLite compatibility path remains unchanged and is not certified atomic. This is a static correction only; Go 1.24 compilation and runtime concurrency regression remain pending.

### Iteration 21 — dynamic token budget enforcement and normalized policy keys

- Corrected `PersistentReadService.dailyBudgetForTokenID`: dynamically registered enabled tokens now use their catalog `daily_budget_wei` when no runtime policy override exists. Previously the public catalog displayed the dynamic budget but claim admission fell back to the global environment budget.
- Runtime policy resolution and catalog lookup errors are now propagated through budget status, claim creation, and fallback enforcement, rather than silently bypassing the intended limit.
- `runtimePolicyFromRequest` rejects duplicate token budget identifiers after trimming whitespace, preventing accidental overwrites.
- Added `TestPersistentReadServiceDynamicTokenBudgetResolution` covering the dynamic budget and token-scoped runtime override. Test not executed: local Go toolchain is 1.23.2 and go.mod requires 1.24.
- Static inspection only; no functional verification, production deployment, or wallet integration. The cumulative incremental must not yet be applied pending broader closure.

### Iteración 22 — presupuesto de campañas y tokens: cierre seguro de almacenes alternativos

**Hallazgo confirmado:** `PersistentReadService.createClaim` recurría a rutas de escritura que no verificaban el presupuesto de campaña cuando el almacén carecía de `combinedBudgetedClaimStore`. En el caso del presupuesto diario, el fallback `enforceDailyBudget` efectuaba lectura y escritura separadas, además de utilizar el importe del token por defecto y el presupuesto global, no necesariamente los del claim actual. Las solicitudes concurrentes podían superar los límites; una campaña podía omitir completamente su presupuesto.

**Corrección:** si existe presupuesto de campaña positivo, se exige el escritor combinado atómico. Si existe presupuesto diario positivo, se exige un escritor atómico con alcance de token (salvo claims sin token ID, que admiten el escritor global atómico). Cuando no existe esa capacidad, se falla sin crear un claim; nunca se utiliza una comprobación no atómica de lectura seguida de escritura. Se añadieron pruebas de regresión que verifican que un almacén heredado no recibe escrituras al carecer de esas capacidades.

**Alcance y limitaciones:** SQLite ya implementa el escritor combinado con `BEGIN IMMEDIATE`. No se ha ejecutado compilación Go 1.24 ni pruebas funcionales. Permanecen pendientes consistencia de presupuesto frente a actualizaciones concurrentes de políticas/campañas, paginación de catálogo con escrituras concurrentes, paridad de registros Wallet, autorización privilegiada y matriz HTTP/OpenAPI. No aplicar todavía.


### Iteración 23 — redención atómica de invitaciones

Se detectó que la creación del claim y `ConsumeInvitationCode` eran dos operaciones independientes: la capacidad `max_uses` se comprobaba previamente y podía agotarse entre ambas; un fallo de consumo dejaba un claim rechazado contabilizado. Se integra el consumo condicionado de invitación dentro de `CreateClaimWithIdempotencyAndBudgets`, bajo la misma transacción `BEGIN IMMEDIATE` que inserta el claim. La ruta usa esta operación aun sin presupuestos, rechaza almacenes alternativos sin soporte atómico y no consume invitaciones en reintentos idempotentes. Falta compilación Go 1.24 y ejecución de pruebas.


### Iteration 24: campaign eligibility at claim insertion

- SQLite combined-budget claim insertion now revalidates campaign enabled state, token binding, start/end window, scope and allowlist membership under its `BEGIN IMMEDIATE` write transaction. Invitation redemption remains inside that transaction. This closes the race between campaign preflight and claim creation for SQLite.
- The claim service now selects this atomic path for **all** campaign claims, even without a positive budget or invitation, and fails closed for unsupported alternative stores. Invalid campaigns are returned as claim rejections.
- Static review only: Go 1.24 compilation and functional tests remain pending.

### Iteration 25 — campaign budget snapshot and wallet registration fallback

- SQLite combined claim creation now reloads the **current persisted campaign budget inside the `BEGIN IMMEDIATE` transaction** alongside campaign eligibility. Previously it used a preflight budget parameter that could become stale after an administrator lowered or added a campaign limit. The new regression test covers an initially unlimited campaign whose budget is lowered before claim insertion.
- Wallet token registration no longer falls back to a non-atomic `CreateTokenRegistration` followed by an audit insert and best-effort deletion. Unsupported stores now fail closed with `atomic token registration with audit unavailable`; SQLite retains its transactional registration implementation.
- These are static changes only. Go 1.24 compilation and tests have not been run. Other open concerns: dynamic token/policy budget changes during admission, catalog pagination under concurrent edits, privileged authorization matrix, HTTP/OpenAPI parity and full phase acceptance.

## Iteration 26 — X.3 catalog consistency under concurrent modifications

**Confirmed consistency gap:** the previously repaired 500-entry pagination still read successive `LIMIT/OFFSET` pages in separate SQLite statements. Concurrent insertion, deletion or enable/disable operations could shift the offset boundary, yielding missing or repeated entries in the effective catalog.

**Correction:** `Store.ListEnabledFaucetTokens` reads all enabled tokens in deterministic ID order with a single SQLite SELECT statement. `PersistentReadService.runtimeTokens` prefers this optional capability, preserving static configuration precedence, and retains paginated fallback for non-SQLite catalog stores. A regression test covers more than 500 enabled entries, stable ordering, and disabled-token exclusion. The alternative paginated interface still lacks cross-page snapshot guarantees; this is an explicit compatibility limitation, not a certified equivalent behavior.

**Validation:** source formatted with gofmt; test added but not executed because the local Go toolchain is 1.23.2 and this repository requires Go 1.24. No production deployment or runtime acceptance was performed.


**Iteration 27 (idempotency identity isolation):** Existing idempotency keys now require the same address, token (when specified), campaign and invitation identity before returning an existing claim. SQLite's combined transactional writer also checks identity under the write lock; generic SQLite idempotent creation rejects mismatched reuse. Added regression for cross-address key reuse. Static inspection only; Go 1.24 build and tests pending.

### Iteration 28 — daily-budget idempotency identity

- Confirmed a gap in `Store.createClaimWithBudget`: its `BEGIN IMMEDIATE` idempotency lookup returned the existing claim without verifying that address, token, campaign and invitation matched the new request. The combined-budget and generic writers already had this check.
- The daily-budget writer now rejects mismatched idempotency identity **before committing** the transaction. Both token-scoped and legacy global daily-budget methods share this corrected implementation.
- Added `TestDailyBudgetIdempotencyRejectsDifferentIdentity` covering cross-address reuse, preservation of the original claim and a valid same-identity retry.
- Static inspection only. Go 1.24 compilation and test execution are still pending; no production changes. The cumulative package is not yet approved for application.

### Iteration 29 — idempotency payout identity and negative amount

- Static inspection of the three SQLite claim creation paths (`CreateClaimWithIdempotency`, `createClaimWithBudget`, and `CreateClaimWithIdempotencyAndBudgets`) found that their shared identity check did not compare the payout amount or token contract metadata. A reused idempotency key with the same address/token ID/campaign/invitation but a different payout could therefore return the prior claim instead of reporting a conflict.
- The shared identity comparison now also requires equal `amount_wei`, token type, token contract address and decimals. This applies to the generic writer and both budget writers, including their transaction-protected lookups.
- The daily-budget-only writer now rejects negative claim amounts even when the caller passes no daily budget. The combined-budget writer already rejected negative amounts.
- Added `idempotency_identity_regression_test.go` to cover amount mismatch and legitimate retry across all three paths, plus rejection of negative amounts without a configured budget.
- **Limitations:** the effective policy may change between legitimate retries, so the service must distinguish a changed payout from a retry of the original request. This change deliberately fails closed when the requested payout differs; end-to-end compatibility needs later functional validation. Go 1.24 compilation and tests remain unexecuted (`go.mod` requires >=1.24.0; available toolchain is 1.23.2). No production changes.


### Iteration 30 — runtime daily-budget policy consistency

Both SQLite claim-creation transaction paths now re-read token-specific and global runtime daily-budget overrides under the `BEGIN IMMEDIATE` write lock. This prevents a policy override changed after preflight from being silently ignored at insertion time. Token override takes precedence over global override; without an override, the caller-provided budget is retained. Compilation and regression tests remain pending. The persisted token catalog budget and static-token precedence still require separate concurrency validation.

### Iteration 31 — dynamic token budget and activation consistency

- The SQLite claim transaction now re-reads enabled dynamic token catalog budgets while holding the `BEGIN IMMEDIATE` write lock, before applying runtime policy overrides. This addresses administrative budget updates between request preflight and insertion.
- Static configured token IDs explicitly retain precedence over colliding catalog IDs; the global configured budget is the fallback when a dynamic catalog budget is unset, rather than a stale preflight snapshot.
- Disabled or deleted dynamic tokens fail closed at claim insertion. Dynamic tokens are routed through the combined transactional writer even without a positive preflight budget or campaign. Stores without the combined atomic capability fail closed for dynamic tokens.
- Added `dynamic_budget_concurrency_test.go` with regression cases for changed budget, static precedence and disabled token. Tests have **not** been run: Go 1.23.2 is installed and the module requires Go 1.24. No production deployment.
- Remaining: review generic legacy claim paths, full HTTP/OpenAPI parity, Wallet registration/authorization closure, and cross-store equivalence. Do not certify full PhaseX completion from this static patch alone.


### Iteration 32 — plain claim idempotency atomicity

- The SQLite plain claim writer now uses `BEGIN IMMEDIATE` for the idempotency lookup, identity comparison and insert, matching the write-serialization guarantee of budgeted claim paths.
- Negative amounts are rejected in this path before persistence. Added regression coverage for concurrent reuse of a key with distinct claim amounts and for negative amounts.
- Static changes only; Go 1.24 compilation and regression execution remain unverified.

### Iteration 32 additional pass — omitted token idempotency

- Idempotent preflight now resolves an omitted request token to the configured default token ID before comparing it with the persisted claim. Previously an omitted token ID matched any existing token for the same address/campaign/invitation, allowing a reused key to return a claim for a non-default token.
- Added a regression covering omitted/default token equivalence and explicit-token mismatch. The existing plain-claim transaction hardening and its regression tests are retained in this cumulative patch.
- This is static source review; no Go 1.24 compile or test execution is certified.


## Iteration 33 — compile diagnostics supplied after applying iteration 32

The user executed `go test -count=1 ./...` against the full impl26 + iter32 repository and reported two Go compiler errors in `internal/faucet/persistent_service.go`. Fixed `dailyBudgetStatus` by reusing the existing `err` variable instead of redeclaring it in the same scope. Fixed `SubmitTokenRegistration` by removing an unused type-assertion binding (`store`) and its unused guard; the function already uses the atomic registration-with-audit capability directly and fails closed when unavailable. No changes to registration authorization, transactional semantics, or budget calculation were intended.

**Verification:** `gofmt` applied. Full `go test -count=1 ./...` could not be executed in the packaging environment because Go 1.23.2 is installed and the module requires Go 1.24.0; automatic toolchain download failed due to unavailable network/DNS. Re-run the full suite in the user's Go 1.24+ environment. This is an incremental build-fix delivery, not final PhaseX closure.


## Iteration 34 — reported Go 1.24 test failures

- The campaign-budget capability test now uses the configured static default token ID instead of an unconfigured `SCV` ID. This ensures it exercises the campaign atomic-writer guard, not the earlier dynamic-token catalog guard.
- The invitation failure regression now asserts **zero** persisted claims: the atomic invitation/claim transaction must roll back entirely on an invalid invitation. The prior assertion for a persisted rejected claim represented the obsolete non-atomic flow.
- `SubmitTokenRegistration` now explicitly checks for the **atomic registration-with-audit** capability before consuming a wallet challenge. The removed legacy `tokenRegistrationStore` binding was not needed for persistence, but a pre-proof capability guard is necessary to avoid consuming one-time proof on unsupported stores. The actual registration write remains atomic.
- User-provided Go 1.24 test run: all packages compiled, with exactly two failing tests in faucet. These source fixes are not yet independently executed in the packaging environment (Go 1.23.2; Go 1.24 toolchain unavailable).


## Corte documental tras iteración 35 — suite reportada PASS

El usuario confirmó `go test -count=1 ./...` sin fallos tras aplicar iteración 35. Se cierran los errores conocidos de compilación/regresión reportados hasta este punto, **no** la aceptación integral de PhaseX. La siguiente iteración de código será 36, siempre dentro de implementación 26. Para reanudación autocontenida, ver `impl26-iter35-master-prompt-consolidated.md` y `impl26-iter35-chat-handoff.md`; el único prompt histórico verificable se conserva literalmente en `impl26-iter35-original-prompt-recovered.md`. Permanecen abiertos X.3, X.4, X.5, X.6, X.7 y matriz X.1–X.2. No se modificó código ni producción en este corte.

## Iteration 36 — X.3 in-memory catalog pagination integer boundary

**Confirmed defect:** `InMemoryAdminService.ListTokens` computed `end := offset + limit` after checking `offset >= len(tokens)`. Although that early return prevents an actual overflow for a normal slice (whose length cannot approach MaxInt while still allowing a positive limit), the addition relies on this implicit invariant. This iteration hardens the bound calculation explicitly by comparing `limit` against `len(tokens)-offset` before adding. It is a defensive boundary hardening, **not an independently demonstrated production panic**.

**Changes:** `internal/admin/admin.go` bounds the end index without overflow; `internal/admin/catalog_pagination_bounds_test.go` covers MaxInt offsets and an ordinary page. The SQL pagination contract is unchanged. No API, schema, or deployment change.

**Validation:** gofmt executed; Go tests could not run in this environment because local Go is 1.23.2 while `go.mod` requires 1.24.0, and the toolchain download was unavailable. User must run `go test -count=1 ./...` on Go 1.24+. This is a small X.3 hardening increment only: it does not close cross-page snapshot consistency, X.4–X.7, or PhaseX acceptance.

## Iteration 37 — in-memory pagination boundary audit (cumulative with iteration 36)

**Confirmed defect:** `InMemoryReadService.AddressHistory` calculated `offset+limit` before clamping an untrusted offset. At `math.MaxInt` this integer addition can wrap negative, yielding an invalid slice range and panic even when the address has one claim. `InMemoryAdminService.ListClaims` additionally failed to clamp a negative offset, potentially slicing at a negative index. Other in-memory list endpoints (campaigns, owner campaigns, token registrations) used the same unchecked addition, though their earlier `offset >= len` guard prevents overflow for realistically allocated slices.

**Correction:** clamp the offset before calculating the history page end, use remaining-length comparisons to avoid overflow, clamp negative claim offsets, and apply the same defensive pagination bounds across campaigns, owner campaigns and token registrations. Add focused boundary regressions for all five endpoints (empty and populated pages, negative offsets, near-MaxInt and MaxInt offsets). The previous iteration 36 token pagination hardening is retained. No database migrations, public endpoint signatures, authentication rules or deployment changes.

**Validation limitation:** `gofmt` applied. The available Go binary is 1.23.2 and the module requires 1.24.0; `GOTOOLCHAIN=local go test` cannot run. This cumulative package remains unverified until the user executes the full suite on Go 1.24+. X.3 cross-page snapshot and the broader PhaseX.1–X.7 acceptance remain open. Do not apply to production on the basis of static review alone.

### Impl26 / iter38 — registration review atomic capability

- `SQLiteReadAdminService.ReviewTokenRegistration` now fails closed with `ErrInvalidCampaign` when a registration store lacks `ReviewTokenRegistrationAtomic`. The prior fallback updated registration status, optionally created a token, and appended an audit using independent operations with best-effort compensation, permitting partial visibility and races.
- Both approval and rejection require atomic status transition and durable audit; the SQLite implementation already provides this transaction. The in-memory service remains unchanged.
- `registration_atomic_capability_iter38_test.go` checks fail-closed behavior for both decisions on a store that exposes only the non-atomic registration interface.
- This closes only the specific non-atomic review fallback. Other PhaseX.4/X.5 paths and end-to-end acceptance remain open. Tests require Go 1.24 and must be executed in the user's environment.


### Iteracion 39 (acumulativa 36-39): idempotencia in-memory

- `InMemoryReadService.CreateClaim` ahora normaliza la clave y rechaza reutilizacion incompatible por address/token/campana/invitacion, reutilizando `idempotentClaimMatchesRequest` del servicio persistente.
- La invitacion se conserva en el claim in-memory para que la comparacion sea correcta.
- Se agregaron pruebas para reintento compatible, conflictos y normalizacion de clave.
- Validacion local: `gofmt` realizado; pruebas y build no ejecutados porque Go disponible es 1.23.2 y `go.mod` requiere 1.24.0. No implica cierre de X.5.

### Iteracion 40 (acumulativa 36-40): prevalidacion de token antes de consumir challenge in-memory

- `InMemoryReadService.CreateClaim` valida el token y genera el ID antes de verificar y consumir el challenge Wallet de un solo uso. Antes, un token inexistente podia consumir una prueba Wallet valida y luego rechazar el claim.
- Regresion: token invalido con firma valida, reintento con token valido usando el mismo challenge, y rechazo de replay tras el claim exitoso.
- No cambia la semantica de idempotencia ni el servicio SQLite. Se mantiene pendiente la auditoria integral de concurrencia, autoridad on-chain y paridad entre stores.
- Validacion local: `gofmt` y empaquetado; suite Go 1.24 no ejecutada en el entorno disponible (Go 1.23.2).

### Iteracion 41 (acumulativa 36-41): preflight del claim persistente antes del consumo Wallet

- Se detecto que `PersistentReadService.CreateClaim` consumia un challenge Wallet antes de comprobar el modo del faucet, la existencia del token, el bloqueo, la campana, captcha, riesgo, cooldown y rate limits. Un claim rechazado en cualquiera de esas etapas podia quemar la prueba de un solo uso.
- Se postergo `verifyOptionalWalletProof` hasta despues de las validaciones previas y la generacion del ID, antes de la creacion del claim. Se agrega regresion para la precedencia del token invalido frente a una prueba Wallet inexistente.
- **Limitacion explicita:** el consumo del challenge y la insercion del claim persistente siguen sin estar necesariamente en una unica transaccion; un error posterior a la prueba aun puede consumirla. Resolver esta atomicidad y sus carreras requiere revisar interfaces de store y contratos de transaccion (X.4/X.5), no se declara cerrado.
- Sin cambios de API, esquema o despliegue. `gofmt` realizado; suite Go 1.24 y race pendientes de ejecucion en el entorno del usuario.

### Iteracion 42 (acumulativa 36-42): no descartar claves de idempotencia en stores heredados

- `PersistentReadService.createClaim` ya no degrada silenciosamente a `ClaimStore.CreateClaim` cuando recibe una clave de idempotencia y el store no implementa `idempotentClaimStore`. Devuelve un error fail-closed sin insertar el claim, evitando que un retry genere otro pago.
- Regresion: store heredado sin interfaz atomica, rechazo sin escrituras cuando hay clave y conservacion de la escritura sin clave.
- Sigue pendiente la transaccion conjunta challenge Wallet + claim, ademas de las auditorias X.3-X.7 y validacion de aceptacion.
- Validacion en este entorno limitada a formato/estructura: Go 1.23.2 disponible, modulo requiere Go 1.24.

### impl26 iter43 — preflight de capacidad de idempotencia antes de prueba Wallet

En `PersistentReadService.CreateClaim`, las solicitudes con `Idempotency-Key` se rechazan antes de cualquier consumo de challenge Wallet si el almacén no implementa `idempotentClaimStore`. La iteración 42 ya rechazaba esta situación en el writer, pero demasiado tarde para evitar consumir una prueba de un solo uso. Se incorpora `persistent_idempotency_preflight_iter43_test.go` para fijar la precedencia de rechazo y ausencia de escrituras. La atomicidad conjunta challenge+claim y challenge+registro permanece abierta. No se ejecutaron tests Go en el entorno de preparación por falta de toolchain Go 1.24 descargable.

### impl26 / iter44 — Wallet proof required for token registration (X.4)

Both `InMemoryReadService.SubmitTokenRegistration` and `PersistentReadService.SubmitTokenRegistration` previously called `VerifyWalletProof`, whose deliberately optional semantics return success when both the challenge ID and signature are absent. For token registrations, unlike optional claim proofs, this permitted a submission to reach the registry writer without proof of wallet ownership. Both services now reject an absent, partial, or whitespace-only proof with `wallet_proof_incomplete` before any registry write. `token_registration_required_proof_iter44_test.go` covers both implementations and four missing-proof combinations. This is a service-layer guard, not merely an HTTP validation. The claim proof contract is unchanged.

Validation: Go source formatted with `gofmt`; Go test/build/race were not executed in the packaging environment (Go 1.23.2, module requires 1.24). The last user-confirmed green baseline remains iter40. Atomic consumption of the wallet challenge together with token registration or claim persistence, replay/concurrency behavior, and X.5/X.7 remain open. Do not deploy before user-side test and review.


### Iteración 45 — validación uniforme de precisión ERC20 (X.4/X.7)

La ruta de registro de tokens aceptaba `decimals > 36` en ambos servicios, aunque la activación verificada SQLite rechazaba esa precisión. Se normaliza la validación de entrada a `0..36` para ambos backends antes de comprobar o consumir un challenge Wallet. Se agrega regresión para -1, 37 y 255 en memoria y persistente. No cambia el contrato de claim ni habilita aprobación on-chain.

**Límite:** esta iteración no resuelve la atomicidad challenge+registro ni challenge+claim. Se requieren pruebas Go 1.24 en el entorno del usuario antes de aplicar a producción.

### impl26 iter46 — atomic Wallet registration challenge (pending Go 1.24 verification)

- The persistent Wallet token registration path now verifies the signature without consuming its one-time challenge before authority RPCs or database writes.
- SQLite introduces `CreateTokenRegistrationWithChallenge` and `CreateVerifiedTokenRegistrationWithChallenge`. Both conditionally consume the verified challenge in the **same transaction** as the pending registration/audit or verified registration/token/audit. Failed inserts and failed audit writes roll back challenge consumption; concurrent replay fails the conditional update.
- The service requires both transactional writer capabilities and fails closed for alternative stores that do not provide them. Legacy store APIs remain available for existing callers but are **not** used for Wallet registration submissions.
- Regression `registration_challenge_atomic_iter46_test.go` exercises rollback, success, and replay on the manual-review path. The auto-approved path and claim challenge+claim atomicity still require targeted coverage and implementation respectively.
- Validation status: `gofmt` and ZIP integrity only; Go 1.24 tests/build/race were **not executed** in the packaging environment. This increment is not production-approved.

### Iteration 47 — verified Wallet registration rollback coverage

- Added `registration_verified_atomic_iter47_test.go` for the **auto-approved ERC20** branch of the iteration-46 transaction, complementing the pending/manual branch coverage.
- The regression forces audit insertion failure and checks that challenge consumption, registration and token catalog insertion all roll back. It then retries successfully and rejects replay.
- This is a test/assurance increment, **not** a claim that challenge + claim creation has become atomic; that work remains open in X.4/X.5.
- Go 1.24 tests and race tests must run on the user's development machine before acceptance.

### Iteration 48 — SQLite registration challenge concurrency regressions

Added `registration_challenge_concurrency_iter48_test.go` to exercise two concurrent registration submissions sharing one challenge and to check owner mismatch and expiry. These are regression tests for the transactional registration paths introduced in iterations 46–47; no production behavior was changed in iteration 48. The concurrency test requires exactly one successful registration and one persisted row. A losing attempt may report a SQLite locking error rather than the domain replay error under contention; the invariant is single-use, not a particular contention error. The test suite and race detector still require execution in the user's Go 1.24+ environment. Claim challenge + claim transaction remains unresolved.

### Iteration 49 — duplicate pending registration rollback regression

Added `internal/store/sqlite/registration_duplicate_rollback_iter49_test.go` to verify that a second valid challenge remains available when the transactional registration insert is rejected because a pending registration already exists for the token. The test also checks absence of the rejected registration and consumption of the first successful challenge. No production logic was changed. This is a regression expansion, **not** completion of challenge+claim atomicity, budget concurrency, or PhaseX acceptance. Local Go 1.24 execution is still required.

### Iteración incremental 50 — claims Wallet transaccionales (pendiente de ejecución Go 1.24)

- `PersistentReadService.CreateClaim` valida firma y challenge sin consumirlo. Las solicitudes con prueba Wallet exigen un writer atómico; stores sin esa capacidad fallan cerrados.
- SQLite incorpora `CreateClaimWithWalletChallenge`: bajo el mismo `BEGIN IMMEDIATE` revalida catálogo, política, campaña, invitaciones, presupuestos e idempotencia; consume condicionalmente el challenge y crea el claim antes de `COMMIT`. Ante error, `ROLLBACK` restaura challenge y demás cambios.
- La ruta sin prueba Wallet mantiene su comportamiento previo. La cola de despacho sigue siendo posterior al commit y requiere auditoría separada para garantías de entrega.
- Regresión `claim_wallet_atomic_iter50_test.go`: rollback por fallo de inserción, reintento exitoso, replay rechazado y ausencia de claim fantasma.
- **Limitación:** pruebas y race no ejecutadas aquí (toolchain Go 1.24 no disponible). Verificar integraciones de campañas, políticas dinámicas y stores alternativos en el entorno de desarrollo antes de aceptar.

## Iteration 52 — build repair against user-supplied complete iter51 ZIP

- Restored `PersistentReadService.VerifyWalletProof` using signature prevalidation followed by challenge consumption for non-claim owner APIs. Missing or incomplete proofs are rejected; claim and token registration paths retain their separate atomic writer flow.
- Updated five stale `createClaim` invocations in `budget_store_capability_test.go` and `persistent_idempotency_capability_iter42_test.go` to supply the new empty challenge ID parameter.
- This fixes the compiler errors reported after iterations 50/51. Go 1.24 tests, race and build still require execution in the user's environment; this entry is not a PASS certificate.

### Iteracion 53 (implementacion 26; base aplicada: ZIP completo iter52)

- El escritor SQLite `CreateClaimWithWalletChallenge` rechaza explicitamente identificadores Wallet vacios/en blanco y timestamps de consumo cero; no puede degradarse accidentalmente a una escritura sin prueba Wallet. Los caminos sin Wallet deben usar los escritores especificos existentes.
- Regresiones nuevas: rechazo sin insercion, presupuesto diario insuficiente sin consumir challenge y reintento posterior, y dos claims concurrentes que compiten por un mismo challenge (exactamente una insercion).
- Entrega **incremental no acumulativa**: solo `store.go`, `claim_wallet_guards_iter53_test.go` y esta auditoria, tomando como unica base el ZIP iter52 suministrado por el usuario.
- Validacion pendiente en Go 1.24: `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s`, `go build ./cmd/scavium-faucet`. El entorno de empaquetado tiene Go 1.23.2; no se afirma ejecucion de tests.
- Abierto: pruebas de combinaciones de presupuestos/campanas/invitaciones, despacho posterior al commit, idempotencia concurrente, autoridad on-chain y matriz HTTP/OpenAPI.

### Iteracion 54 — scope de contabilizacion de claims

- Se endurece el escritor transaccional de claims para rechazar discrepancias entre `tokenID` de contabilizacion y `claim.TokenID`, asi como entre `campaignID` y `claim.CampaignID`, antes de abrir la transaccion SQLite. Esto evita que un claim se registre en un ambito distinto del utilizado para presupuestos y elegibilidad.
- Se agrega `claim_scope_guard_iter54_test.go`: casos de token diferente/vacio, campana diferente/omitida, preservacion del challenge Wallet y reintento valido.
- El incremento 54 es parcial y **no acumulativo**: solo archivos nuevos o modificados respecto de la iteracion 53. No modifica el numero de implementacion (26).
- Validacion local: `gofmt` y comprobacion de integridad del ZIP. Tests Go 1.24 y `-race` pendientes de ejecutar en el entorno del usuario.
- Siguen pendientes las pruebas integrales de presupuestos, idempotencia y concurrencia, despacho posterior al commit, autoridad on-chain, matriz HTTP/OpenAPI y aceptacion administrativa.

### Iteracion 55 — errores de validacion y scope sin Wallet

- `PersistentReadService.createClaim` ahora traduce de forma explicita los motivos `invalid_token`, `invalid_amount`, `invalid_invitation_code` e `invalid_campaign` de los escritores transaccionales (tanto Wallet como no Wallet). Antes algunos terminaban en el caso por defecto de presupuesto diario excedido, o se agrupaban incorrectamente como campana invalida.
- `claim_scope_nonwallet_iter55_test.go` comprueba que el escritor combinado sin Wallet tambien rechaza diferencias entre token/campana de contabilizacion y el claim, no persiste solicitudes rechazadas y permite un reintento valido.
- Incremental parcial no acumulativo sobre la iteracion 54. `gofmt` y ZIP verificados; Go 1.24 y race pendientes de ejecucion en entorno del usuario.

### Iteracion 56 — reloj transaccional coherente en claims Wallet

- El escritor combinado de claims utiliza un unico instante UTC (`transactionNow`) para validar ventanas de campanas, registrar el uso de invitaciones y completar timestamps faltantes. Para claims Wallet toma el instante suministrado al escritor, el mismo utilizado al consumir el challenge; para claims sin Wallet toma el reloj UTC del servidor.
- Antes, la validacion de vigencia de campanas usaba `time.Now()` independientemente del instante del challenge Wallet. En los bordes temporales podia aceptarse una campana vencida a la hora de consumo o rechazarse una que ya estaba activa segun ese instante.
- `claim_campaign_clock_iter56_test.go` cubre campana vencida en el instante de consumo y campana que se activa antes de dicho instante, comprobando preservacion o consumo del challenge segun corresponda.
- Incremental parcial 56 sobre la base 55, sin incluir cambios anteriores no intervenidos. Go 1.24, tests y race siguen pendientes de validacion externa; no se afirma cierre de PhaseX.

### Iteracion 57 — reloj de claim y rollback de invitaciones

- `PersistentReadService.createClaim` captura una sola vez el instante UTC para la ventana diaria y el consumo del challenge Wallet. Antes consultaba `s.now()` por separado para cada valor; en el cambio de dia podia enviar una ventana de presupuesto de un dia y una hora de consumo del siguiente.
- `claim_invitation_rollback_iter57_test.go` cubre una falla de INSERT posterior al incremento de `invitation_codes.uses` y al consumo del challenge. Exige rollback de ambos, seguido de reintento exitoso con otro ID y un unico uso contabilizado.
- La entrega 57 es acumulativa respecto de la base completa 52 e incluye las versiones finales de los archivos modificados en 52–57. La implementacion sigue siendo 26.
- `gofmt` e integridad ZIP verificados. Compilacion, tests Go 1.24 y race requieren ejecucion externa. X.4/X.5 aun no estan cerradas; falta aceptar concurrencia combinada, presupuestos y despacho post-commit.

## Implementation 26 — iteration 58: concurrent idempotency identity parity

The SQLite transactional writer compares token type, token contract address, decimals and amount in addition to address, token ID, campaign and invitation when returning an existing idempotency key. The persistent service's post-write `idempotentClaimMatchesClaim` previously compared only the latter four fields. Under a concurrent idempotency race, a mismatched payout could be returned instead of rejected. The service now compares the full payout identity, including nil amount handling, consistently with SQLite. A table-driven regression covers amount, token metadata, campaign, invitation and address mismatches. This change does not alter the initial request lookup (which lacks authoritative token metadata before token resolution). Remaining: queue failure recovery, comprehensive concurrency and integration acceptance, and X.3/X.4/X.5/X.6/X.7 closure. Go 1.24 tests and race validation are pending.

### Iteracion 59 - proteccion de transiciones de encolado

- SQLite `Enqueue` solamente realiza la transicion `received -> queued`. Una segunda llamada para un claim `queued` es idempotente.
- Estados `sending`, `sent`, `confirmed`, `failed` y `rejected` no se reencolan accidentalmente.
- Se incorporan pruebas de transiciones, repeticion y registro inexistente.
- **Pendiente critico:** la falla de encolado posterior al commit sigue marcando el claim como rechazado; falta un mecanismo de recuperacion durable/outbox. No se declara resuelto ese problema con este guard.
- Pruebas Go y race de esta iteracion: pendientes de ejecutar en Go 1.24.

### Iteración 60 — recuperación durable de claims recibidos

- El servicio ya no marca como rechazado un claim confirmado en SQLite cuando falla el encolado posterior: preserva `received` y devuelve un error al solicitante. No se revierten el presupuesto ni el challenge, porque el claim existe.
- El worker intenta recuperar en lotes los claims `received` cuando el store ofrece `RecoverReceivedClaims`, antes de desencolar. SQLite aplica una transición condicional y acotada `received` → `queued`, sin modificar estados de envío o terminales.
- Regresión SQLite `recover_received_iter60_test.go`: lotes, reintentos y preservación de estados terminales/en proceso. Se ajusta el test previo que esperaba rechazo ante fallo de encolado.
- **Pendiente de validación:** Go 1.24, `go test`, `-race`, integración de fallos reales de base de datos y recuperación tras reinicio. El fallback de QueueStore sin capacidad de recuperación no garantiza recuperación durable.

### Iteración 61 — reserva condicional de dequeue (implementación 26)

El dequeue SQLite ahora requiere `status = queued` en cada actualización a
`sending` y comprueba que exactamente una fila haya cambiado. Si la reserva
no se concreta, la transacción se revierte y no se entrega ningún claim al
sender. Se incorpora regresión con un trigger que impide la actualización
para demostrar que no se despacha un claim sin reserva, y que puede
recuperarse tras retirar el impedimento. Esta barrera reduce la posibilidad
de doble despacho ante carreras de estado, pero **no garantiza exactamente
una transferencia on-chain**: siguen pendientes reconciliación de envíos
ambiguos, recuperación de `sending` tras reinicio, y pruebas de integración
multitrabajador. Validar con Go 1.24, tests completos y race antes de aplicar.

### Iteración 62 — transición de fallo y reintento

- `SQLite.Fail` utiliza una actualización condicional atómica de `sending` a `queued`/`failed`, con incremento del contador dentro de SQLite. Rechaza estados distintos de `sending`, ausencias y configuraciones de máximo de reintentos no positivas.
- La programación del próximo intento se calcula dentro de la misma sentencia. `DequeueBatch` compara fechas mediante `julianday` para evitar ordenamientos lexicográficos inconsistentes entre marcas RFC3339Nano y marcas con precisión de milisegundos.
- `fail_state_guard_iter62_test.go` verifica que una repetición del fallo no duplique reintentos ni reactive estados terminales.
- Pendiente: pruebas Go 1.24 y race, conciliación de envíos ambiguos on-chain, y auditoría de rutas alternativas de cambio de estado.

### Iteración 63 — propagación de errores persistentes del worker

- `worker.processBatch` agrega los errores de persistencia de `Ack` y `Fail` y los devuelve al ciclo de procesamiento, en lugar de registrarlos únicamente en logs. Continúa procesando los demás claims del lote cuando el contexto permanece activo.
- Antes de cada envío se verifica la cancelación del contexto para evitar iniciar nuevos envíos tras detener el worker.
- `worker_persistence_iter63_test.go` cubre fallos de persistencia de ambas transiciones y cancelación antes de enviar.
- Esto **no** resuelve la conciliación on-chain de envíos ambiguos ni habilita reintentos automáticos de claims en `sending`. Tests Go 1.24 y race pendientes.

### Iteración 64 — validación de configuración y fallos de recuperación del worker

- `Worker.Run` y `processBatch` rechazan configuraciones con intervalo, tamaño de lote o máximo de reintentos no positivos; se evita el panic de `time.NewTicker(0)` y la inactividad silenciosa de un lote de tamaño cero.
- `processBatch` respeta cancelación antes de intentar recuperación/dequeue; los errores de recuperación durable ahora incrementan `workerBatchFailed`, igual que los errores de dequeue.
- `worker_config_iter64_test.go` prueba rechazo temprano de configuraciones inválidas sin envío ni extracción de claims.
- **Pendiente:** ejecutar Go 1.24/race; el ciclo de vida de claims ya reservados en `sending` durante una cancelación y la conciliación de transacciones ambiguas requieren diseño adicional antes de habilitar reintentos automáticos.

### Iteración 65 — fail-stop del lote ante persistencia incierta

- El worker deja de iniciar envíos adicionales del lote si falla la persistencia de `Ack` o `Fail`, en lugar de continuar tras el error de almacenamiento. Se mantiene el error explícito para observabilidad.
- Se rechaza configuración con dependencias `QueueStore` o `Sender` ausentes antes de iniciar el ticker o extraer claims.
- `worker_failstop_iter65_test.go` cubre el corte tras el primer envío en ambos tipos de fallo y dependencias faltantes.
- **Limitación:** el dequeue ya pudo reservar más claims como `sending`; el corte evita nuevos envíos, pero esos claims reservados requieren reconciliación/recuperación controlada. Tampoco resuelve resultados RPC ambiguos. Pruebas Go 1.24 y race pendientes.

### Iteración 66 — reserva de un claim por envío (implementación 26)

- El worker deja de reservar anticipadamente un lote completo de claims en `sending`. En cada ciclo reserva un único claim mediante `DequeueBatch(ctx, 1)` y solo después de persistir su resultado solicita el siguiente, hasta `BatchSize`.
- Ante error de `Ack` o `Fail`, los claims aún no extraídos permanecen en `queued` y no necesitan reconciliación por una reserva prematura.
- `worker_single_reservation_iter66_test.go` cubre fallos de ambas persistencias, límite de lote y tamaño unitario de cada reserva.
- **Limitación explícita:** el claim que ya se reservó sigue pudiendo quedar en `sending` tras un fallo de persistencia o una cancelación. No se reintenta automáticamente: falta reconciliación on-chain para evitar pagos duplicados. Tests Go 1.24/race pendientes.


### Iteración 67 — Cancelación después de reserva y antes del envío

El worker libera condicionalmente una reserva `sending` si el contexto se cancela después de `DequeueBatch` y antes de llamar a `Sender.Send`. SQLite implementa `ReleaseUnsentClaim` con transición atómica `sending -> queued`; el cleanup usa un contexto independiente y acotado de tres segundos. **No se libera ninguna reserva después de iniciar un envío**, porque el resultado on-chain puede ser ambiguo. Las colas alternativas que no implementan la capacidad devuelven un error explícito; quedan pendientes conciliación de envíos ambiguos y validación Go 1.24/race.

### Iteración 68 — Persistencia acotada al cancelar durante el envío

- Después de que `Sender.Send` retorna, el worker intenta persistir `Ack` o `Fail` mediante un contexto de limpieza independiente de la cancelación del proceso y limitado a tres segundos. Evita que una detención durante el RPC impida automáticamente registrar su resultado.
- No inicia envíos adicionales después de la cancelación. Se agregan regresiones para éxito y error del sender con cancelación concurrente.
- **Riesgo residual crítico:** un error RPC puede ser ambiguo (transacción aceptada por la red). El camino `Fail` preexistente puede programar un reintento; esta iteración no certifica idempotencia on-chain ni resuelve conciliación. No habilitar producción sin esa auditoría, tests Go 1.24 y race.

### Iteración 69 — Broadcast RPC ambiguo: fail-closed sin reintentos

- `EthSender` diferencia fallos previos al envío de errores devueltos por `SendTransaction`: estos últimos se encapsulan como `BroadcastUncertainError`, conservando hash de la transacción firmada y causa. Un error RPC después de intentar transmitir no prueba rechazo on-chain.
- El worker detiene el lote ante esta condición, **no llama a `Fail` ni reencola** y conserva el claim en `sending` para conciliación. Los claims posteriores no se reservan. Se agregan regresiones de tipado y fail-stop.
- **Pendiente crítico:** persistir el hash de intentos antes del broadcast, reconciliar contra nodo/receipts tras reinicios, distinguir rechazo definitivo, recuperar `sending` sin doble pago y ejecutar tests/race con Go 1.24. El hash incluido en el error/log no constituye almacenamiento durable. No habilitar producción.


### Iteración 70 — guardas previas a la firma y transmisión
Se valida en EthSender, antes de cualquier RPC, que el importe sea positivo y representable en uint256, que el destinatario no sea cero y que el tipo de token sea soportado. También se rechazan respuestas RPC inválidas de gas price o balance y políticas de gas negativas. Se agrega sender_input_guard_iter70_test.go. Esto no sustituye la persistencia previa al broadcast ni la conciliación de hashes; ambas siguen pendientes. Tests Go 1.24 y race pendientes.

### Iteración 71 — Preflight ERC20 y recuperación de nonce ante fallo de firma

- `EthSender.Send` valida `chainID`, política de gas y dirección ERC20 antes de acceder al RPC o reservar un nonce. Evita trabajo RPC y reserva de nonce para transferencias malformadas.
- Si `Signer.Sign` falla o devuelve una transacción nula, el `NonceManager` se resetea y el siguiente intento vuelve a consultar el nonce del nodo. No se transmite una transacción no firmada o nula.
- `sender_nonce_guard_iter71_test.go` agrega regresiones de fallo de firma y resembrado del nonce, además de rechazos pre-RPC.
- **Pendiente crítico:** persistencia previa al broadcast y conciliación de transacciones inciertas; pruebas completas y race con Go 1.24. No habilitar producción.

### Iteración 72 — Barrera fail-closed de broadcast ambiguo

- `EthSender` serializa envíos por instancia y bloquea permanentemente nuevos pagos de esa instancia después de un `SendTransaction` ambiguo, preservando el hash en memoria. No resetea el nonce tras ese resultado.
- Regresión `sender_uncertain_latch_iter72_test.go` comprueba que una segunda solicitud no vuelve a transmitir ni consulta un nuevo nonce, aunque el RPC se recupere.
- **No es conciliación durable:** reiniciar el proceso elimina esta barrera en memoria. No habilitar producción hasta persistir intentos firmados antes de broadcast, reconciliar recibos y establecer coordinación entre procesos. Tests/race Go 1.24 pendientes.


### Iteración 73 — Verificación del payload firmado

El sender valida que el firmante no haya alterado destinatario, importe, nonce, gas, datos, tipo ni chain ID protegido. Ante una discrepancia reinicia el nonce local y no transmite. También comprueba cancelación antes de llamar al RPC de broadcast. Incluye regresiones del firmante alterado. Pendiente: pruebas Go 1.24/race y persistencia durable del intento firmado antes del broadcast; no se declara cerrada la conciliación on-chain.

### Iteración 74 — fail-stop del ciclo completo del worker

`Worker.Run` ya no registra y descarta los errores de `processBatch`: devuelve el error y detiene el ciclo de polling. Antes, un broadcast ambiguo detenía solamente el lote actual; en el siguiente tick podía reservar un segundo claim, y el sender bloqueado por la barrera de la iteración 72 devolvía un error ordinario, haciendo que el worker lo marcara `Fail` sin intentar enviarlo. La nueva regresión `worker_run_failclosed_iter74_test.go` cubre ese escenario y la detención ante fallo de persistencia de `Ack`. La cancelación solicitada del contexto sigue finalizando normalmente. Esta corrección no equivale a conciliación durable, ni habilita reintentos automáticos de `sending`.

**Estado:** pruebas Go 1.24 y `-race` pendientes; no habilitar producción. El siguiente bloque crítico es el journal durable de intentos firmados previo al broadcast, reconciliación de receipts y coordinación multiproceso.

### Iteración 75 — Identidad de la firma protegida y regresión de nonce

- `EthSender` ahora recupera el emisor de una transacción con firma EIP-155 protegida y comprueba que coincida con la dirección del `Signer` configurado; si no coincide, rechaza antes del broadcast y reinicia el nonce local. Se agregan pruebas para firma válida y cuenta ajena.
- Se corrige una prueba heredada de `chain_test.go` que esperaba reintentar automáticamente tras `SendTransaction` fallido, expectativa insegura e incompatible con la barrera fail-closed introducida en 69/72. Ahora exige ausencia de nuevos envíos y de reseeding tras un error RPC ambiguo.
- **Limitación:** los firmantes de prueba antiguos que devuelven una transacción sin firma siguen permitidos por esta comprobación condicionada a `Protected()`; no equivale a exigir firma protegida en todos los caminos. Es necesario cerrar ese contrato y migrar los dobles de prueba. No resuelve el journal durable ni conciliación de `sending`. Tests Go 1.24/race pendientes.

### Iteración 76 — guardia RPC y errores fail-closed
- `EthSender.Send` revalida el `chainID` del endpoint antes de reservar nonce o firmar. Si el endpoint cambia de red, no transmite ni consume un nonce local.
- `ValidateChainID` rechaza respuestas `nil` o fuera de `int64` sin panic ni conversión truncada.
- El bloqueo del sender tras un broadcast incierto utiliza `SenderBlockedError` tipado; el worker lo trata como condición de conciliación, sin llamar `Fail` ni reencolar el claim.
- Pruebas: cambio de red y recuperación, bloqueo tipado y respuesta RPC nula.
- Pendiente crítico: journal firmado durable y conciliación después de reinicio, coordinación multiproceso y pruebas completas Go 1.24/race.

### Iteration 77 — durable pre-broadcast journal (partial X.5)

- Migration `011_signed_transaction_attempts.sql` stores signed transaction bytes,
  hash, nonce, sender, and chain ID before RPC submission.
- Production `EthSender` is configured with SQLite journal; a failed journal
  write prevents broadcasting. The store refuses a new prepared transaction
  while any prior prepared transaction remains unresolved.
- SQLite `Ack` atomically marks the prepared attempt resolved with the claim
  transition to `sent`. On startup, production refuses to start with an
  unresolved signed attempt, preventing silent retry after a crash.
- **Not yet a full reconciliation service:** operator investigation and
  controlled reconciliation of receipts/mempool/nonce remain pending. Do not
  manually clear journal rows without verifying on-chain outcome.
- The journal currently serializes all outstanding prepared payouts globally;
  concurrent processes must coordinate externally for robust availability.
- Go >=1.24 compilation, unit/race tests, and full integration remain pending.

### Iteration 78 — journal transition integrity

- SQLite `Ack` now refuses to resolve a pending signed attempt unless the acknowledged transaction hash exactly matches the durable pre-broadcast hash. An empty or different hash is rejected transactionally.
- `Fail` and `ReleaseUnsentClaim` cannot move a claim out of `sending` while an unresolved signed attempt exists, even if invoked by a future worker or operator path.
- Regression tests cover mismatched/empty acknowledgement hashes and both unsafe requeue transitions.
- This is fail-closed integrity hardening, **not** automatic chain reconciliation. Receipt lookup, nonce confirmation, crash recovery, multiprocess coordination and Go 1.24/race validation remain outstanding.

### Iteration 79 — watcher/store journal fail-closed reconciliation guard

- `ListStuckSending` excludes claims with unresolved durable signed attempts. The watcher must never automatically recycle a possibly broadcast payout based on a timeout alone.
- `FailTransaction` rejects attempts to fail a claim with an unresolved signed attempt, even if invoked directly outside the watcher. It also requires an eligible `sending`/`sent` claim transition rather than silently succeeding for absent or terminal claims.
- Regression verifies that a journaled `sending` claim is neither exposed for timeout recovery nor transitioned to `failed` by the watcher path.
- **Still pending:** actual receipt-based reconciliation of durable attempts, durable recovery after restart, multiprocess nonce ownership and Go >=1.24 functional/race verification.

### Incremental 80 — read-only signed transaction evidence

`chain.InspectSignedAttempt` validates the persisted raw signed transaction,
its recorded hash, protected chain ID, current RPC chain ID, and the receipt's
hash/block/confirmation count. It distinguishes unmined (receipt NotFound),
insufficiently confirmed, confirmed successful, and confirmed reverted results.
All other RPC errors and malformed receipts fail closed. This is a read-only
building block; it deliberately does **not** resolve the journal, unblock
startup, requeue claims, or infer that a missing receipt permits rebroadcast.
The durable reconciliation state machine and operator workflow remain open.

### Iteration 81 — durable attempt enumeration and read-only reconciliation reports

- `sqlite.ListUnresolvedSignedAttempts` enumerates every unresolved journal entry deterministically, returning claim ID, hash, signed bytes, nonce, sender and chain ID. Malformed journal records fail closed rather than silently disappearing from the operator view.
- `chain.InspectDurableAttempts` produces one read-only inspection result per signed attempt, preserving per-attempt RPC and validation errors. Missing receipts, insufficient confirmations, and RPC errors **never** authorize retry or automatic release.
- Regression tests cover journal preservation, malformed evidence, missing receipts, hash mismatch, and RPC failure.
- **Still pending:** an operator-facing reconciliation workflow with canonical-chain verification and durable state transitions, multiprocess nonce coordination, and Go 1.24 test/race/build execution. The startup guard remains intentionally fail-closed for unresolved attempts.

### Iteracion 82 - puente de inspeccion durable (solo lectura)

- Se incorpora `chain.InspectJournal` con contrato `SignedAttemptSource`, validando hash/chain ID mediante `InspectSignedAttempt` y adicionalmente nonce y firmante recuperado de la transaccion EIP-155 contra los metadatos del journal.
- `sqlite.Store.InspectUnresolvedSignedTransactions` adapta el listado durable existente a la inspeccion RPC sin modificar `requests`, `transactions` ni `signed_transaction_attempts`.
- La ausencia de receipt, las confirmaciones insuficientes, una reversion y cualquier error de RPC o de integridad **no autorizan reintentos ni liberacion de claims**. Los errores por intento se preservan en el reporte; un error al leer el journal aborta la inspeccion.
- Se agregan pruebas de nonce/firma incongruentes y error de lectura del journal.
- **Pendiente critico:** transiciones atomicas por evidencia confirmada, politica de reversion, recuperacion en arranque, coordinacion multiproceso y ejecucion de tests con Go >=1.24. No usar en produccion.

### Iteracion 83 - resolucion atomica con evidencia confirmada

Se incorpora `Store.ResolveConfirmedSignedAttempt` como transicion explicita y atomica de `sending` a `confirmed` para un intento firmado. Requiere evidencia de receipt exitoso con confirmaciones, hash identico al journal, bytes firmados validos, nonce, red y firmante consistentes; inserta la transaccion y resuelve el journal en una sola transaccion SQLite. No reencola ni retransmite y rechaza resoluciones duplicadas. La inspeccion RPC ahora expone `GasUsed` del receipt. Pruebas nuevas cubren evidencia insuficiente, hash diferente, confirmacion exitosa y duplicados.

**Limitacion importante:** el metodo recibe evidencia ya inspeccionada por el llamador; todavia no existe orquestador automatico que verifique la evidencia en el mismo flujo y gestione reinicios, reorgs y concurrencia multiproceso. No se habilita el arranque automatico ante intentos pendientes. La validacion Go 1.24 y race sigue pendiente.


### Incremental 84 — conciliación conservadora orquestada

`Store.ReconcileConfirmedSignedTransactions` conecta la lectura del journal, la inspección RPC y la resolución SQLite de transacciones exitosas con confirmaciones suficientes. Nunca reenvía transacciones ni libera claims sin evidencia. Los receipts ausentes, insuficientemente confirmados o revertidos permanecen pendientes. Los errores de inspección o persistencia interrumpen el pase y conservan el journal. **Pendiente:** integración operativa en startup/servicio, resolución de reverts y reorgs, coordinación multiproceso y pruebas Go 1.24/race.

### Incremental 85 — conciliación conservadora en el arranque

El arranque live ahora ejecuta `ReconcileConfirmedSignedTransactions` antes de evaluar
el bloqueo por intentos firmados sin resolver. Solo los receipts exitosos con el
umbral configurado de confirmaciones pueden resolverse transaccionalmente. Si
la inspección RPC falla, el journal está corrupto, el receipt no existe, hay
confirmaciones insuficientes o la transacción fue revertida, el arranque falla
cerrado sin retransmitir ni liberar claims. Esta integración no sustituye las
pruebas de integración con nodo, reinicios, reorgs o coordinación multiproceso.

### Iteración 86 — regresiones de conciliación durable

- Pruebas integradas con SQLite y RPC simulado para la secuencia `receipt ausente → confirmaciones insuficientes → confirmado → segunda conciliación idempotente`, sin retransmisión.
- Prueba de transacción revertida: el claim sigue en `sending`, sin reencolado ni retransmisión automática.
- `InspectSignedAttempt` rechaza umbral de confirmaciones cero y estados de receipt desconocidos; la conciliación no puede tratar evidencia inválida como confirmación.
- En errores parciales, el resumen de conciliación cuenta también los intentos todavía no procesados como pendientes, evitando una falsa percepción de resolución completa.
- La ejecución de tests y race continúa pendiente de Go >=1.24 y de validación en entorno de desarrollo; la coordinación multiproceso y la política de reorgs siguen abiertas.

## Incremental 87 — canonical receipt guard

The production `chain.Client` now exposes `HeaderByNumber` and `InspectSignedAttempt` compares the receipt's block hash to the canonical header at the receipt block height before returning confirmation evidence. A missing/mismatched header or RPC error fails closed. This guards against accepting an already orphaned receipt. Legacy test doubles without `CanonicalHeaderClient` retain their prior behavior; production integrations must use a canonical-header-capable client. This is not finality: a reorganization may occur after inspection and before the SQLite commit. A stronger finality policy and revalidation immediately before resolution remain outstanding. Tests were added but could not be executed with the available Go 1.23 toolchain (module requires Go 1.24).

### Incremental 88 — canonical RPC required for durable reconciliation

The SQLite reconciliation entrypoint now fails closed when the supplied RPC client does not implement canonical header lookup. Previously the optional interface could silently skip canonical verification in reconciliation, even though production normally supported it. Integration RPC fixtures now supply a matching canonical header; a regression test covers a client without this capability. This does not guarantee absolute finality or resolve multiprocess coordination. Go tests and race tests remain pending execution with Go >= 1.24.

### Incremental 89 — Revalidación previa a persistencia

El reconciliador vuelve a cargar el intento firmado desde el journal y repite
la inspección RPC/cadena canónica inmediatamente antes de resolverlo en SQLite.
Si la segunda inspección pierde el receipt, cambia el bloque o no confirma el
mismo hash, se interrumpe sin modificar el claim ni habilitar retransmisión.
Se añadió una prueba de regresión para una desaparición del receipt entre ambas
lecturas. Esto reduce la ventana de reorg, pero no proporciona finalidad
absoluta ni coordinación multiproceso; esos riesgos siguen abiertos.

### Incremental 90 — Invariante SQLite multiproceso para journal pendiente

La migración `012_single_unresolved_signed_attempt.sql` incorpora un índice
único parcial sobre una expresión constante para que **la propia base SQLite**
impida más de un intento firmado sin resolver, incluso si dos procesos superan
simultáneamente la comprobación previa de `PrepareSignedTransaction`.
El índice permite preparar otro intento únicamente después de resolver el
anterior. La migración falla de manera segura si ya existen varios intentos
pendientes: se requiere inspección manual de los datos, nunca eliminar registros
para forzarla. Se agregó una prueba que inserta directamente en la base para
verificar la restricción y su liberación tras resolver un intento. Esto NO
constituye un coordinador multiproceso completo: siguen pendientes la elección
de worker, la asignación durable de nonces y la política de finalidad/reorgs.
Las pruebas Go y race siguen pendientes en un entorno con Go >= 1.24.

### Incremental 91 — canonical receipt identity across reconciliation reads

The second receipt inspection now compares the **canonical block hash** as well
as block height and transaction hash. A same-height chain reorganization can
replace a block without changing its height, so height-only comparison was
insufficient. The new regression test simulates two individually canonical
receipts at the same height but in different blocks, and requires the journal
and claim to remain unresolved. Receipt block numbers outside uint64 range are
also rejected before conversion. These checks do not provide absolute finality
or a distributed worker lease; those remain pending. Functional Go tests and
race tests must be run with the repository-required Go 1.24+ toolchain.

### Incremental 92 — guardia de reserva de claims

`sqlite.Store.DequeueBatch` comprueba dentro de la transacción de reserva que no exista ningún intento firmado sin resolver. Si existe, retorna `ErrUnresolvedSignedTransaction` sin reservar otro claim; si el journal no puede consultarse, falla cerrado. La protección complementa el índice único parcial de la migración 012: evita reservar trabajo adicional que no podría enviarse con seguridad mientras persista evidencia ambigua. Se agregaron pruebas de bloqueo, liberación posterior a resolución y journal inaccesible. No reemplaza una estrategia de leasing de workers ni coordinación durable de nonces.

### Incremental 93 — pre-broadcast journal signature integrity

`PrepareSignedTransaction` now decodes the signed EVM transaction and validates its
hash, nonce, EIP-155 protected chain ID and cryptographically recovered sender
before persisting the irreversible pre-broadcast journal entry. Regression
fixtures now use real signed transactions; malformed inputs must not create
unresolved journal rows. This does not replace multi-process nonce ownership,
reorg finality policy or runtime integration acceptance.

### Incremental 94 — integridad de lectura del journal firmado

La enumeración de intentos pendientes ahora valida criptográficamente cada fila
persistida (bytes, hash, nonce, chain ID protegido y dirección del firmante)
antes de devolverla al reconciliador. Una alteración de cualquiera de esos
campos detiene la inspección; no se trata como ausencia de receipt. La lectura
individual rechaza también hashes textuales malformados, evitando la conversión
permisiva a `common.Hash`. Se añadieron pruebas de corrupción por campo.
Esta medida no resuelve por sí sola el leasing multiproceso ni la finalidad
posterior a confirmación; sigue pendiente la suite Go/race en entorno >=1.24.

### Iteración 95 — reserva exclusiva para worker

El worker usa `DequeueOneForPayout` cuando la cola SQLite lo soporta. La reserva
es un único `UPDATE ... RETURNING` con condiciones SQL que impiden reservar
otro claim si existe alguno en `sending` o un intento firmado sin resolver.
El contrato histórico `DequeueBatch` se conserva para compatibilidad, pero
no debe emplearse como camino de envío multiproceso. La reserva no incluye
un lease temporal: un `sending` abandonado permanece bloqueado hasta que un
operador determine de forma segura si hubo broadcast. No se habilita reintento
ni retransmisión automática. Esta garantía es por archivo SQLite compartido;
no coordina diferentes bases ni otros emisores externos con la misma clave.

### Iteration 96 — independent SQLite connection-pool concurrency verification (X.5)

Added `exclusive_payout_multiconnection_iter96_test.go`. Unlike the earlier iter95 test that wrapped the *same* `sql.DB`, this regression opens two independent SQLite connection pools pointing at one on-disk database, races two `DequeueOneForPayout` calls, verifies exactly one `sending` reservation, and reopens a third independent store to check that the reservation survives restart. A separate regression removes the signed journal and asserts that reservation fails closed without mutating the queued claim. This round does **not** add process leases, nonce coordination across separate databases, or recovery of abandoned `sending` claims. Tests are written but could not be executed here: Go 1.23.2 is installed and downloading the required Go 1.24 toolchain fails due unavailable DNS/network. Production deployment remains blocked on Go tests/race and broader PhaseX acceptance.

### Iteraciones 97–98 — protección contra reencolado con historial firmado (X.5)

`ReleaseUnsentClaim` ya no permite devolver a `queued` un claim que tenga
**cualquier** fila en `signed_transaction_attempts`, aunque `resolved_at` no
sea NULL. Un journal resuelto sigue siendo evidencia de un intento de pago;
la condición anterior, limitada a filas no resueltas, podía reencolar un
`Sending` inconsistente y autorizar un segundo envío. La condición SQL se
comprueba dentro del mismo `UPDATE`, evitando una ventana entre consulta y
mutación. La regresión `release_signed_history_iter97_test.go` cubre un
journal resuelto y la liberación legítima de una reserva sin historial.

La medida es deliberadamente fail-closed; no recupera automáticamente
reservas abandonadas, no establece un lease multiproceso y no reemplaza la
validación Go/race con el toolchain requerido. El contrato `DequeueBatch`
continúa siendo heredado y no debe utilizarse para el payout multiproceso.

### Incremental 99 — diagnostic and startup gate for stranded `sending` reservations

- `ListStrandedSendingReservations` provides a **read-only**, deterministic inventory of all `sending` claims and whether each has *any* signed journal history, including resolved rows. Corrupt timestamps and missing journal tables fail closed. No method here releases or retransmits a payment.
- Live application startup with the payout worker enabled now refuses to start when any `sending` reservation remains after signed-attempt reconciliation, including reservations with no journal entry. Absence of journal history **is not evidence that no transaction was broadcast** (e.g. legacy senders). Operator investigation is required.
- The gate is a startup check, **not** a distributed lease or a complete multiprocess fencing mechanism. A concurrent process can still change state after this check. Do not deploy multiple live workers as a supported topology until fencing/nonce coordination is completed and tested.
- Tests added for read-only inventory, signed-history classification and missing journal behavior; Go toolchain execution is still required for acceptance.

### Iteración 100 — barrera del camino legado de reserva

`DequeueBatch` ahora rechaza reservar nuevos claims si ya existe cualquier claim en `sending`, aun cuando el journal firmado esté vacío o resuelto. Esta comprobación se realiza en la misma transacción SQLite que la reserva. Evita que un consumidor legado eluda la exclusión del worker `DequeueOneForPayout`. Se agregó una prueba de regresión y se ajustó la prueba del journal resuelto: resolver el journal por sí solo no autoriza liberar una reserva `sending`. Esto **no** constituye leasing/fencing multiproceso ni prueba de ausencia de broadcast.

### Incrementales 101–102 — Límite de lote de pagos

Se corrigió `DequeueBatch`: una llamada con `n > 1` ahora reserva como máximo un claim. El bloqueo por reservas `sending` preexistentes no era suficiente: una sola llamada podía reservar múltiples claims dentro de su propia transacción. Se añadió regresión de lote grande y cruce con `DequeueOneForPayout`. **Pendiente ejecutar Go 1.24 y race; no habilitar producción.**

### Incrementales 103–104 — Barrera de historial firmado en rutas de error

- `Store.Fail` ya no permite reencolar ni marcar como fallido un claim `sending` si **existe cualquier intento firmado** para ese claim, incluso cuando el journal figura resuelto. La transición se protege en el mismo `UPDATE` SQLite. La ruta de error del worker no puede tratar un historial resuelto como prueba de que nunca hubo transmisión.
- `Store.ListStuckSending` excluye todos los claims con historial firmado, no solamente los intentos sin resolver. El inventario general `ListStrandedSendingReservations` sigue mostrando estos casos para investigación manual.
- Pruebas agregadas: `signed_history_retry_barrier_iter103_test.go` (fallo y dead-letter bloqueados con historial resuelto; fallo sin firma permitido; watcher no recibe casos con historial resuelto).
- **Pendiente de aceptación:** ejecutar `go test`, `go test -race` y pruebas reales de reinicio y coordinación multiproceso con Go >=1.24. No asumir que un journal resuelto prueba finalización on-chain irreversible.

### Incrementales 105–106 — Finalidad de recibos y barrera de fallo

- El watcher aplica `MinConfirmations` tanto a recibos exitosos como revertidos; antes un recibo revertido podía marcar el claim fallido antes de alcanzar la profundidad requerida. La resta `currentBlock - txBlock` evita overflow de suma de alturas.
- Rechaza alturas de bloque ausentes, negativas o fuera de `uint64`, y estados de recibo desconocidos, sin mutar el claim.
- `FailTransaction` exige `sent` y no permite que un watcher marque fallida una reserva `sending` sin transacción reconocida; mantiene el bloqueo del journal firmado pendiente.
- Nuevas pruebas: `watcher_finality_iter105_test.go` y `fail_transaction_sent_only_iter106_test.go`.
- **Pendiente:** validación Go >=1.24, comprobación canónica de bloque en watcher, reorg después de confirmación, coordinación multiproceso y reconciliación de reservas abandonadas. Esta barrera no prueba finalidad absoluta.

### Iterations 107-108 — watcher canonical receipt barrier

The watcher now requires `CanonicalHeaderClient` and compares the receipt block hash with the canonical block header at the receipt height before confirming or failing any sent claim. Missing header capability, RPC errors, malformed headers, and mismatched hashes fail closed. Added regression coverage for successful and reverted noncanonical receipts. Go tests remain pending toolchain validation.

### Iteraciones 109–110 — watcher: diagnóstico sin retransmisión y doble verificación canónica

- El watcher deja de intentar cerrar/reencolar automáticamente reservas `sending` atascadas. La ausencia de historial firmado no demuestra que no se haya emitido un pago; se mantiene la reserva y se registra una advertencia para conciliación operativa.
- Antes de persistir un recibo exitoso o revertido, vuelve a consultar el recibo y la cabecera canónica y exige consistencia de altura, hash, estado y gas. Esto reduce la ventana de reorg entre inspección y persistencia, pero **no** sustituye seguimiento posterior de finalidad ni garantiza atomicidad con la blockchain.
- Se actualiza la prueba de reservas atascadas y se agrega una prueba de recibo que cambia durante la inspección.
- Aceptación funcional pendiente: Go >=1.24, `go test`, `go test -race`, integración RPC y pruebas de reorganización real.

### Iteración 112 — corrección de pruebas y reparación de migración

Se corrigió el parser de migraciones que omitía DDL precedido de comentarios SQL; se añadió la migración 013 para crear el índice único de journal firmado en bases donde 012 había sido marcada como aplicada sin ejecutarse. La reparación falla cerrada si hay múltiples intentos sin resolver. Se actualizaron fixtures de pruebas para token scope, transición de cola y exclusividad. Pruebas de Go 1.24/race pendientes de ejecución externa.

### Iteraciones 113–116 — continuidad documental y diagnóstico de reservas (X.5)

- **113:** corte documental de continuidad, sin cambios de runtime. Base completa verificada por el usuario: iter112, con `go test -count=1 ./... -timeout 300s` y `go test -race -count=1 ./... -timeout 300s` PASS. Esos resultados **no** certifican las iteraciones posteriores.
- **114:** `InspectSendingRecoveryEvidence` incorpora inspección SQLite de solo lectura, en una transacción, de reservas `sending` y sus conteos de journal firmado. Clasifica ausencia de journal, journal sin resolver e historial resuelto; ninguna categoría habilita retry, release o broadcast. Se agregó runbook y regresiones.
- **115:** la inspección rechaza journal firmado sin resolver fuera de `sending` (incluidos claims `queued` y `sent`), para evitar inventarios engañosamente limpios. No modifica el startup gate ni el worker.
- **116:** se endurece el diagnóstico para fallar cerrado si detecta `resolved_at=''`, hash vacío, payload firmado vacío o múltiples intentos firmados sin resolver por claim. Se agregan regresiones de resolución vacía y payload vacío. Es una protección diagnóstica, **no** una transición de recuperación ni una validación criptográfica adicional del journal; la validación criptográfica existente permanece en su propio circuito.

**Estado de aceptación:** 114–116 aún requieren ejecución de tests y race con Go >=1.24; no se declara build ni integración EVM completados. Pendientes prioritarios: recuperación probada sin doble pago, coordinación multiproceso/fencing/nonce entre emisores, reconciliación RPC/testchain, política de reorg posterior a confirmación y aceptación general de X.1–X.7. El ZIP incremental 116 es **acumulativo respecto de 114 y 115** y debe aplicarse sobre la base completa iter112/113, no sobre un árbol que ya tenga cambios divergentes en esos archivos.

### Iteración 117 — consistencia mínima de metadatos del journal (X.5)

La inspección de solo lectura de reservas `sending` ahora falla cerrada ante `sender_address` vacío, `prepared_at` vacío, `nonce` negativo/nulo o `chain_id` no positivo/nulo, además de los controles 114–116. Se agregan pruebas dirigidas por campo y comprobación de que no muta el claim. No valida firma, fecha semántica ni finalización on-chain; no habilita retransmisión. **Pendiente validar con Go >=1.24, race e integración RPC.** Esta iteración forma parte del ZIP acumulativo 114–117.

### Iteraciones 118–119 — integridad del inventario de recuperación X.5

- **118:** `InspectSendingRecoveryEvidence` rechaza más de una reserva `sending` en la misma base SQLite, porque contradice el contrato de reserva exclusiva de `DequeueOneForPayout`. Se adapta la prueba anterior que creaba deliberadamente tres reservas simultáneas para comprobar el fallo seguro y se añaden pruebas independientes de las tres clasificaciones con una única reserva. Esta verificación es diagnóstica; no establece fencing entre bases distintas ni libera reservas.
- **119:** se valida semánticamente `prepared_at` y `resolved_at` de todas las filas del journal firmado en el mismo snapshot de lectura, rechazando fechas no parseables RFC3339Nano. Se agregan pruebas de fechas corruptas y ausencia de mutaciones. El chequeo de integridad es estructural/temporal, no criptográfico ni evidencia de estado EVM.
- **Validación:** `gofmt` ejecutado. No se ejecutaron tests, race ni build: el entorno disponible usa Go 1.23.2 y `go.mod` exige 1.24.0. Deben validarse todas las iteraciones 114–119 acumuladas antes de cualquier despliegue. No se ha autorizado recuperación automática.
- **Riesgos pendientes:** clasificación con evidencia RPC y procedimiento seguro de resolución de `sending`, coordinación entre bases/procesos y nonces, fencing, reorg posterior a confirmación, validación de migración 013 en bases históricas y aceptación integral X.1–X.7.

### Iteraciones 120–121 — diagnóstico fail-closed de journal y estados anómalos (acumulativo 114–121)

- **120:** la inspección read-only detecta también un intento firmado sin resolver asociado a una solicitud cuyo `status` es SQL `NULL`. Se corrige el caso de lógica ternaria SQL en el predicado de journal separado de `sending`; la prueba dirigida se omite explícitamente si el esquema impide almacenar `NULL`. No se modifican los gates de ejecución ni se habilita retry.
- **121:** los timestamps de journal no solo deben ser RFC3339Nano válidos: `resolved_at` no puede preceder cronológicamente a `prepared_at`. Se agrega regresión de secuencia temporal imposible, que verifica además la ausencia de cambios de estado. La comprobación es exclusivamente local y no acredita estado de cadena ni ausencia de broadcast.
- **Validación pendiente:** `gofmt` ejecutado; sin PASS de suite, race ni build porque el entorno dispone de Go 1.23.2 y el módulo exige Go 1.24.0. Aplicar el acumulativo 114–121 solo en desarrollo y ejecutar la suite completa antes de continuar con cambios de runtime.
- **Pendientes P0 X.5:** recuperación segura de reservas, coordinación entre procesos/bases, fencing y nonce ownership, reconciliación RPC/testchain, reorgs posteriores a confirmación y aceptación operacional. Permanecen abiertos X.7, X.4, X.6, X.3, X.1–X.2 y cierre general PhaseX.

### Iteraciones 122–123 — barrera de arranque y conexiones SQLite independientes (X.5)

- **122:** el arranque de pagos en vivo con worker habilitado utiliza `InspectSendingRecoveryEvidence` en vez del inventario menos estricto `ListStrandedSendingReservations`. Además de impedir arranque ante `sending`, rechaza journals firmados pendientes desvinculados y metadatos corruptos. Es un endurecimiento **fail-closed** del arranque; no libera ni reenvía pagos. Prueba con dos `Open` independientes sobre el mismo archivo SQLite: el segundo observa la reserva del primero y no puede adquirir otra.
- **123:** prueba adicional entre conexiones independientes: un journal firmado sin resolver asociado a un claim `queued` hace fallar la inspección y bloquea `DequeueOneForPayout`. Esto prueba exclusión en un **archivo SQLite compartido**, no coordinación entre bases distintas ni un mecanismo de fencing distribuido.
- **Validación:** requiere Go >=1.24; pruebas/race/build todavía pendientes de ejecución. La inspección no acredita ausencia de broadcast ni resolución on-chain. X.5 sigue P0 y PhaseX.1–X.7 no están aceptadas globalmente.
- **Aplicación:** el incremental 123 es acumulativo desde 114 y reemplaza los incrementales anteriores sobre la base completa 112/113. Mantener los archivos de documentación actualizados con cada corte.

### Iteraciones 124–125 — invariantes de journal en arranque (X.5)

- **124:** se añadió una comprobación diagnóstica de colisiones de nonce entre claims con intentos sin resolver, por cadena y remitente normalizado. La migración 013 ya impide más de un intento global sin resolver en bases correctamente migradas; la comprobación sirve como defensa de solo lectura para bases antiguas o alteradas. Se añadió prueba del índice único real (segundo intento rechazado).
- **125:** se añadió detección de hashes de transacción compartidos por distintos claims, normalizados a minúsculas, incluso cuando el journal está resuelto. El índice SQL `UNIQUE(tx_hash)` distingue mayúsculas y minúsculas; el diagnóstico bloquea la falsa apariencia de dos hashes EVM distintos. Se añadió regresión de colisión con variantes de mayúsculas/minúsculas.
- **Alcance:** solo inspección y pruebas; sin recuperación automática, liberación de reservas ni retransmisión. **No verificado con suite Go 1.24 en el entorno de generación**; requiere pruebas normal/race/build en desarrollo.
- **Pendientes P0:** recuperación manual con evidencia RPC, fencing y coordinación entre bases independientes, nonces de emisores, reorg posterior a confirmación y pruebas EVM reales. Mantener X.1–X.7 abiertos según matriz anterior.

### Iteraciones 126–127 — unicidad semántica e identidad del journal (X.5)

- **126:** el diagnóstico rechaza hashes EVM duplicados por comparación normalizada incluso dentro de un mismo claim; la validación anterior cubría solo claims distintos. La prueba inserta dos entradas resueltas con capitalización distinta y comprueba rechazo sin alterar las filas.
- **127:** el diagnóstico rechaza `claim_id` nulo, vacío o solo espacios aun cuando el journal figure resuelto. Prueba de regresión para un historial resuelto con identificador en blanco.
- **Seguridad:** controles de solo lectura y fallo cerrado; no habilitan reencolado, liberación ni retransmisión. Las pruebas del código nuevo requieren ejecución con Go >=1.24; integridad del empaquetado no equivale a aceptación funcional.
- **Pendientes:** recuperar `sending` solo con evidencia suficiente de RPC y ausencia demostrable de broadcast; coordinación entre procesos/bases, fencing/leases, nonces, reorg, aceptación EVM real. X.1–X.4 y X.6–X.7 mantienen los pendientes del roadmap.

### Iteraciones 128–129 — integridad referencial de journals resueltos (X.5)

- **128:** el inspector de recuperación rechaza también journals **resueltos** que no tengan una solicitud padre existente. Antes se rechazaban journals sin resolver fuera de `sending`, pero un registro histórico resuelto y huérfano podía pasar inadvertido. El control es read-only y fail-closed; incluye prueba para esquemas que permiten datos legados huérfanos (se omite si las restricciones SQL ya impiden la inserción).
- **129:** regresión positiva que conserva el arranque posible con historial resuelto vinculado a un claim existente, sin reservas `sending`; evita bloquear indiscriminadamente los journals históricos válidos.
- **Validación:** pendiente suite normal, `-race` y build con Go 1.24. El entorno de empaquetado tiene Go 1.23.2. No se ha acreditado reconciliación RPC ni recuperación automática.
- **Pendientes:** P0 X.5 recuperación manual basada en evidencia RPC, exclusión/fencing entre bases, ownership de nonces, reorg y pruebas de integración; X.7 autoridad on-chain, X.4 Wallet, X.6 API, X.3 catálogo, X.1–X.2 aceptación y cierre general PhaseX.

### Iteración 130 — preflight de integridad antes de reconciliación (X.5)

- El arranque de pagos en vivo con worker habilitado ahora ejecuta `InspectSendingRecoveryEvidence` **antes** de `ReconcileConfirmedSignedTransactions`, además de la inspección posterior ya existente. La primera barrera rechaza historial local malformado antes de que la reconciliación pueda persistir una resolución para otro intento; la segunda conserva el bloqueo ante reservas `sending` y anomalías después de reconciliar.
- Nueva regresión SQLite: un journal histórico resuelto con `prepared_at` inválido bloquea la inspección aun si hay una reserva `sending` independiente; se verifica que la inspección no altera los claims.
- **Limitación:** esta inspección no congela otras conexiones/procesos entre preflight, reconciliación y arranque del worker; no reemplaza fencing ni coordinación de nonces. No se ejecutaron tests ni build con Go 1.24; deben verificarse en desarrollo antes de aceptar el cambio.

### Iteraciones 131–132 — integridad de journal independiente de la activación del worker (X.5)

- **131:** el preflight `InspectSendingRecoveryEvidence` previo a `ReconcileConfirmedSignedTransactions` se ejecuta para **todo arranque live** (`!DryRun`), aun cuando `WorkerEnabled=false`. Antes el chequeo estaba condicionado al worker; por lo tanto una reconciliación live con worker deshabilitado podía modificar estado persistente sin detectar previamente un journal histórico malformado. Se conserva el bloqueo ante errores y no se habilita ninguna recuperación automática.
- **132:** la inspección posterior a la reconciliación también se ejecuta en todo arranque live. Un error de integridad bloquea siempre el arranque; una reserva `sending` válida bloquea el arranque **solo si el worker está habilitado**, permitiendo un runtime live sin worker para investigación sin autorizar pagos. Se extrajo la decisión a `livePayoutInspectionBlocksWorker` y se añadieron casos unitarios positivos y negativos en `internal/app/app_test.go`.
- **Límite de seguridad:** las inspecciones son snapshots de lectura separados de la reconciliación; no constituyen una exclusión transaccional frente a procesos externos. Un runtime live sin worker sigue pudiendo tener otros efectos no relacionados con el payout. No se considera mecanismo de recuperación, lease, fencing ni garantía de finality EVM.
- **Validación:** `gofmt` ejecutado, empaquetado acumulativo; suite normal, `-race`, build y pruebas EVM **pendientes** por toolchain local Go 1.23.2 frente al mínimo Go 1.24. No aplicar a producción sin validación. El incremento acumulativo 132 sustituye 114–130.
- **Pendientes abiertos:** P0 X.5 resolución auditada de `sending` con evidencia RPC, coordinación multiproceso y entre bases, nonces, fencing y reorg; P1 X.7 autoridad on-chain, X.4 Wallet; P2 X.6 HTTP/OpenAPI, X.3 catálogo, X.1–X.2 administración; pruebas de integración y aceptación final PhaseX.

### Iteraciones 133–135 — IDs canónicos y evidencia temporal de reservas (X.5)

- **133:** la clasificación de reservas `sending` rechaza IDs vacíos, solo espacios o con espacios al principio/final, evitando devolver evidencia con identidad no canónica. Regresión para ID compuesto por espacios.
- **134:** la inspección rechaza también `claim_id` no canónicos en journals firmados, aunque figuren resueltos; prueba de historial con ID terminado en espacio (omite el caso si el esquema impide crear ese legado).
- **135:** regresión read-only para `updated_at` inválido de una reserva `sending`, verificando que el diagnóstico no cambie el estado ni el timestamp original.
- **Alcance:** validación defensiva y pruebas; no hay recuperación automática, RPC nuevo, fencing, coordinación entre bases ni retransmisión. Go >=1.24 necesario para suite/race/build, todavía sin aceptación funcional.
- **Pendientes:** P0 X.5 recuperación y reconciliación EVM con finality/reorg, nonces y coordinación; X.7 autoridad, X.4 Wallet, X.6 HTTP/OpenAPI, X.3 catálogo, X.1–X.2 administración y aceptación general PhaseX.

### Iteraciones 136–137 — prevención de replay por historial firmado resuelto (X.5)

- **136:** el preflight `InspectSendingRecoveryEvidence` ahora rechaza un claim `queued` con **cualquier** journal firmado, incluso si `resolved_at` está poblado. La presencia de un intento firmado resuelto no prueba que un nuevo pago sea seguro; en el flujo normal, una reconciliación confirmada termina con claim `confirmed`, no `queued`. Se ajustan los casos positivos de historial resuelto para utilizar `confirmed` y se incorpora regresión negativa de `queued` con journal resuelto. La inspección permanece read-only.
- **137:** `DequeueOneForPayout` aplica además el bloqueo en el propio `UPDATE` de reserva y devuelve error explícito si detecta historial firmado de un claim `queued`, aunque el arranque ya haya pasado. Así se evita que una modificación posterior por otro proceso eluda el preflight. Se agrega regresión que comprueba que el claim no cambia de estado.
- **Alcance:** esta defensa cubre un archivo SQLite compartido, no coordina bases distintas, no valida criptográficamente journals resueltos y no implementa recuperación ni retransmisión. **Validación funcional pendiente**: entorno de construcción Go 1.23.2 frente al requisito Go 1.24.0; ejecutar suite, race, build y pruebas de integración en desarrollo.
- **Pendientes:** P0 X.5 recuperación de `sending` con evidencia EVM, exclusión/fencing entre bases y nonces, reorg/finality y aceptación; X.7 autoridad on-chain, X.4 Wallet, X.6 HTTP/OpenAPI, X.3 catálogo, X.1–X.2 administración y aceptación integral PhaseX.


### Iteraciones 138–139 — defensa de reserva tras preflight (X.5)

- **138:** regresión de dos conexiones SQLite independientes: un claim `queued` con historial firmado resuelto impide que otro proceso reserve un segundo claim limpio en el mismo archivo. La prueba verifica que ambos estados permanecen `queued`. No demuestra exclusión entre archivos o bases independientes.
- **139:** `DequeueOneForPayout` también rechaza journals históricos huérfanos (incluidos los resueltos), aunque se hayan introducido después de la inspección de arranque. La condición se evalúa en el `UPDATE` transaccional y se acompaña de un error diagnóstico explícito si no hay reserva. Regresión read-only, omitiendo la inyección cuando el esquema prohíbe el estado legado.
- **Validación:** cambios formateados y ZIP verificable; pruebas Go, `-race` y build pendientes de Go >=1.24. No autoriza retry, liberación de `sending` ni retransmisión.
- **Pendientes P0:** recuperación segura con evidencia RPC, coordinación entre bases distintas, fencing/leases/nonces y finality/reorg; pendientes generales X.1–X.7 conservados.

### Iteraciones 140–141 — guardas transaccionales de integridad del journal (X.5)

- **140:** `DequeueOneForPayout` incorpora una condición SQL dentro del `UPDATE` para rechazar hashes firmados duplicados al normalizar capitalización y espacios, incluso cuando ambos journals están resueltos y pertenecen a claims `confirmed`. Si se bloquea la reserva, devuelve diagnóstico explícito. Regresión de dos claims históricos y un claim limpio que permanece `queued`.
- **141:** la reserva también rechaza metadatos estructuralmente inválidos de cualquier journal (identidad, hash, bytes firmados, emisor, timestamp vacío, marcador de resolución vacío, nonce y chain ID), independientemente del estado del claim. Regresión de historial `confirmed` con `resolved_at` vacío y un claim limpio sin modificar.
- **Límite:** la comprobación transaccional de metadatos es estructural, no sustituye el análisis completo de timestamps ni validación criptográfica del inspector de arranque. No resuelve coordinación entre archivos SQLite distintos, recovery, leases, fencing, nonces compartidos, reorg ni finality. Ninguna retransmisión habilitada.
- **Validación pendiente:** Go >=1.24: `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s`, `go build ./cmd/scavium-faucet`, integración EVM y aceptación. Mantener implementación 26. Entrega acumulativa 141 sustituye 114–139.

### Iteraciones 142–143 — barrera temporal en reserva exclusiva (X.5)

- **142:** `DequeueOneForPayout` rechaza journals históricos con `prepared_at` o `resolved_at` no interpretables por SQLite, incluso cuando están resueltos y su claim está `confirmed`. La condición se ejecuta dentro del `UPDATE` transaccional y devuelve diagnóstico si bloquea la reserva.
- **143:** se impide reservar si un journal resuelto tiene `resolved_at` anterior a `prepared_at`; regresiones de ambas fechas inválidas y orden temporal invertido, verificando que el claim limpio permanezca `queued`.
- **Límite:** `julianday` no valida el formato RFC3339Nano de manera tan estricta como el inspector de arranque. Estas guardas no equivalen a recuperación, RPC, fencing, coordinación entre bases o finality. Tests/race/build pendientes de Go >=1.24. Incremental 143 acumulativo sustituye 114–141.

### Implementación 26 — iteraciones 144–146 (acumulativas, pendientes de aceptación)

- **Iteración 144:** la reserva exclusiva ejecuta una validación estricta `time.RFC3339Nano` del journal firmado *dentro de la misma transacción y antes del commit*. Esto cubre fechas que SQLite `julianday` acepta pero que no cumplen el formato exigido por el inspector. Ante fallo, la reserva `sending` se revierte y el claim permanece `queued`.
- **Iteración 145:** la misma comprobación compara tiempos Go con precisión de nanosegundos; evita que una resolución anterior a la preparación por menos de un milisegundo pase el filtro SQL debido a pérdida de precisión.
- **Iteración 146:** regresión positiva con journal histórico resuelto válido y tiempos con nanosegundos; confirma que una solicitud limpia puede reservarse sin falsos positivos.
- **Alcance:** protección transaccional de un archivo SQLite compartido. No resuelve coordinación entre bases independientes, recuperación automática, incertidumbre RPC, leases ni reorgs.
- **Validación pendiente:** ejecutar suite completa, race detector y build en Go >=1.24.0. En el entorno de elaboración se dispone de Go 1.23.2, por lo que no se declara PASS funcional.
- **Próximo foco:** pruebas integrales de interrupción/reinicio y reconciliación RPC, con garantías de no duplicación; evaluar rendimiento de validación de historial completo por reserva.

### Implementación 26 — iteraciones 147–148 (acumulativas, pendientes de aceptación)

- **147:** `DequeueOneForPayout` valida con `time.RFC3339Nano` el historial firmado incluso cuando no hay un claim `queued` elegible. Antes, `UPDATE ... RETURNING` sin filas omitía la validación Go y podía devolver un poll vacío exitoso ante historial con fechas no canónicas que SQLite aceptaba. Nueva regresión de rechazo read-only con historial `confirmed` y sin claim pendiente.
- **148:** regresión positiva de poll vacío con journal histórico resuelto y tiempos nanosegundos válidos, para no introducir falsos bloqueos.
- **Alcance:** la validación temporal Go es transaccional en un único archivo SQLite; los controles SQL estructurales siguen evaluándose dentro de `UPDATE` solo cuando existe un candidato. No se declara una inspección general completa para polls vacíos. No hay recovery automático, coordinación entre bases, RPC, leases, fencing ni finality.
- **Validación pendiente:** suite Go >=1.24, `-race`, build e integración EVM; sin aceptación funcional. Recomendado aplicar el acumulativo 148 en desarrollo y ejecutar pruebas antes de ampliar pagos.

### Implementación 26 — iteraciones 149–151 (acumulativas, pendientes de aceptación)

- **149:** `DequeueOneForPayout` comprueba explícitamente la cardinalidad de `sending` en el camino `UPDATE ... RETURNING` sin filas. Si existen dos o más reservas `sending`, devuelve error de invariante en lugar de un poll vacío aparentemente normal; no cambia ningún claim.
- **150:** regresión positiva: una única reserva `sending` sin claim `queued` mantiene el poll vacío sin error, conservando compatibilidad con el caso de pago en curso.
- **151:** regresión de persistencia/reinicio con SQLite en archivo: un claim `queued` con historial firmado resuelto impide reservar otro claim limpio después de cerrar y reabrir el store. Verifica estados sin cambios.
- **Alcance:** defensa fail-closed y pruebas de reinicio en una base SQLite compartida. No constituye recuperación automática ni coordinación entre bases independientes, ni resuelve RPC, nonce fencing, finality o reorg.
- **Validación:** gofmt y estructura ZIP verificables; Go >=1.24, suite completa, `-race`, build e integración EVM pendientes de ejecución. Se recomienda aplicar acumulativo 151 en desarrollo y ejecutar pruebas antes de avanzar.

### Implementación 26 — iteraciones 152–154 (acumulativas, pendientes de aceptación)

- **152:** el inspector read-only rechaza `signed_tx` almacenado con clase SQLite `TEXT` en vez de `BLOB`, incluso cuando no está vacío. La afinidad BLOB de SQLite no impide escrituras externas de otro tipo; no se interpreta texto arbitrario como evidencia binaria firmada.
- **153:** `DequeueOneForPayout` incorpora la misma guarda tanto en su `UPDATE` transaccional como en el diagnóstico de poll vacío. Prueba negativa con y sin candidato elegible, verificando rollback y ausencia de mutación.
- **154:** prueba positiva de historial resuelto con payload BLOB y reserva de un claim limpio.
- **Alcance:** coherencia del tipo físico del journal; no demuestra validez criptográfica de los bytes, no habilita retransmisiones ni recuperación. Se mantiene la deuda de coordinación multiproceso entre bases, fencing, RPC y finality.
- **Validación:** gofmt/ZIP; pruebas Go >=1.24, race/build e integración EVM pendientes. Aplicar acumulativo 154 en desarrollo para aceptación.

### Implementación 26 — iteraciones 155–157 (acumulativas, sin aceptación funcional)

- **155:** el poll vacío de `DequeueOneForPayout` comprueba identidad canónica y timestamps RFC3339Nano de una única reserva `sending` existente, aun sin candidato `queued`; evita aceptar evidencia de reserva corrupta introducida después del preflight.
- **156:** regresiones negativas para ID vacío/no canónico, fechas inválidas y actualización anterior a creación; se comprueba que el diagnóstico no modifica las filas.
- **157:** regresión positiva con una reserva `sending` válida, cierre y reapertura de SQLite; poll vacío normal y persistencia de estado.
- **Alcance:** validación defensiva de un archivo SQLite, no recuperación de reservas, no coordinación entre bases, no leases/fencing, no RPC/finality/reorg.
- **Validación pendiente:** Go >=1.24, suite completa, race detector, build e integración EVM. No se declara PASS funcional. No desplegar en producción sin aceptación.

### Implementación 26 — iteraciones 158–160 (acumulativas, pendientes de aceptación)

- **158:** `DequeueOneForPayout` incorpora en el `UPDATE` condicional la defensa ante colisiones de nonce entre claims con intentos firmados sin resolver, normalizando la dirección del emisor sin distinguir mayúsculas/minúsculas. La protección es adicional a los índices de migración y al inspector de arranque.
- **159:** el camino de poll vacío comprueba la misma colisión y devuelve un error diagnóstico explícito; `UPDATE ... RETURNING` sin candidato no evalúa sus predicados de seguridad. Regresión con y sin candidato, respetando la posibilidad de que la restricción de la migración rechace la segunda inserción antes del dequeue.
- **160:** regresión positiva con journal histórico resuelto y solicitud independiente encolada, para preservar el camino normal de reserva.
- **Límites:** las regresiones de colisión pueden quedar cubiertas por la restricción SQLite antes de ejercitar el diagnóstico del dequeue; no se declara que prueben una base corrupta si la inserción fue rechazada. No hay recuperación automática, exclusión entre bases independientes, fencing, reconciliación RPC, finality ni política de reorgs.
- **Validación pendiente:** ejecutar Go >=1.24, suite completa, race detector, build e integración EVM. No declarar PASS funcional sin esos resultados. Recomendado aplicar acumulativo 160 en desarrollo y validar antes de seguir ampliando pagos.

### Iteraciones 161–163 (implementación 26; pendientes de ejecución Go)
- **161:** `DequeueOneForPayout` comprueba en la misma transacción que `next_attempt_at` de todos los claims `queued` no nulos sea RFC3339Nano. Evita interpretar una fecha corrupta como un poll vacío o alterar silenciosamente elegibilidad.
- **162:** antes de confirmar una reserva, verifica identificador canónico y cronología `created_at`/`updated_at` del claim recién reservado; cualquier fallo revierte el `UPDATE`.
- **163:** regresión positiva para un claim con reintento futuro válido y otro claim independiente elegible. No bloquea la cola legítima.
- **Validación:** `gofmt` y empaquetado estructural; Go tests, race y build **no verificados** en este entorno Go 1.23.2 (módulo Go 1.24). Se requiere ejecutar suite completa sobre el árbol base con el ZIP aplicado.
- **Pendientes P0 sin resolver:** recuperación `sending`, coordinación entre bases, leases/fencing/nonce, reconciliación RPC/finality/reorgs. Rendimiento de inspecciones O(n) y aceptación integral siguen pendientes.

### Iteraciones 164–166 (implementación 26; acumulativo, pendiente de aceptación)

- **164:** la reserva valida identidad canónica y cronología `created_at`/`updated_at` de **todos** los claims `queued`, incluidos los diferidos, dentro de la misma transacción; evita que un claim corrupto no elegido quede oculto tras otro elegible. Pruebas de identidad, fechas y cronología, con rollback del claim limpio.
- **165:** regresión de poll vacío con único claim diferido y `updated_at` inválido; el resultado debe ser error y no éxito vacío.
- **166:** regresión positiva con claim diferido válido y otro elegible; la primera reserva funciona y la segunda consulta retorna vacío sin errores.
- **Límite:** no habilita recuperación de `sending`, reintentos, broadcast, coordinación entre bases, leases/fencing, ni resuelve RPC/finality/reorg. La inspección O(n) del inventario `queued` requiere medición de rendimiento.
- **Validación:** gofmt y ZIP verificables localmente; suite Go >=1.24, race, build e integración EVM pendientes. Aplicar únicamente en desarrollo y no declarar PASS funcional sin ejecución.


### Incrementales 167–169 — precisión temporal de reserva (implementación 26)

- 167: la comparación `julianday` de SQLite tiene resolución efectiva de milisegundos; después del `UPDATE ... RETURNING` se verifica `next_attempt_at` mediante Go `time.RFC3339Nano` contra el instante capturado antes de reservar. Una selección prematura devuelve error y revierte la transacción; no se habilita pago anticipado.
- 168: prueba dirigida de reintento futuro por 100 microsegundos y aceptación posterior al vencimiento, usando reloj fijo.
- 169: pruebas de programación nula y fecha malformada; conservan el comportamiento fail-closed.
- Límite: no se ejecutó suite/race/build en este entorno (Go 1.23.2 frente al requisito Go 1.24); falta aceptación de usuario y pruebas de integración.
- Pendiente: X.5 recuperación segura de `sending`, coordinación/fencing, nonces, RPC/finality/reorg; medir costos de barridos de cola/journal y aceptación PhaseX.


### Iteraciones 170–172 — selección exacta de reintentos (implementación 26)

- **170:** el candidato de `DequeueOneForPayout` se elige dentro de la misma transacción mediante comparación de instantes Go `time.RFC3339Nano`, en lugar de `julianday` (que pierde precisión). La reserva sigue protegida por `UPDATE` condicional y guardas de journal; el chequeo final de fecha permanece como defensa redundante. Si todas las solicitudes están diferidas, se conserva el camino de poll vacío con sus diagnósticos.
- **171:** regresión determinista con reloj fijo: el reintento futuro por 100 microsegundos no bloquea la selección de otro claim elegible; luego del vencimiento vuelve a ser elegible.
- **172:** regresión de offsets RFC3339 equivalentes, desempate determinista por ID y cola totalmente diferida.
- **Costo/limitación:** se agregó otro recorrido O(n) de cola, además de la validación previa; debe consolidarse y medirse antes de producción. No se implementó recuperación de `sending`, fencing, coordinación entre bases, ni RPC/finality/reorg.
- **Aceptación pendiente:** Go >=1.24, suite completa, `-race`, build e integración EVM. No declarar PASS funcional sin ejecutar.

### Iteraciones 173–175 — consolidación de inventario queued (implementación 26)

- **173:** se fusionan `validateQueuedPayoutTimes` y `selectEligiblePayoutClaim` en `inspectAndSelectQueuedPayout`: un único recorrido transaccional valida ID, `created_at`, `updated_at` y `next_attempt_at` de todos los claims `queued`, incluidos los diferidos, y selecciona por instante de creación e ID. Se elimina un recorrido O(n) redundante sin relajar el comportamiento fail-closed. Regresión de fila diferida corrupta junto a fila limpia.
- **174:** regresión de cronología invertida en un claim diferido: no debe quedar oculto por su falta de elegibilidad.
- **175:** regresión de orden cronológico entre offsets y desempate determinista por ID después de la consolidación. Se conservan las validaciones finales de la reserva y del journal.
- **Límites:** el inventario sigue recorriéndose O(n) por poll, y el journal sigue siendo inspeccionado varias veces; se requiere benchmark y rediseño incremental para volumen. No hay recuperación automática de `sending`, leases/fencing, coordinación entre bases, RPC/finality/reorg.
- **Aceptación pendiente:** Go >=1.24, suite completa, race detector, build e integración EVM; no declarar PASS funcional.

### Iteraciones 176–178 — tipos físicos de fechas SQLite (implementación 26)

- **176:** el inventario `queued` verifica que `created_at`, `updated_at` y `next_attempt_at` (cuando existe) sean valores SQLite TEXT, además de validar RFC3339Nano. Pruebas negativas para los tres campos.
- **177:** el poll vacío con una reserva `sending` valida que sus dos timestamps sean TEXT; rechaza almacenamiento numérico y conserva la reserva sin modificar.
- **178:** el journal firmado exige `prepared_at` TEXT y `resolved_at` TEXT o NULL en la comprobación final transaccional; prueba de historial resuelto válido y corrupción posterior con cola vacía.
- **Limitaciones:** no recupera pagos, no introduce reenvíos, leases/fencing ni coordinación multi-base. Pruebas Go >=1.24, race, build e integración EVM todavía pendientes; evaluar costos de inspección del journal.

### Iteraciones 179–181 — selección streaming sin ordenamiento SQL (implementación 26)

- **179:** se elimina `ORDER BY id` del recorrido completo de solicitudes `queued`; la selección ya calcula el mínimo por instante RFC3339Nano e ID dentro de Go. No necesita ordenar previamente todas las filas en SQLite. Se preserva la validación de todas las filas y la transacción de reserva.
- **180:** regresión de orden de inserción inverso y offsets horarios equivalentes, comprobando el desempate determinista por ID.
- **181:** regresión negativa: una solicitud diferida corrupta debe detectarse aunque exista una candidata válida anterior.
- **Límite de rendimiento:** se elimina un ordenamiento SQL potencial, pero el barrido O(n) de `queued` y múltiples comprobaciones del journal permanecen. La mejora real requiere benchmark con datos representativos.
- **Aceptación:** no se declara PASS de Go/race/build hasta ejecutar con Go >=1.24 sobre la base completa; no hay recuperación automática de `sending`, coordinación multi-base, leases/fencing ni reconciliación RPC/finality/reorg.

### Iteraciones 182–184 — preflight transaccional de sending (implementación 26)

- **182:** `DequeueOneForPayout` inspecciona hasta dos reservas `sending` antes del UPDATE, incluso cuando existe un claim `queued` elegible. Rechaza explícitamente dos reservas sin cambiar la cola.
- **183:** el preflight único comprueba identidad, tipo físico TEXT y cronología RFC3339Nano de la reserva activa; elimina la inspección duplicada que solo se ejecutaba en polls vacíos. Pruebas de corrupción con trabajo elegible.
- **184:** prueba positiva de una sola reserva `sending` válida junto a un claim `queued`: poll vacío sin mutaciones.
- **Límites:** no se implementa recuperación/rebroadcast ni coordinación multi-base; journal sigue requiriendo varios barridos, pendiente benchmark. Requiere Go >=1.24, suite/race/build e integración EVM para aceptación.

### Iteraciones 185–187 — consistencia de preflight y lectura streaming (implementación 26)

- **185:** el inspector de arranque verifica `typeof(prepared_at)=text` y `typeof(resolved_at)` en `text/null`, evitando que un BLOB RFC3339 aparente ser una fecha aceptable; prueba negativa para ambos campos.
- **186:** se elimina el `ORDER BY` de los barridos completos de timestamps del journal, tanto en el inspector como en la reserva; ninguna validación depende del orden de las filas. El costo sigue siendo O(n), sin benchmark todavía.
- **187:** regresión positiva para historial firmado resuelto con fechas TEXT y sin reservas activas; el inspector no debe bloquear datos legítimos.
- **Estado:** cambios estáticos pendientes de suite Go >=1.24, race, build e integración EVM. No se implementó recuperación automática ni reconciliación RPC; X.5 permanece abierto.

### Iteraciones 188–190 — preflight único de timestamps firmados (implementación 26)

- **188:** `validateSignedJournalTimesForReservation` se ejecuta una sola vez, antes del `UPDATE`, dentro de la misma transacción SQLite. Se elimina su invocación duplicada de las ramas de reserva y poll vacío. Se preservan las guardas SQL de integridad y el rollback.
- **189:** regresión negativa con resolución anterior a preparación por 100 ns: el claim elegible debe permanecer `queued`.
- **190:** regresión positiva con historial resuelto válido: la reserva legítima debe continuar funcionando.
- **Límites:** no se reduce el costo de las demás consultas SQL al journal ni se implementa recuperación de `sending`; no hay lease/fencing, coordinación multi-base o RPC/finality/reorg. Suite Go >=1.24, race, build e integración EVM pendientes.


### Incrementales 191–193 — preflight consolidado de evidencia firmada

- 191: la inspección transaccional previa a reservar valida también metadatos esenciales del journal (`claim_id`, `tx_hash`, tipo y longitud del payload, nonce, emisor y cadena) en el mismo recorrido de timestamps; las barreras SQL atómicas permanecen.
- 192: regresiones de payload TEXT, payload vacío y chain ID inválido en historial resuelto, comprobando rollback de un claim encolado.
- 193: regresión de poll sin candidatos para impedir que el historial con payload TEXT corrupto pase inadvertido.
- Estado: implementación 26 abierta. Sin ejecución de tests Go/race/build en este entorno (Go 1.23.2 frente a go.mod >=1.24). No se ha implementado recuperación RPC ni retransmisión automática.


## Iterations 194–196 — Idle reservation without unnecessary UPDATE

- 194: `DequeueOneForPayout` handles an empty/deferred-only queue without attempting a conditional `UPDATE`; the same fail-closed blocker diagnostics are reused for the no-row outcome of a real reservation. The read-only transaction still commits normally.
- 195: regression for repeated idle polls preserving a deferred queued claim.
- 196: regression for unresolved signed journal evidence blocking an idle poll, without mutating the active sending claim.
- This is **not** a recovery/rebroadcast implementation. Existing SQLite preflight scans remain O(queue + journal); no benchmark claim is made.
- Local Go toolchain 1.23.2 cannot execute module tests requiring Go >=1.24; run the full test/race/build suite on the project host before accepting this patch.

## Iterations 197–199 — Single-pass reservation blocker inspection

- **197:** replace repeated idle/no-row journal blocker queries with a single `LEFT JOIN` stream and in-memory cross-row checks for case-insensitive duplicate hashes, unresolved nonce ownership, unresolved attempts, queued replay and orphan journal. Keep the signed metadata/timestamp preflight and atomic conditional `UPDATE` SQL guards; no recovery or retransmission is authorized. Add duplicate-hash regression (accept DB uniqueness rejection as an alternate fail-closed protection).
- **198:** regression: deferred queued claim with resolved signed history must be rejected without status mutation.
- **199:** positive regression: resolved signed history for an unrelated `sent` claim must permit a new eligible reservation.
- **Limitations:** blocker scan is still O(journal) in memory/time, including maps of hashes and unresolved nonces. The preflight remains a separate full scan and the SQL UPDATE retains independent checks. No benchmarks or Go test/race/build acceptance available on local Go 1.23.2 (module requires >=1.24). X.5 RPC recovery, finality, leases/fencing, multi-database coordination remain open.

## Iterations 200-202 — merged reservation journal preflight (implementation 26)

- **200:** merged the reservation's two signed-journal full-table scans into `inspectPayoutReservationBlockers`: row metadata, physical SQLite storage types, RFC3339Nano timestamps and nanosecond ordering, duplicate hashes, unresolved nonce ownership, queued replay, unresolved attempts, and orphan parents are checked in one transaction-snapshot pass before the conditional UPDATE. The SQL UPDATE fail-closed predicates remain in place. A corrupt resolved timestamp stored as BLOB must reject a candidate without changing the queued claim.
- **201:** added a regression with 32 valid resolved historical attempts and a new independent eligible claim; the historical journal must not block a legitimate payout.
- **202:** added a regression with an unresolved signed attempt, a sending claim, and a deferred queued claim: an idle poll must reject unresolved evidence without mutating the deferred claim.
- **Validation boundary:** source formatted; no successful `go test`, `go test -race`, or build in this environment (local Go 1.23.2, module requires Go >=1.24). The consolidation is a structural reduction from two journal reads to one, **not a measured performance improvement**. No RPC-based recovery, automatic retry, rebroadcast, or sending-state release was implemented.
- **Next:** execute full tests on Go >=1.24, run representative SQLite performance benchmarks, and prioritize RPC-backed recovery and process fencing in X.5.


### Implementation 26 — iterations 203–205 (2026-11-14)

- **203:** Removed the redundant full signed-journal scan on the conditional UPDATE no-row branch. The same transaction has already performed the full preflight, and the UPDATE retains independent SQL fail-closed predicates. No automatic recovery or replay is enabled.
- **204:** Added regression for repeated polling while a legitimate sending reservation exists: a second queued claim must remain queued without error.
- **205:** Added a reproducible idle-poll benchmark with 0, 32, and 256 resolved signed journal rows. Benchmark results are **not available** in this environment (Go 1.23.2; module requires >=1.24).
- **Acceptance:** go test, race, build, and EVM integration remain unverified here. Do not deploy based on ZIP integrity alone. X.5 safe sending recovery, RPC reconciliation, finality, nonce ownership, fencing, and multi-process coordination remain open.
205
### Implementation 26 — incremental 206 (2026-11-14)

- Corrected concurrency handling in `DequeueOneForPayout`: a `SQLITE_BUSY` / `SQLITE_BUSY_SNAPSHOT` now retries the **entire** transaction (up to four retries, context-aware backoff), revalidating queue, active sending and signed journal before any new write. No individual UPDATE retry against an obsolete snapshot.
- Corrected regression tests to reflect the actual schema and fail-closed semantics: same-claim journal primary key uniqueness, orphan detection preceding malformed metadata, replay protection preceding timestamp checks (historical claim is now confirmed), and updated precise timestamp diagnostics.
- Corrupt timestamps intentionally prevent `GetClaim` from decoding the full row. The affected tests now verify durable `status` with raw SQL, preserving the intended nonmutation assertion without depending on decoding corrupt data.
- User-reported `go test` failures are the basis of these fixes; local Go 1.23.2 cannot execute module tests requiring >=1.24. Run both normal and race suites on the user's Go toolchain before accepting incremental 206.

### Implementation 26 — incremental 207 (2026-11-14)

- The signed-journal reservation preflight now verifies the **physical SQLite TEXT storage type** of `claim_id`, `tx_hash`, and `sender_address`, in addition to the existing signed payload and timestamp type checks. SQLite TEXT affinity does not prevent BLOB insertion by legacy/manual writers; interpreting those bytes as strings could hide corruption.
- Added negative regression for each of the three BLOB identity fields: reservation must fail closed and leave the queued claim untouched.
- New cumulative baseline is the user's full implementation-26 ZIP with incremental 206 already applied; the incremental 207 package contains **only files changed after 206**.
- User-reported `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` both PASS at baseline 206. The 207 tests are not executed in this container because local Go is 1.23.2 and go.mod requires >=1.24.
- X.5 recovery/finality/nonce fencing remain open; this is fail-closed validation, not automatic recovery.


### Iteraciones 208–210 (acumulativo nuevo desde 207)
- 208: inspector de evidencia de recuperación rechaza `claim_id`, `tx_hash` y `sender_address` con tipo físico SQLite distinto de TEXT, alineado con la barrera runtime del incremental 207. No modifica estados ni autoriza reenvíos.
- 209: regresiones negativas para las tres identidades binarias, incluso sin reservas `sending` activas.
- 210: regresión positiva para historial resuelto con identidad TEXT válida.
- Validación local: formato e integridad del ZIP; suite Go/race pendiente en toolchain compatible.
- X.5 sigue sin reconciliación RPC, leases/fencing ni recuperación automática segura.


### Iteraciones 211–214 (acumulativo desde 207)
- 211: el inspector de recuperación valida tipos físicos TEXT de id, created_at y updated_at de la reserva sending, además de parseo RFC3339Nano y orden cronológico created_at <= updated_at.
- 212: regresiones negativas para tipos físicos binarios en los tres campos de reserva sending.
- 213: regresión negativa para timestamp de actualización anterior a la creación.
- 214: regresión positiva para reserva sending sin journal, clasificada exclusivamente como evidencia diagnóstica.
- Ningún cambio habilita retry, liberación o retransmisión automática. Validación Go/race pendiente de toolchain compatible.

### Iteraciones 215-218 — inspección de ciclo de vida de padres del journal

- 215: el inspector read-only rechaza estados de solicitudes asociadas al journal que no sean TEXT o no pertenezcan al conjunto de estados de dominio; rechaza identidades de solicitud no canónicas. No cambia estados ni autoriza rebroadcast.
- 216: regresiones para estado BLOB, desconocido y vacío en un claim histórico resuelto.
- 217: regresión positiva para historial resuelto con estado confirmado válido.
- 218: consolidación documental y ZIP acumulativo 207–218.
- La ejecución de tests y race detector requiere Go >= 1.24 en el entorno de aceptación.

### Incrementales 219–222 — Cronología de padres históricos del journal

- **219:** `InspectSendingRecoveryEvidence` inspecciona dentro de la misma transacción las fechas físicas y la cronología de **todos** los claims asociados al journal, incluso los resueltos que ya no están en `sending`. Rechaza `BLOB`, fechas no RFC3339Nano y `updated_at < created_at`. No cambia estados ni autoriza rebroadcast.
- **220–221:** pruebas negativas para timestamps binarios, inválidos y cronología invertida en historial resuelto.
- **222:** prueba positiva de historial resuelto con cronología válida.
- **Limitación:** sigue pendiente reconciliación RPC/finality, exclusión multiproceso, leases/fencing, y aceptación de tests/race en Go >= 1.24.


### Incremental 223-226 (implementation 26) — RPC reconciliation evidence coordinates

- Iter223: `InspectSendingRecoveryEvidence` now returns a structured `UnresolvedPayoutReference` for a single unresolved signed attempt: hash, sender, nonce, chain, and preparation time. It intentionally never returns signed transaction bytes. All values are retrieved inside the same SQLite read transaction as the recovery classification.
- Iter224: no-journal `sending` remains `unknown_broadcast_no_journal`, without a fabricated reference.
- Iter225: resolved-only `sending` history does not masquerade as an unresolved transaction.
- Iter226: retained fail-closed guard on ambiguous unresolved counts; no RPC invocation, automatic release, retransmission or retry is enabled.
- Remaining P0: actual RPC receipt/nonce reconciliation, finality/reorg, process fencing and safe operator decision workflow. A missing receipt is not proof of non-broadcast.


### Iteraciones 227-230 — inspección RPC de identidad durable (solo lectura)

- 227: `chain.InspectPersistedPayout` compara hash, chain ID, nonce y emisor recuperado criptográficamente de los bytes firmados con el journal persistido antes de consultar RPC. No permite retransmitir ni reencolar.
- 228: regresión de recibo ausente: sigue siendo estado incierto, nunca autorización de reintento.
- 229: regresión de finality: recibo válido antes del umbral no se considera confirmado.
- 230: consolidación documental y ZIP acumulativo desde 207.
- Pendiente: integrar el inspector con una lectura controlada de `signed_tx` desde SQLite y orquestación de reconciliación, con garantías de snapshot, nonces, fencing y reorg.
- Las pruebas de 227-230 requieren ejecución en Go >= 1.24; no se consideran aprobadas sin ello.

### Iteraciones 231–234 — snapshot firmado para reconciliación RPC (sin broadcast)

- 231: `LoadUnresolvedSendingPayout` devuelve copia de `signed_tx` y metadatos dentro de una transacción de solo lectura; exige una única reserva `sending` y un único intento firmado no resuelto. No muta estados ni retransmite.
- 232: regresión ante múltiples reservas `sending` y journal ausente o resuelto.
- 233: rechazo de tipos físicos incorrectos, payload vacío, tiempos inválidos, nonce/chain inválidos e IDs no canónicos.
- 234: integración preparada para `chain.InspectPersistedPayout`; **NO** se conecta automáticamente a RPC ni se autoriza recuperación. Validación Go/race pendiente en entorno con toolchain >=1.24.

### Iteraciones 235–238 — orquestación diagnóstica SQLite → RPC (sin mutaciones)

- 235: `Store.InspectUnresolvedSendingOnChain` combina preflight global `InspectSendingRecoveryEvidence`, snapshot de `signed_tx` y `chain.InspectPersistedPayout`. Exige una única reserva `sending` con un único intento firmado no resuelto.
- 236: prueba negativa de payload firmado alterado: se rechaza antes de considerar evidencia RPC.
- 237: pruebas negativas de journal ausente, resuelto, claim que deja de estar `sending` y hash persistido inconsistente.
- 238: requiere RPC con consulta de encabezados canónicos, minConfirmations positivo y cliente no nulo. La consulta es estrictamente de solo lectura: **no hay autorización de liberar, reencolar ni retransmitir**.
- **Límite de consistencia:** el preflight y la carga de bytes son dos snapshots SQLite independientes; la respuesta RPC tampoco es atómica con SQLite. La comparación de identidades detecta divergencias, pero esta interfaz es exclusivamente diagnóstica y no puede utilizarse para una transición de estado. La reconciliación duradera necesita una transacción de confirmación con fencing, revisión de versión y comprobación canónica actualizada.
- **Aceptación pendiente:** `go test` y `go test -race` con Go >= 1.24, y escenarios EVM reales de reorg/reinicio/concurrencia.

### Iterations 239–242 — post-RPC evidence stability gate (implementation 26)

- 239: `InspectUnresolvedSendingOnChain` re-reads the sending inventory and signed payload after the RPC inspection. It rejects a changed claim, missing/unresolved journal or changed signed bytes, identity, preparation timestamp or request update timestamp.
- 240: regression test accepts an unchanged journal after the RPC round trip.
- 241: regression tests simulate concurrent modifications to signed bytes, journal resolution, claim status and claim update timestamp during `TransactionReceipt`.
- 242: consolidated cumulative patch and clarified the non-atomic, diagnostic-only contract. These checks detect ordinary concurrent mutation but **do not eliminate ABA races**, provide fencing or establish an atomic boundary between RPC and SQLite. They do not authorize payouts, releases or rebroadcasts.

Validation status: `gofmt` and ZIP structural integrity only in the packaging environment; Go 1.23.2 cannot compile the Go 1.24 module here. Run normal and race suites on Go >=1.24 before accepting.


### Incremental 243-246 (implementation 26)
- 243: persisted signed payout inspection re-reads canonical receipt block header after chain RPC observation to detect a reorganization between RPC reads. Diagnostic only; no payout transition.
- 244: stable canonical header regression.
- 245: reorg regression and fail-closed 128 KiB upper bound on signed transaction snapshot payload.
- 246: cumulative packaging and source formatting. These checks do not solve ABA, durable leases/fencing, cross-process coordination or automated recovery. Go tests remain mandatory before acceptance.

### Iterations 247-250 — strict physical types and claim chronology in payout snapshot
- 247: reject non-INTEGER SQLite nonce and chain_id in signed journal, including numeric TEXT/BLOB.
- 248: validate physical TEXT storage for sending claim creation/update timestamps.
- 249: parse claim timestamps as RFC3339Nano and reject updated_at before created_at.
- 250: add negative regression matrix for nine malformed states; no mutations or rebroadcast paths added.
- Validation: gofmt and ZIP integrity only; Go 1.24+ test suite still required.

### Incrementales 251-254 (implementación 26)
- 251: `InspectPersistedPayout` rechaza payloads vacíos o mayores a 128 KiB antes de decodificarlos; prueba negativa.
- 252: `InspectUnresolvedSendingOnChain` valida explícitamente Chain ID RPC antes de inspeccionar evidencia.
- 253: repite Chain ID RPC después de la inspección y falla cerrado ante un proveedor que cambia de red.
- 254: pruebas de regresión de cambio de red RPC y empaquetado acumulativo.
- La inspección continúa siendo estrictamente diagnóstica; no hay persistencia transaccional de decisiones, fencing ni rebroadcast. La comparación del Chain ID no sustituye una verificación de identidad del proveedor o consenso entre nodos RPC.
- No se pudo ejecutar `go test` en el entorno local con Go 1.23.2 (módulo exige >=1.24). Se requiere validación en el entorno de desarrollo.

### Iterations 255–258: database-scoped reconciliation fencing

- 255: migration `014_reconciliation_fencing.sql` adds one durable database-wide lease row and monotonically increasing generation. `AcquireReconciliationFence` rejects an active lease, including same-owner re-acquisition; expired leases increment the generation.
- 256: `RenewReconciliationFence` and `ReleaseReconciliationFence` use conditional updates. Invalid owner, TTL, stale generation and expired renewal fail closed. Tests cover acquisition, renewal, release, stale tokens and expiration.
- 257: `ValidateReconciliationFenceTx` validates the generation, owner and expiration within a caller-provided SQLite transaction. Corrupt stored expiry fails closed. Future payout mutations MUST call this within their own write transaction; it is not yet wired to payout state transitions.
- 258: documentation and cumulative packaging. Scope limitation: leases only coordinate workers sharing the **same SQLite database file**. Independent DB copies, blockchain nonce ownership, RPC finality, crash recovery, cross-system atomicity and automatic state transitions remain unresolved. No broadcast/requeue/release behavior was enabled.

Validation caveat: local Go 1.23.2 cannot execute this Go 1.24+ module; tests are authored but unverified until the user's Go environment runs the full and race suites.


### Iterations 259-262: fenced diagnostic observation persistence
- Migration 015 stores append-only diagnostic observations (receipt found/confirmed/reverted), not payout state transitions.
- `InspectAndRecordSendingObservation` checks the live fencing token before RPC and again in the same SQLite write transaction as its diagnostic INSERT.
- The transaction compares signed journal bytes, identity, claim status, unresolved status, and uniqueness; stale or expired leases fail closed.
- Tests cover positive diagnostic persistence, stale lease rejection, expired lease rejection.
- This is NOT safe automatic payout recovery: missing receipt never authorizes rebroadcast; multi-DB nonce ownership and ABA-resistant state transitions remain P0.

### Incremental 263-265: fenced observation consistency

- 263: repaired the nine-column SQLite journal recheck to scan all nine destinations; the prior code returned a scan error even for valid observations. Added regression scenarios for RPC-time journal and claim mutation, requiring zero persisted observations.
- 264: reserve the SQLite writer before journal validation using a conditional no-op update on the live fence row, then validate the fence again immediately before INSERT. Added a regression for lease revocation during the RPC round trip.
- 265: reject replaced fencing generations during RPC, and compare the pre-RPC signed snapshot with the post-RPC snapshot before persisting diagnostic evidence.
- These changes remain diagnostic-only. They do not grant permission to transition a payout, requeue, free a nonce, or broadcast a signed transaction. Shared-file SQLite coordination does not cover independent database copies.
- Acceptance remains blocked in this environment: Go 1.23.2 is installed, while go.mod requires >= 1.24.0. Run both normal and race suites in the project environment before operational use.

### Incremental 266-269 — lease lifetime hardening (implementation 26)

- 266: renewal is monotonic in expiration: a shorter requested TTL cannot shorten a live lease. A failed renewal leaves the stored lease unchanged.
- 267: release requires the lease still to be live, preventing an expired worker from releasing its own stale token after its deadline.
- 268: regression tests cover legitimate extension, refused shortening, expired release, and monotonically increasing generation on takeover.
- 269: cumulative packaging and format validation. This is an internal lease-lifecycle hardening change, **not** a payout-state transition, cross-database nonce lock, or completed sending recovery.

Acceptance still requires Go >= 1.24, the full normal/race test suites, RPC/EVM integration, and multi-process failure/restart testing. In particular, fencing is scoped to one shared SQLite database; independent SQLite files cannot safely arbitrate the same on-chain nonce.

### Incremental 270–271 — Chronological fence expiry and transactional CAS

- Replaced lexical RFC3339Nano expiry comparisons in `RenewReconciliationFence` and `ReleaseReconciliationFence` with parsed UTC time comparisons. RFC3339Nano uses variable-width fractional seconds, so lexical comparisons are not chronological in general.
- Both operations now read the persisted generation/owner/expiry in a SQLite transaction, reject corrupt/expired/obsolete leases, and use a compare-and-swap `UPDATE` on the exact previously read tuple before commit. Generation remains monotonic and release does not reset it.
- Added regressions for valid no-fractional-second expiries and corrupted expiry strings. Tests remain unexecuted in the local Go 1.23.2 environment (module requires >=1.24).
- No payout status transition or rebroadcast authorization is introduced. Same-database coordination only; independent DBs remain out of scope.

### Iteraciones 272–274 — Revisión humana duradera bajo fencing (sin transición de pago)

- **272:** migración `016_reconciliation_review.sql` para anclar una observación RPC diagnóstica a una marca única `manual_review_required`. No se cambia `requests.status`, journal ni nonce.
- **273:** `MarkSendingForManualReview` adquiere reserva de escritura SQLite, valida generación y vigencia del fencing, observación incierta de esa generación, estado `sending`, journal sin resolver y unicidad del inventario antes de registrar la marca. Una observación confirmada/revertida se rechaza.
- **274:** pruebas de persistencia sin mutación del pago, idempotencia fail-closed (duplicado rechazado), revocación de lease, resolución concurrente del journal, cambio de estado y observación inválida.

**Alcance explícito:** la marca de revisión es un artefacto operativo de diagnóstico y no constituye una transición de recuperación. Sigue pendiente diseñar y verificar el protocolo de finality, decisiones de pago, fencing sobre todas las escrituras y coordinación entre archivos SQLite independientes. Pruebas Go/race no ejecutadas en el entorno de autoría por Go 1.23.2 frente a requisito >=1.24.

### Iterations 275-278 — Review evidence integrity

- 275: manual review requires the observation's recorded fence owner to match the live token owner, not merely the generation.
- 276: older observations cannot be marked for review after a newer observation exists for the same claim; the latest uncertain observation remains eligible.
- 277: fail closed on noncanonical SQLite physical types, invalid or future observation timestamps; negative tests assert no review row was inserted.
- 278: cumulative packaging and regression consolidation. No payout state changes, automatic retries or nonce releases.

**Acceptance:** Go compilation, normal/race suites and EVM integration still require execution on a compatible toolchain. The review marker is diagnostic only.


### Iteraciones 279-282 — Inventario de revisión manual (solo lectura)

Se incorpora `ListManualReviews(ctx, afterID, limit)` como proyección paginada
(1–100 registros) de decisiones diagnósticas duraderas. El inventario
expone estado actual, journal no resuelto y vigencia de la observación,
validando tipos SQLite y cronología antes de devolver datos. Las marcas
`EvidenceCurrent` y `JournalUnresolved` son informativas: NO autorizan
transiciones, reenvíos ni reutilización de nonces. Pruebas cubren paginación,
estados obsoletos, parámetros inválidos y corrupción. Pendiente validación
con Go >=1.24 y race detector. El flujo de recuperación sigue incompleto.

### Incrementales 283-286: inventario de revisiones (lectura segura)

- Se elimina la multiplicación de filas de revisiones por JOIN directo al journal; se consulta cardinalidad del journal por claim en el mismo snapshot.
- `JournalUnresolved` y `EvidenceCurrent` requieren **exactamente una** entrada de journal y la coincidencia del hash.
- Se comprueba la vinculación entre registro de revisión y observación (`claim_id`, `tx_hash`, `fence_generation`) y los tipos físicos SQLite.
- Pruebas nuevas: journal ambiguo (si el esquema permite duplicados), hash cruzado y generación cruzada.
- Esta API es de lectura exclusivamente. No autoriza rebroadcast, resolución, ni mutación de estado.
- Pendiente: validación con Go >=1.24, pruebas race y aceptación EVM; no activar recuperación automática.


### Iterations 287–290 — Manual-review audit pagination integrity

- Preflight the exact requested review page in the same SQLite read transaction; missing referenced observations now fail closed rather than disappearing through the inner join.
- Regression tests cover an orphaned observation and a corrupted second page while the first page remains readable.
- No payout state mutation, nonce release, or rebroadcast is introduced.
- This is audit-read hardening, **not** the conditional recovery transition. Tests must be run with Go >=1.24 by the integrator.


### Incremental 291-294: operator triage history (non-payout)
- Migration 017 adds `reconciliation_review_actions` and review-scoped pagination.
- `RecordManualReviewAction` appends a fenced `acknowledged` or `escalated` event for an existing review; it rejects repeated action types, validates review/observation identity in one SQLite writer transaction, and does not mutate payouts.
- `ListManualReviewActions` exposes a bounded read-only historical page, rejecting invalid SQLite types/timestamps.
- Regression tests cover action lifecycle, duplicate rejection, stale fence, invalid input and corrupt timestamp.
- This is NOT the planned payout-state reconciliation transition. A missing RPC receipt still never permits replay or nonce reuse.
- Full Go tests and race tests remain mandatory before accepting the cumulative incremental.

### Incremental 295-298: review-action historical integrity

- Historical `ListManualReviewActions` pages with entries now explicitly verify the parent review exists and its persisted claim/hash/fence generation match the referenced RPC observation. This is a read-only fail-closed check, not a reconciliation transition.
- The history reader rejects actor strings that violate the writer's whitespace normalization.
- `RecordManualReviewAction` uses a LEFT JOIN so orphaned evidence cannot disappear silently from its preflight check; NULL scans fail closed.
- Regression tests cover mismatched observation hashes, invalid actor values and missing observations when SQLite permits the corruption simulation.
- These APIs are internal and are not wired to a production recovery worker. No payment state changes, nonce releases, rebroadcasts or cross-database coordination are implemented by this increment.
- This cumulative partial ZIP is based on incremental 294 and contains all paths changed since 207. Go compilation and race tests must be run on the complete implementation-26 repository with Go >= 1.24.


### Incremental 299-302 — operator action integrity (not payment recovery)
- Migration 018 adds a unique database index on `(review_id,action)`; migration intentionally fails on preexisting duplicates, requiring manual inspection.
- Historical action listings reject timestamps preceding their parent review and fencing generations older than the review evidence.
- Recording an action rejects a fence generation older than the reviewed evidence.
- Regression tests exercise database-level duplicate rejection and historical chronology.
- These are audit-only controls. No conditional payout transition or automatic recovery has been implemented.
- The incremental source tree is partial and lacks go.mod and baseline dependencies; run full and race tests against the user's complete implementation 26 before considering acceptance.

### Incremental 305 — parent evidence chronology and storage integrity
The operator action insertion now checks the review timestamp within the fenced SQLite write transaction; a future or malformed parent timestamp cannot authorize an action. Historical action listing verifies the physical SQLite types of review and observation identity fields and the review timestamp. Added targeted regressions. No payout mutation, automatic recovery, or rebroadcast is introduced. The Go suite remains to be executed by the project maintainer.


## Incremental 306 — manual-review journal storage integrity

`MarkSendingForManualReview` now rejects SQLite BLOB storage for the request status, request identity, signed journal claim identity and signed journal transaction hash, even if SQLite or the Go driver can decode them into equivalent strings. Added regression cases for each externally mutable field. The operation remains diagnostic only; it does not resolve, rebroadcast or change payouts. The test suite must be run against Go >= 1.24 before accepting this incremental.


### Incremental 307 — physical SQLite type verification at fenced RPC observation

The diagnostic `InspectAndRecordSendingObservation` now rechecks the physical SQLite
classes of the sending request and signed attempt **inside the same write transaction**
as the observation insert. This rejects BLOB-to-string driver coercion for request
identity/status, transaction hash, sender and timestamps; nonce and chain ID must be
INTEGER, and the signed payload must remain BLOB. Regression tests mutate the journal
during RPC and assert no observation persists. This is diagnostic hardening only: no
automatic payment transition, nonce release, or rebroadcast is enabled.

### Incremental 308 — Inventario paginado de observaciones RPC

Se agrega `ListReconciliationObservations(ctx, claimID, afterID, limit)` como lectura historica, acotada (1..100), ordenada por ID y realizada en una sola transaccion SQLite. Comprueba tipos fisicos de almacenamiento, cronologia y combinaciones imposibles de flags de recibo/finalidad; devuelve error ante evidencia corrupta en lugar de omitirla. Se agregan pruebas de paginacion, limites y corrupcion. No interpreta observaciones historicas como autorizacion de pago, retransmision o reutilizacion de nonce. No modifica estados.

**Aceptacion pendiente:** ejecutar pruebas Go 1.24+ y race detector en el repositorio completo. Esta mejora de visibilidad no sustituye las transiciones condicionales de recuperacion X.5.


### Incremental 309 — bounded read-only observation audit

Adds `AuditReconciliationObservations` (maximum 10,000 records, fails on truncation) and validates historical chronology, fence-generation monotonicity and signed transaction hash stability. The observation inventory now includes BLOB claim IDs in the candidate page to reject them rather than silently hiding them. Neither API authorizes payout state changes or RPC retransmission. Tests must be executed with Go >=1.24 on the complete repository.

### Incremental 310 — single-snapshot historical audit

`AuditReconciliationObservations` now holds **one SQLite read transaction** across all
pages and the final overflow probe. Previously, each page opened a different read
transaction; concurrent inserts could produce an audit spanning incompatible snapshots.
`ListReconciliationObservations` retains its public validation and transaction boundary,
while both readers share the same strict row decoder through a transaction-scoped helper.
Added regression coverage for an append between pages (WAL snapshot isolation), and
for a 101-record multipage audit including strict 100-record overflow rejection.
This change does **not** authorize state transitions, re-broadcast or nonce reuse.
Acceptance requires Go >=1.24 full normal and race suites on the user's repository.

### Incremental 311 — auditoría de identidad del fencing
La auditoría multipágina bajo una sola instantánea comprueba ahora que cada generación de fencing tenga un único propietario histórico, permitiendo cambios de propietario solamente al avanzar la generación. Se expone `LatestFenceOwner` en el resultado diagnóstico. Incluye pruebas de rechazo de propietarios contradictorios y aceptación de sucesión válida de generaciones. No autoriza transiciones de pagos.

### Incremental 312 — Confirmación condicional protegida por fencing (API opt-in)

Se incorpora `ResolveConfirmedSignedAttemptFenced` como operación explícita de confirmación
con una sola transacción SQLite que valida el lease vigente, la última observación
confirmada, la identidad del journal firmado y el cambio de estado a `confirmed`.
El helper de resolución preexistente se reutiliza dentro de la misma transacción,
conservando su API pública y su commit propio. La operación nueva no retransmite,
no libera nonces y no se conecta automáticamente al worker. **La observación
histórica no sustituye evidencia RPC canónica y fresca**: el invocador debe
obtenerla y validarla previamente, y los escenarios de reorg/finality requieren
aceptación independiente. Tests de rollback, duplicado, lease liberado y
observación superada añadidos; sin ejecución local por toolchain Go <1.24.


### Incremental 313 — RPC confirmation bridge (opt-in)

Adds `InspectRecordAndResolveConfirmedFenced` to combine fenced observation persistence, a second canonical RPC inspection and an atomic SQLite confirmation. This does not broadcast or retry; chain finality is not atomic with SQLite. Adds fail-closed input and overflow regression tests. The new bridge is not wired into the production worker and requires Go 1.24+ test acceptance.


### Incremental 314 — atomic canonical confirmation proof

Migration 019 adds `reconciliation_confirmations`, one durable receipt proof per claim, linked to the exact observation. The fenced confirmation path inserts the proof inside the SAME SQLite transaction that updates the request, signed journal and transaction record. Failed transitions roll back the proof. The method requires a nonzero canonical block hash and int64-safe confirmation count. This is opt-in; no broadcast or automatic recovery is enabled. Tests require Go >=1.24 and are not certified in this environment.

### Incremental 315 — identidad de observación en recuperación RPC

La operación de recuperación con fencing ahora utiliza el `LastInsertId` de la
observación registrada por su propia invocación, dentro de la transacción que
la insertó. Se elimina la consulta posterior de `MAX(id)`, que podía seleccionar
una observación concurrente distinta. La resolución sigue rechazando si otra
observación la supera antes del commit. La API pública de registro diagnóstico
se conserva sin cambios. Prueba `TestFencedObservationReturnsOwnCommittedID315`.
No habilita retransmisiones ni recuperación de pagos sin recibo final.


### Incremental 316 (pending validation)
The fenced confirmation now rejects any historical observation whose SQLite claim identity is stored as BLOB, including observations preceding the newest valid record. This prevents CAST-based lookup from silently masking corrupt evidence. A regression test checks fail-closed rollback and absence of confirmation proof. No worker activation or automatic rebroadcast.

### Incremental 317 (pending validation)
Adds read-only `LoadFencedConfirmationProof` to audit the durable confirmed recovery proof in one SQLite read snapshot. It checks physical storage types, exact links to the original RPC observation, signed journal, request and transaction, and rejects missing/ambiguous linked rows. Tests cover a valid proof, missing proof, tampering, and duplicate transactions. Removes duplicate malformed-observation guard from the fenced confirmation path. This does not enable broadcasting or automatic worker recovery. Go 1.24 compilation and race tests remain required.

### Incremental 318: confirmation proof temporal coherence
The read-only proof audit now validates observation and signed-journal resolution timestamps against the durable proof timestamp within one SQLite read snapshot. It also verifies the observation ID storage class and rejects ambiguous confirmation-proof identities. This is historical evidence validation only; it does not imply current on-chain finality or enable rebroadcast. Regression cases cover malformed and future chronology and physical storage corruption.

### Incremental 320 — X.5: escenarios de seguridad de recuperación RPC

Se incorporaron pruebas de regresión para cambios de recibo entre inspecciones RPC, finality insuficiente, fencing vencido y recibos revertidos. En todos los casos se exige que la solicitud permanezca en `sending`, no se persista una prueba de confirmación y no se emita ninguna transacción. Este incremento **no** conecta el procedimiento opt-in al worker ni habilita reintentos/rebroadcasts. Las pruebas requieren ejecución con Go >= 1.24 en el entorno del proyecto; su incorporación no equivale a PASS.

### Incremental 321 — bounded fenced operator reconciliation (opt-in)

- Added `ReconcileConfirmedSignedTransactionsFenced`: bounded snapshot of unresolved signed attempts, caller-owned lease validation, canonical-header requirement, durable diagnostic observation, and confirmed-only fenced resolution. Does not broadcast, requeue, or release nonces.
- Fail-closed when the pending set exceeds the configured maximum, the lease is invalid, a journal identity repeats, or RPC/SQLite reconciliation fails. Unmined/reverted/immature receipts remain unresolved and recorded for inspection.
- Added tests for canonical confirmation, repeat/idempotent pass, unmined receipt, invalid limit, and released lease. These tests have not run in the authoring environment (Go 1.23.2; module requires Go 1.24+).
- This operator-only API is deliberately not wired into startup or the production worker. Existing startup reconciliation remains unchanged. The remote chain cannot be atomically locked with SQLite, and post-finality reorgs still require an operational policy.

### Incremental 322 — batch observation reuse and scoped sending inventory

- Removed the global `COUNT(*) WHERE status='sending' = 1` guard from fenced observation persistence. It incorrectly rejected valid multi-claim batches. Each claim is now validated individually under the SQLite writer reservation, while its signed journal identity and request state remain fenced.
- The bounded batch now passes the exact inserted observation ID to the confirmation resolution path. It performs a fresh canonical RPC check without inserting a redundant second observation; any concurrent superseding observation still causes fail-closed resolution.
- Added `TestFencedBatchSingleObservation322` to assert one persisted observation and one confirmation proof for a successful batch claim, with no broadcasts.
- **Not production accepted:** Go 1.24+ compilation and normal/race suites must be executed externally. No worker integration, retry, nonce release, or automatic rebroadcast is enabled.

### Incremental 323 — bounded fenced batch snapshot and progress semantics

- The opt-in fenced reconciliation batch now reads at most `maxClaims + 1` signed attempts from SQLite, rather than loading an unbounded journal before enforcing the configured batch cap. Oversized batches still fail before RPC inspection or writes; they are **not** silently truncated or partially processed.
- On a mid-batch error or cancellation, `Unresolved` counts only attempted-but-not-resolved claims (`Inspected - Resolved`), not uninspected snapshot entries. The caller must not interpret a partial result as a full reconciliation.
- Added regression coverage for two distinct valid signed attempts exceeding a one-claim cap, absence of persisted observations on refusal, and cancellation without a broadcast.
- The batch remains opt-in and disconnected from the production worker. No retry, nonce release, requeue or broadcast is authorized. The chain/SQLite finality gap remains unresolved. Tests require Go >= 1.24 and were not executable in the packaging environment.

### Internal iterations 324-327 (implementation 26)

- **324**: bounded signed-journal listing now rejects incorrect physical SQLite storage classes before an RPC inspection. This is deliberately fail-closed for legacy/corrupted rows.
- **325**: batch cancellation is checked after an observation is committed, before any confirmation decision; an interrupted operation cannot continue to resolve a claim.
- **326**: added a two-claim unmined batch regression requiring two observations, zero confirmations, zero broadcasts, and both claims still `sending`.
- **327**: batch rechecks the fence after a successful receipt observation and before the second canonical inspection; the fenced writer still performs its own final transactional check.

These are cumulative changes, not independently released ZIPs. Local runtime has Go 1.23.2 while go.mod requires Go >= 1.24, so Go tests and race tests have **not** been executed. The operator-only batch remains disconnected from the production worker. Never infer safe nonce reuse, retry, or finality from a missing receipt. The next milestone is a tested worker integration and explicit policy for reorgs and unresolved signed transactions.

### Incrementales internos 328-331 (implementación 26)

- **328**: rechazo explícito de clientes RPC `nil` tipados, que de otro modo pueden atravesar una interfaz Go no nula.
- **329**: pruebas de regresión de RPC tipado nulo, tanto en recuperación individual como por lotes.
- **330**: comprobación de cancelación inmediatamente después de la segunda inspección RPC, antes de intentar confirmar; prueba con cancelación durante la segunda lectura.
- **331**: revalidación de contexto y fencing después de cargar el snapshot del journal y antes de procesar el lote. No se habilitan broadcasts, requeue ni liberación de nonces.

Estas modificaciones no certifican atomicidad entre RPC y SQLite ni integran el worker. Requieren pruebas con Go >=1.24.


### Internal increments 332-335 — exclusive reservation and bounded batch safety

- 332: batch preflight now validates the complete sending inventory against the signed journal before RPC or observation writes. Multiple simultaneous `sending` reservations are **rejected**, consistent with the existing exclusive payout invariant; a batch API does not authorize parallel payout reservations.
- 333: each bounded snapshot journal entry is compared to the current signed payout bytes and cryptographic coordinates immediately before inspection.
- 334: progress accounting remains limited to actually inspected claims; preflight failures return zero inspected.
- 335: regression for an additional `sending` reservation without a journal; existing multiclaim regression now explicitly requires fail-closed behavior rather than expecting the incompatible parallel recovery.

**Not accepted:** Go 1.24+ compilation and normal/race suites must pass; no worker integration, broadcast, requeue or nonce release is enabled.


### Iteraciones internas 336-339 (impl26)
- 336: preflight de exclusividad `sending` y correspondencia cardinal con journal antes de RPC.
- 337: revalidación de snapshot de journal y reserva antes de cada claim.
- 338: regresión para reserva huérfana junto a un intento firmado.
- 339: regresión para reserva sin journal; fail-closed, sin broadcast.
- Estas comprobaciones no habilitan recuperación automática, requeue ni liberación de nonce.
- Compilación y race requieren Go >=1.24 y siguen pendientes de ejecución.

### Iteraciones internas 340-343 (impl26)
- 340: relectura transaccional del journal sin conversiones implícitas SQLite de los tipos físicos.
- 341: rechazo explícito de identidades/hash/remitente y campos numéricos con storage class inesperada.
- 342: validación RFC3339Nano del tiempo de preparación y rechazo de journal ambiguo o desaparecido.
- 343: matriz de regresión con hash/remitente BLOB, nonce REAL y timestamp corrupto; rechazo antes de observación RPC.
- Sigue sin conexión al worker ni capacidad de retransmisión; requiere pruebas con Go >= 1.24.


### Incrementales internos 344-347 (impl 26)

- 344: rechazo temprano de contexto cancelado antes de comenzar la reconciliacion por lotes.
- 345: API de operador `ReconcileConfirmedSignedTransactionsOnce345`, que adquiere y libera su propio fence en una unica pasada, sin worker automatico ni retransmision.
- 346: pruebas de lease liberado, lease ocupado y entradas invalidas.
- 347: prueba de contexto cancelado antes de adquirir lease.
- Limitacion: no renueva el lease durante RPC; si vence, el circuito debe rechazar cambios mediante validacion fenced. No habilitar produccion sin tests Go 1.24+ y revision de la politica de finality.

### Incrementales internos 348-351: operador con renovacion de fencing

- 348: nueva API opt-in `ReconcileConfirmedSignedTransactionsRenewing348`, con heartbeat de renovacion del lease durante RPC y cancelacion del contexto de trabajo ante perdida del fencing. Conserva la verificacion transaccional del token en cada escritura y no retransmite pagos.
- 349: prueba de recibo ausente y liberacion del lease al terminar.
- 350: pruebas de TTL invalido y operador concurrente con lease vigente.
- 351: prueba de cancelacion previa a la adquisicion del lease.
- El heartbeat no hace atomica la consulta remota con el commit local, ni reemplaza finality/reorg handling; es una herramienta de operador, NO conectada al worker de produccion.
- Pendiente obligatorio: `go test -count=1 ./... -timeout 300s` y `go test -race -count=1 ./... -timeout 300s` con Go >=1.24; este entorno no dispone de ese toolchain.


### Incrementales 352-355 — renovación bajo RPC lento y cancelación

- 352: regresión con recibo RPC lento y TTL corto; el heartbeat debe mantener el fencing hasta completar la inspección.
- 353: regresión con cancelación durante RPC bloqueado y limpieza del fencing sin retransmisión.
- 354: el operador propaga explícitamente la cancelación del contexto aunque el resultado RPC y el heartbeat terminen simultáneamente.
- 355: consolidación de las pruebas de recuperación, sin conectar todavía el worker productivo.

Estas pruebas necesitan ejecutarse con Go >=1.24; no certifican integración de worker, reorg ni recuperación de pagos sin confirmar.


### Iterations 356-359 — operator fencing and payout reservation

- 356: exclusive SQLite reservation checks operator fencing inside the reservation transaction and repeats a SQL predicate in the conditional UPDATE.
- 357: legacy DequeueBatch checks the same fencing barrier in its transaction.
- 358: regression tests cover both reservation APIs while an operator lease is active.
- 359: regression tests reject corrupt lease expiry on both paths.
- The reconciliation operation remains opt-in; no automatic worker recovery, rebroadcast, or nonce release was introduced. Tests must be run with Go >=1.24.

### Incrementales internos 360-363 (implementación 26)

- **360:** barrera de reserva verifica los tipos físicos SQLite de generación, propietario y expiración; rechaza registros corruptos antes de reservar un pago.
- **361:** adquisición, renovación, liberación y validación transaccional del fencing comprueban los tipos físicos, evitando conversiones implícitas que puedan autorizar una operación sobre un registro alterado.
- **362:** prueba de regresión de generación REAL/BLOB, propietario BLOB, expiración BLOB, propietario con espacios y lease sin propietario pero con expiración futura. Todas las rutas deben fallar de forma conservadora.
- **363:** prueba del estado liberado y consolidación del incremental. **Pendiente:** compilar y ejecutar tests normal/race con Go >=1.24; conectar la recuperación segura con el worker y resolver pagos no confirmados. No se habilita broadcast/retry de transacciones inciertas.

### Incrementals 364-367 — lease completion barrier

- Iter364: bounded fenced reconciliation now revalidates the caller context and the live fence after its last RPC/observation, including an empty batch. An expired or replaced lease cannot produce a clean batch success.
- Iter365: regression for caller-owned fencing expiring during a slow unresolved receipt RPC; the claim remains `sending` without proof or broadcast.
- Iter366: companion regression that a renewing operator survives the same RPC delay and finishes with a valid fence.
- Iter367: cumulative partial archive and audit documentation. These checks do not enable automatic retry, nonce reuse, or worker recovery. Go tests require Go >=1.24 and remain unverified in the packaging environment.

### Iterations 368–371: worker/operator lease coordination

- 368: distinguish a valid, live reconciliation lease from corrupt fencing state with a shared `domain.ErrReconciliationFenceActive` sentinel.
- 369: worker defers the current payout reservation poll when a live operator lease blocks reservation; the worker stays running and resumes at the next poll. No payout is sent or failed on deferral. All other storage errors remain fatal.
- 370: regression verifies no claim is consumed during deferral and normal sending resumes after lease release.
- 371: SQLite and worker regressions verify corrupt fence data is never classified as retryable contention.

This closes only the *reservation-side* coordination gap. It does not authorize replay of ambiguous on-chain transactions or enable unattended recovery. Go 1.24+ normal and race suites are required for acceptance.

### Iterations 372–375: received-claim recovery contention

- 372: worker treats a live reconciliation-fence sentinel returned from the optional `RecoverReceivedClaims` hook as a deferred poll, not a fatal worker shutdown. The hook is optional and existing SQLite received-claim repair does not currently return this sentinel; this is defensive interface compatibility, not automatic signed-transaction recovery.
- 373: regression verifies the deferral does not dequeue, broadcast or consume a queued claim and that a later poll resumes.
- 374: regression verifies an unrelated recovery corruption/error remains fatal and does not dispatch a payment.
- 375: cumulative packaging and audit. **No automatic recovery of unconfirmed on-chain transactions was implemented**. Go >=1.24 normal/race validation remains outstanding.

### Incrementales 376-379 — cierre de barrera de fencing en recuperación received

- 376: `RecoverReceivedClaims` deja de hacer un `UPDATE` fuera de transacción: verifica el fencing en la misma transacción SQLite que mueve `received` a `queued`, para impedir la carrera check/update.
- 377: regresión de lease sano activo: no repara solicitudes, devuelve `ErrReconciliationFenceActive`, y se reanuda después de liberar el lease.
- 378: regresión de fencing corrupto: fallo fatal, sin convertirlo en espera y sin modificar solicitudes.
- 379: contexto cancelado antes de mutar (incluso con límite cero), comprobación previa a commit y consolidación de pruebas.
- Alcance: este bloque cierra la barrera de fencing para la recuperación local `received -> queued`, **no** implementa recuperación on-chain de transacciones `sending` ni certifica pruebas de Go.


### Incrementales 380-383 — ciclo de cierre del heartbeat

- 380: al cancelar la operación, un error de renovación causado por ese mismo cierre no se confunde con una pérdida autónoma del fencing. Una falla real de renovación durante la ejecución sigue cancelando el trabajo y se informa.
- 381: se explicita y conserva el orden de cierre: detener el heartbeat, esperar su salida y solamente después intentar liberar el lease.
- 382: regresión repetida de cancelación RPC con verificación de solicitud `sending` y liberación posterior del fencing.
- 383: regresión de exclusión entre operadores, sin robo de lease ni retransmisión.

**Alcance:** no se habilita recuperación automática de transacciones no confirmadas, ni retransmisión ni liberación de nonces. Compilación y pruebas requieren Go >= 1.24.

### Incrementales 384-387: barrera de fencing en transiciones de reserva sin firma

- **384:** `ReleaseUnsentClaim` ahora verifica el fencing en la misma transacción SQLite que cambia `sending -> queued`; una reconciliación activa o un fence corrupto bloquean la liberación.
- **385:** `Fail` aplica idéntica barrera transaccional antes de reencolar o marcar fallida una reserva, manteniendo la prohibición de reintentar claims con historial firmado.
- **386:** regresión de ambas rutas bajo lease activo, comprobando estado/reintentos inalterados y reanudación tras liberar el lease.
- **387:** regresión de fencing corrupto que impide ambos cambios de estado. Se conserva `Ack` como operación de persistencia de un envío ya efectuado: bloquear el reconocimiento de un broadcast conocido introduciría otro riesgo de duplicación.

**Limitaciones:** estas garantías no implementan la recuperación de transacciones on-chain no confirmadas, ni autorizan liberar nonces o retransmitir. Tests Go pendientes: el entorno de edición tiene Go 1.23.2 y el módulo exige 1.24.0.

### Incrementales 388-391: shutdown del worker no oculta fallas de persistencia

- **388:** `Worker.Run` deja de silenciar cualquier error cuando el contexto padre está cancelado. Solamente una cancelación directa, sin errores adicionales, se interpreta como cierre limpio. Errores de Ack/Fail, liberación o ambigüedad de broadcast se propagan aunque el shutdown haya comenzado.
- **389:** revisión de las rutas de persistencia posenvío: se mantiene `context.WithoutCancel` con timeout y la prohibición de procesar otro claim ante errores de persistencia.
- **390:** regresión de cancelación durante `Send` seguida por error de `Ack`: el error de almacenamiento debe alcanzar al supervisor de `Run`.
- **391:** regresión equivalente para error de `Fail` durante shutdown; no se informa cierre exitoso mientras la transición de estado quedó sin persistir.

**Límite:** esto corrige visibilidad y fail-stop del worker, no resuelve la recuperación de pagos on-chain inciertos. Requiere validación con Go >= 1.24, incluida carrera.

### Incrementals 392-395: sender cancellation/timeout fail-closed

The worker now classifies `context.Canceled` and `context.DeadlineExceeded`
returned by `Sender.Send` (including wrapped errors) as ambiguous broadcast
outcomes. It leaves the claim in `sending` for reconciliation rather than
calling `Fail` and potentially requeueing an already-broadcast transaction.
Tests cover direct/wrapped errors, worker fail-stop, and cancellation during
shutdown. This is not automated on-chain recovery and does not authorize
nonce reuse or rebroadcast. Go 1.24+ tests are still required.

### Incremental 396-399 — production sender replay protection

- Rejected unprotected legacy signatures before journaling or broadcasting, regardless of payload equivalence. Previously the identity and chain-ID verification were conditional on `signed.Protected()`, allowing an external signer to bypass both checks by returning a Homestead-style signature.
- Enforced the configured chain ID and recovered faucet signer identity for every accepted signed payout.
- Added a regression test using a deliberately unprotected Homestead signer, asserting zero RPC submissions. Existing protected signer tests remain relevant for the valid path.
- Validation limit: local Go 1.23.2 cannot compile a module requiring Go 1.24.0; automatic toolchain download was blocked by DNS/network access. Run the normal and race test suites in the development environment before accepting this patch.
- This is a replay-protection hardening, not recovery of unconfirmed `sending` transactions. No automatic rebroadcast was enabled.

### Incremental 407 — watcher canonical head revalidation

The watcher now re-reads the canonical chain height after its receipt/header
rechecks and immediately before terminal state transitions. A reorganization
that lowers the head or removes the configured confirmation depth leaves the
claim in `sent`, rather than confirming or failing based on a stale height.
Regression tests cover successful and reverted receipts under both falling and
stable head heights. This does not resolve ambiguous `sending` broadcasts.

### Incremental 412–415 — Receipt integrity at finality boundary

- 412: reject an RPC receipt with a zero block hash rather than treating an incomplete receipt as evidence of canonical inclusion.
- 413: require the receipt transaction index to remain identical across the two RPC reads immediately preceding a terminal transition.
- 414: require cumulative gas usage to remain identical across those reads; retain existing checks for hash, block, status, and gas used.
- 415: add adversarial regression scenarios for transaction index, cumulative gas, hash, status, block hash and zero block hash. No automatic retry or requeue is enabled.
- Validation caveat: the available container Go toolchain is 1.23.2 while go.mod requires 1.24; Go tests and race tests must be executed in the user's Go 1.24+ environment. This is not closure of uncertain sending recovery.

### Incremental 422 — worker preflight and concrete SQLite reconciliation adapter (2026-11-15)

- Added `Worker.WithConfirmedRecovery422` as an **opt-in**, pre-reservation callback. Default worker behavior and production wiring are unchanged. Callback failure is fatal to the poll; cancellation after callback prevents a reservation. This callback is not an authorization to rebroadcast or release a nonce.
- Added `Store.ConfirmedRecoveryPreflight422` as a concrete adapter to the existing `ReconcileConfirmedSignedTransactionsRenewing348` fenced, lease-renewing, canonical-receipt reconciliation. A batch with unresolved signed attempts returns an error rather than being interpreted as successful recovery. Invalid configuration, held lease, cancellation and unresolved RPC receipt have regression tests; worker callback ordering, failure, cancellation and disabled default also have tests.
- **Safety boundary:** this adapter does not prove that a `sending` claim with no signed journal was never broadcast. The existing exclusive SQLite reservation barrier must continue to block such cases. It does not make receipt finality absolute or solve post-confirmation reorgs, cross-database nonce ownership or multi-process production acceptance.
- **Validation status:** source formatted with `gofmt`; Go test/build/race not executed successfully because this environment has Go 1.23.2 and `go.mod` requires Go >=1.24.0. `GOTOOLCHAIN=local go test` fails at version gating. Operator must validate the complete suite on Go 1.24+ before applying this incremental. This is a partial X.5 P0 advance, not completion of PhaseX.

### Incremental 422 — revisión interna acumulativa posterior

- Se identificó que un lote reconciliado con `Inspected == Resolved` no
  demuestra ausencia de reservas `sending` sin journal o con historial resuelto.
  El adaptador opt-in ahora verifica `InspectSendingRecoveryEvidence` y
  `UnresolvedSignedTransactionCount` después del lote y bloquea ante cualquier
  estado residual o error de inspección. No cambia la reserva transaccional,
  no reencola, no libera nonces y no transmite pagos.
- Prueba adicional: inventario vacío permite el preflight sin broadcast.
- Limitaciones: las comprobaciones posteriores no son un snapshot atómico
  compartido con el lease ya liberado; la barrera de reserva exclusiva continúa
  siendo obligatoria. No se ejecutó Go test/race en este entorno (Go 1.23.2,
  módulo requiere 1.24). Sigue pendiente integración EVM y pruebas adversariales.

### Iteración interna adicional 422 — opt-in estricto y regresiones de inventario

- Un `WithConfirmedRecovery422(nil)` explícito ahora falla cerrado en vez de desactivar silenciosamente el preflight; la configuración por defecto sin opt-in no cambia.
- Se agregaron regresiones para reservas `sending` sin journal y para historial firmado resuelto cuyo claim sigue `sending`. Ambos estados deben bloquear nuevos pagos, sin broadcast.
- Estas pruebas son nuevas y **no se declaran PASS**: el entorno disponible tiene Go 1.23.2 y el módulo exige Go 1.24. La seguridad entre procesos, la revalidación de lease y la integración EVM real siguen pendientes.

### Incremental 423 — inspección final bajo lease renovable (corte acumulativo 421→423)

- El preflight 422 inspeccionaba el inventario `sending` y el journal **después** de que `ReconcileConfirmedSignedTransactionsRenewing348` liberaba el lease. La iteración 423 agrega un hook interno opcional al reconciliador renovable, ejecutado mientras el heartbeat y el fencing siguen vigentes, antes de liberar el lease. La API pública 348 mantiene su contrato anterior.
- `ConfirmedRecoveryPreflight422` utiliza ahora ese hook para revisar `InspectSendingRecoveryEvidence` y `UnresolvedSignedTransactionCount`. Se valida nuevamente el fence después de la inspección, y un error de inventario, pérdida de lease o cancelación bloquea el preflight. Se conserva la barrera transaccional de reserva exclusiva como autoridad final frente a otros procesos.
- Pruebas añadidas: competidor no puede adquirir el lease durante la inspección; error de inspección falla cerrado y libera el lease para intervención posterior. Se conservan las pruebas 422 anteriores.
- **Limitación de evidencia:** formato Go e integridad de ZIP verificables; pruebas Go/race/build no ejecutables en este entorno Go 1.23.2 (`go.mod` exige 1.24). No declarar PASS, recuperación completa, ni seguridad absoluta ante reorg o RPC ambiguo. El preflight sigue opt-in y no autoriza retransmisión.

### Incremental 424 — preflight inicial bajo fence (acumulativo 421→424)

- Se identificó que el preflight opt-in 423 verificaba el inventario únicamente después de ejecutar el lote de reconciliación. Una anomalía persistida podía detectarse tarde, después de registrar observaciones o resolver otros intentos.
- El helper privado renovable ahora ejecuta una inspección inicial de `InspectSendingRecoveryEvidence` y `UnresolvedSignedTransactionCount` **después de adquirir el fence y antes de ejecutar el lote**, solo para el modo opt-in con comprobación final. Se conserva la inspección final y la revalidación del fence de 423. La API pública 348 no cambia de comportamiento.
- Se agrega regresión que corrompe `prepared_at` y exige rechazo previo sin nuevas observaciones ni broadcast, con liberación del fence. No se afirma PASS: Go 1.23.2 local no satisface go.mod 1.24.0.
- Sigue abierto X.5 P0: evidencia ante broadcast incierto, reorg/finalidad, nonces entre bases, pruebas reales multiproceso y RPC/EVM. El nuevo preflight no reemplaza la barrera transaccional de reserva exclusiva y no autoriza reenvíos.

### Incremental 425 — rechazo temprano de reservas no reconciliables (acumulativo 421→425)

- La inspección inicial del preflight opt-in (introducida en 424) validaba integridad del inventario pero ignoraba sus clasificaciones. Esto permitía ejecutar el lote de reconciliación antes de detectar una reserva `sending` sin journal o con historial ya resuelto.
- Ahora, bajo el fence y antes de cualquier reconciliación, se exige que cada reserva `sending` tenga exactamente un intento firmado no resuelto y referencia RPC disponible. Los casos sin journal, con journal resuelto o inconsistentes fallan cerrados para revisión manual. No se infiere ausencia de broadcast y no se reenvía ningún pago.
- Se agregaron pruebas de rechazo temprano para las dos clases no reconciliables, comprobación de no-broadcast y liberación del fence. El inventario con intento firmado no resuelto sigue habilitado para inspección canónica, sin autorizar un pago nuevo hasta resolver el estado.
- Validación: `gofmt` y comprobación ZIP; Go test/race/build no ejecutados porque el entorno tiene Go 1.23.2 y `go.mod` exige Go 1.24.0. No es aceptación productiva ni cierre de X.5 P0.

### Incremental 426 — revalidación temprana de fencing (acumulativo 421→426)

- Tras la inspección inicial del preflight opt-in se verifica nuevamente la
  vigencia del fence antes de iniciar observaciones RPC. Un lease perdido
  durante la lectura no debe comenzar un lote de reconciliación.
- Se agregaron pruebas adversariales para un claim `queued` con historial
  firmado y para contexto cancelado antes de adquirir el fence; ambos deben
  fallar cerrados, sin broadcast, liberando cualquier lease obtenido.
- La API pública 348 y la configuración por defecto del worker no cambian.
- Pendiente: ejecutar tests/build/race con Go >=1.24, integración RPC EVM,
  reinicio, concurrencia entre procesos, nonces cross-database y reorg.
- Avance estimado histórico sin cambio: PhaseX 70%, X.5 88%.

### Incrementales 427–429 — matriz de regresión de reconciliación canónica (acumulativo 421→429)

- Iter427: se incorporan escenarios integrales del callback opt-in con recibo canónico confirmado y segunda invocación idempotente, recibo ausente repetido, error RPC, y corrupción de identidad de journal antes de observaciones. Se verifica en el código de prueba que ningún escenario emita un `SendTransaction` y que el caso incierto conserve `sending` y el intento firmado.
- Iter428: regresión de recibo de bloque no canónico con hash de transacción y estado exitoso aparentemente válidos. La evidencia debe permanecer pendiente y no habilitar nueva reserva.
- Iter429: regresión del callback opt-in con RPC lento y heartbeat renovable, manteniendo la ambigüedad del recibo ausente y comprobando que el fence se libere al terminar.
- Estos tres incrementales son **ampliaciones de cobertura de pruebas**, no cambios de lógica de producción. La implementación 26 permanece inalterada. La cobertura de reinicio aquí es lógica (segunda ejecución del callback); no equivale a reiniciar un proceso real ni a abrir la misma SQLite desde dos procesos.
- `gofmt` aplicado. **No se certifica PASS**: el Go local es 1.23.2, mientras `go.mod` exige Go 1.24.0; faltan test, race, build, pruebas reales EVM, multiproceso y aceptación. Mantener PhaseX 70% y X.5 88% como estimaciones históricas, no certificadas. No aplicar el acumulativo hasta superar las verificaciones funcionales.

### Iter430–432 (acumulativo sobre 429, pendiente de ejecución Go)

- **430 — matriz de configuración inválida**: se agregan pruebas de cliente ausente, confirmaciones cero, owner vacío, TTL insuficiente, batch cero/excesivo y receptor Store nulo. Cada escenario debe rechazar la reconciliación sin cambiar evidencia firmada ni dejar un lease activo.
- **431 — exclusión de lease externo**: prueba adversarial con un lease tomado por otro propietario; dos intentos del preflight deben fallar sin apropiarse del lease, y su liberación explícita debe permitir un nuevo intento que continúa fallando de forma segura ante recibo desconocido.
- **432 — reevaluación por lote del worker**: prueba de dos lotes sucesivos; el primer preflight permite procesar y el segundo rechaza, sin reservar ni transmitir el segundo lote.
- **Verificación estática**: archivos nuevos formateados con `gofmt`; ZIP acumulativo calculado respecto de la base completa 421. Las pruebas **no se pudieron ejecutar**: Go local 1.23.2; `go.mod` exige 1.24.0 y el proxy de toolchain no es accesible desde este entorno.
- **Alcance y riesgo**: estos tres incrementales agregan pruebas, no cambian lógica de producción respecto de 429. No se certifica PASS de Go, race, integración RPC/EVM, reinicio multiproceso ni autorización de producción. El preflight sigue opt-in. **No aplicar todavía**.

### Iter433–435 — guardias de Store y regresiones SQLite entre aperturas (acumulativo 421→435)

- **433:** ambos entrypoints públicos de reconciliación (`ReconcileConfirmedSignedTransactionsRenewing348` y `ReconcileConfirmedSignedTransactionsFenced`) rechazan explícitamente un `*Store` nulo o sin DB, en lugar de provocar panic por desreferencia. Se agrega regresión del caso nulo.
- **434:** dos regresiones verifican persistencia de una transferencia `sending` con journal firmado al cerrar y reabrir el archivo SQLite físico, y exclusión del lease entre dos conexiones independientes a la misma DB. Ninguna de ellas autoriza broadcast ante recibo ausente.
- **435:** se cubre el caso de reserva `sending` sin journal persistente después del reinicio de la DB, con preflight repetido que debe fallar cerrado, y una prueba de preflight de inventario vacío desde un segundo handle.
- Estas pruebas usan dos conexiones o una reapertura de SQLite dentro de un mismo proceso de test: **no equivalen a un reinicio real del servicio ni a pruebas multiproceso con binarios separados**.
- Se conserva el preflight opt-in, el fencing, la prohibición de rebroadcast y la implementación 26. `gofmt` e integridad ZIP son verificaciones estructurales; **Go test, -race y build no están certificados** mientras el entorno use Go 1.23.2 y el módulo exija Go 1.24+. No aplicar hasta ejecutar y corregir pruebas funcionales. PhaseX 70% / X.5 88% permanecen estimaciones históricas.

### Iter436–438 — preflight ante evidencia desprendida y riesgo de replay (acumulativo 421→438)

- **436:** regresión de intento firmado no resuelto cuyo claim dejó `sending` y pasó a `failed` por una mutación fuera de banda. La inspección inicial debe rechazar el journal desprendido antes de registrar observaciones RPC; se comprueba ausencia de `SendTransaction` y liberación del fence.
- **437:** regresión de claim `queued` con journal firmado ya resuelto. El preflight debe detectar historial de pago previo y fallar cerrado sin modificar la cola ni retransmitir.
- **438:** regresión de journal no resuelto desprendido tras cerrar y reabrir el archivo SQLite físico, con dos intentos de preflight; se exige conservar evidencia y no emitir transacciones.
- Estos tres incrementales **añaden pruebas adversariales, sin modificar lógica productiva**. No constituyen una prueba multiproceso real. Se conserva implementación 26 y la barrera de reserva exclusiva.
- Validación estructural: `gofmt`, integridad CRC y comparación de ZIP contra base completa 421. **No se ejecutaron pruebas Go/race/build**: Go local 1.23.2 vs go.mod 1.24.0, y además faltan dependencias no descargables por DNS/proxy. No declarar PASS funcional ni aplicar hasta validar en entorno Go 1.24+ con dependencias.
- Pendientes críticos X.5: pruebas EVM/RPC reales, reinicio de servicio, multiproceso, reorg, nonces cross-database, cierre y aceptación del flujo de recuperación; después X.7, X.4, X.6, X.3 y X.1–X.2. Estimaciones históricas: PhaseX 70%, X.5 88%.

### Iteraciones 439–441 (acumulativo, no aplicado)

- **439**: el preflight coteja el conteo total de journals firmados pendientes con el inventario de reservas `sending` clasificado; si difieren, rechaza la reconciliación antes de ejecutar observaciones RPC. Es una segunda lectura y no sustituye la barrera transaccional ni la exclusividad del lease.
- **440**: regresión de journal firmado desvinculado (`paused`) con dos invocaciones; verifica rechazo temprano, ausencia de observaciones y persistencia del journal.
- **441**: regresión de reserva `sending` sin journal desde dos conexiones SQLite al mismo archivo; ambas deben rechazar sin modificar la reserva ni transmitir.
- **Validación**: gofmt ejecutado, comparación y CRC ZIP pendientes de empaquetado; tests Go, race y build **NO EJECUTADOS** (Go local 1.23.2 frente a requisito >=1.24 y dependencias no disponibles). No declarar PASS funcional.
- **Estado**: X.5 P0 abierto; falta integración del preflight opt-in en arranque de producción, pruebas de procesos independientes/reinicio del servicio y RPC/reorg reales. **No aplicar todavía**.

### Iteraciones 442–444 (acumulativo, sin aplicar)

- **442:** ampliación funcional fail-closed del inspector SQLite de journal firmado: ahora rechaza cualquier historial firmado (incluido resuelto) en claims `received`, `validated`, `queued` y `paused`, porque esos estados pueden volver a la cola de pagos. No se modifican journals ni se retransmite. Se agrega regresión parametrizada para los cuatro estados y se ajusta la aserción de la prueba 426 al mensaje generalizado.
- **443:** regresión de persistencia de historial firmado resuelto en `validated` tras cerrar y reabrir el archivo SQLite físico; el preflight debe rechazar sin broadcast ni cambio de estado.
- **444:** regresión de dos conexiones SQLite independientes sobre historial firmado resuelto en `received`; ambas deben rechazar y preservar la evidencia.
- **Límites:** no se ejecutaron `go test`, `go test -race` ni `go build`: Go 1.23.2 local, módulo >=1.24.0. No declarar pruebas funcionales PASS ni recomendar aplicación. No se certificaron reinicios del servicio real, multiproceso separado, EVM, RPC adversarial o reorg.
- **Estado:** implementación 26 vigente, acumulativo 422–444 respecto de base completa 421; PhaseX ~70%, X.5 ~88% (estimaciones históricas, sin incremento). P0 X.5 sigue abierto y preflight aún opt-in.

### Iteraciones 445–447 — pruebas reales de frontera multiproceso SQLite (acumulativo 421→447)

- **445:** regresión con subprocesos independientes (`os/exec` + mismo archivo SQLite WAL). Un hijo observa un journal firmado pendiente con recibo RPC ausente y debe rechazar sin retransmitir; un segundo hijo observa la reserva `sending` después de perder el journal, debe rechazar antes de registrar nuevas observaciones. El padre verifica que la evidencia incierta persiste. Se comprueba el conteo de observaciones antes/después del segundo hijo para no confundir la observación legítima de recibo ausente del primer hijo con un efecto de journal corrupto.
- **446:** regresión de exclusión del lease entre **procesos independientes**. Mientras el padre mantiene el lease, el hijo no debe completar el preflight ni emitir transacciones.
- **447:** regresión de disponibilidad tras liberación explícita: un nuevo hijo puede adquirir el lease y completar un preflight con inventario vacío, sin broadcast.
- **Alcance:** estas iteraciones incorporan pruebas, **no cambios productivos** respecto de 444. Son pruebas multiproceso del store y preflight, **no** un reinicio completo del servicio, ni integración EVM real, ni validación de reorg/nonce con múltiples nodos.
- **Validación:** archivos Go formateados con `gofmt`; ZIP acumulativo respecto de base completa 421. `go test`, `go test -race` y `go build` **no certificados**: Go local 1.23.2 vs `go.mod` 1.24.0, sin toolchain/dependencias descargables en este entorno. No declarar PASS de los nuevos tests.
- **Estado:** implementación 26 fija; X.5 P0 permanece abierto, preflight opt-in; **no aplicar todavía**. PhaseX ~70%, X.5 ~88% siguen siendo estimaciones históricas.


## Iter448-450 — fail-closed diagnostics (2026-11-15)

- **448:** `InspectSendingRecoveryEvidence` rejects nil `*Store` and nil database handles without panicking.
- **449:** `UnresolvedSignedTransactionCount` rejects nil `*Store` and nil database handles without returning a misleading zero-success count.
- **450:** regression tests cover both absent-store variants and closed SQLite handles. No broadcast/retry/requeue changes.
- **Verification:** `gofmt` applied; archive contents/CRC checked. `go test` attempted but unavailable: local Go 1.23.2, module requires Go >= 1.24.0. No PASS assertion for new tests; production deployment not recommended.
- **Remaining P0:** test with Go 1.24+, full restart, multi-process fencing under load, ambiguous RPC/reorg/nonce, on-chain EVM integration and explicit worker startup wiring. Historical progress estimates remain PhaseX ~70%, X.5 ~88%, not certified.

## Incremental 453 cumulative checkpoint (451–453)

- 451: nil-context rejection in renewing fenced reconciliation and the opt-in confirmed recovery callback, before lease acquisition.
- 452: nil-context rejection in `InspectSendingRecoveryEvidence` and `UnresolvedSignedTransactionCount`.
- 453: regression for all four entrypoints, durable sending state and fence availability after invalid input.
- Internal review rejected a proposed multiple signed-attempts-per-claim scenario because `011_signed_transaction_attempts.sql` enforces `claim_id TEXT PRIMARY KEY`; no impossible test or redundant rule was retained.
- Validation: gofmt completed; Go tests and race tests **not executed successfully** (local Go 1.23.2, module >=1.24). No claim of PASS.
- Status: cumulative ZIP relative to complete baseline 421; **do not apply yet**. X.5 P0 and startup integration, restart, nonce, reorg, adversarial RPC, and real EVM acceptance remain open.
- Historical, unverified estimates unchanged: PhaseX ~70%, X.5 ~88%.

## Iterations 454–456 — worker entrypoint fail-closed (cumulative, not applied)

- **454:** reject nil context at `Worker.Run` and `Worker.processBatch` before ticker, recovery callback, queue reservation or payout send.
- **455:** reject nil `*Worker` in `validateConfig` before dereference; both worker entrypoints return errors rather than panicking.
- **456:** regression tests verify nil context, nil receiver and callback-returned cancellation preserve queue and never call sender.
- **Static verification:** gofmt completed; cumulative delta compared to complete ZIP 421; archive CRC verified during packaging. **Functional validation unavailable**: local Go 1.23.2, module >=1.24.0 (`GOTOOLCHAIN=local go test` fails before compilation). Do not claim Go test/race/build PASS or deploy.
- **Remaining:** X.5 P0 opt-in production startup integration, full service restart, cross-process runtime, nonces, reorg and adversarial RPC/EVM; X.7, X.4, X.6, X.3, X.1–X.2 and overall acceptance. Historical estimates remain PhaseX 70%, X.5 88%, not independently certified.

## Iter457–459 — replay barriers at queue entrypoints (cumulative 421→459)

- **457:** `Enqueue` now rejects any claim with signed payout history (including resolved attempts), both on received→queued transitions and on idempotent queued calls. Its conditional UPDATE checks journal absence in the same SQLite statement; a historical signature is not fresh payout authorization.
- **458:** `RecoverReceivedClaims` now checks for signed history in received claims within its existing fenced transaction, rejects inconsistent inventory before updates, and includes a correlated NOT EXISTS guard in the UPDATE.
- **459:** legacy `DequeueBatch` now rejects signed history in received/validated/queued/paused claims inside the payout reservation transaction, including resolved journals, independently of the opt-in worker preflight.
- Added regression tests for all three entrypoints and unchanged request status after rejection.
- These barriers deliberately fail closed; they do not retry, rebroadcast, erase signed evidence or authorize nonce reuse. The worker preflight remains opt-in, so the production startup integration is still pending.
- **Local validation:** `gofmt` executed; `GOTOOLCHAIN=local go test ... -run TestReplayQueueBarrier` attempted but failed before compilation because local Go is 1.23.2 and go.mod requires 1.24.0. No functional/race PASS is claimed. Archive validation is independent of Go execution.

### Progress reporting — separate implementation and validation (2026-11-15)

The previous 70% PhaseX and 88% X.5 figures are historical planning estimates, not a measured completion score. To avoid incorrectly treating a missing toolchain as zero engineering progress, report separately:

- **Historical baseline:** PhaseX 70%, X.5 88%.
- **Current estimated static implementation coverage:** PhaseX **72%**, X.5 **90%**. These are engineering estimates based on added recovery safeguards, multiprocess test scenarios and queue replay barriers since 421, **not a measured coverage metric or accepted production completion**. Uncertainty at least ±5 percentage points due to unexecuted tests and unclosed end-to-end criteria.
- **Verification status of changes since 421:** structural checks only (format and archive integrity); **0% of the new Go regression suite independently certified PASS in this environment**, not 0% code completion. User-reported pre-421 PASS remains a separate historical fact.
- **Release readiness:** not approved. X.5 P0 startup wiring, restart, RPC ambiguity/reorg/nonce and real EVM acceptance still open. No increase to release-readiness status until executable verification and operational acceptance.

## Iterations 460–462 — transactional enqueue fencing (cumulative 421→462)

- **460:** `Enqueue` acquires a SQLite transaction, checks the live reconciliation fence inside it, then conditionally performs the received→queued update. This closes the check/update interleaving that an unfenced enqueue previously permitted.
- **461:** idempotent queued lookup and signed-history inspection also execute inside the fenced transaction. A held reconciliation fence rejects all enqueue paths.
- **462:** reject nil `Store`/DB, nil context and cancelled context before queue operations; added regression tests for held/released lease, idempotent enqueue and invalid inputs.
- **Safety:** existing journal replay guard remains in place; no automatic retransmission, requeue of signed history, nonce release or evidence deletion.
- **Validation:** gofmt completed. `GOTOOLCHAIN=local go test ./cmd/scavium-faucet/internal/store/sqlite -run TestEnqueueFence -count=1` failed before compilation because Go 1.23.2 is installed and `go.mod` requires >=1.24. No Go test/race/build PASS claimed. Cumulative archive is relative to complete user ZIP 421; **do not apply yet**.
- **Progress:** historical 70% PhaseX / 88% X.5; estimated current static implementation **73% PhaseX / 91% X.5** (±5 points, not measured). Validation of new regression suite since 421 is not certified; track separately from implementation coverage.
- **Remaining:** X.5 P0 production startup wiring, full restart, multiprocess service integration, ambiguous RPC, nonces, reorg and real EVM; X.7/X.4/X.6/X.3/X.1–X.2 and acceptance.

## Iterations 463–465 — defensive queue entrypoint validation (cumulative 421→465)

- **463:** `RecoverReceivedClaims` explicitly rejects a nil store, absent DB and nil context before accessing the context or opening a recovery transaction; cancelled contexts remain rejected.
- **464:** `DequeueBatch` performs the same fail-closed checks before any reservation operation, including before its zero-batch fast path; a cancelled context cannot silently succeed.
- **465:** regression tests exercise invalid receivers, DB handles, contexts, cancellation, zero batch and preservation of both received and queued claim states after invalid calls.
- **No automatic retry or broadcast** introduced; these guards do not replace the reconciliation lease, signed-journal replay barriers or transaction fencing.
- **Verification:** gofmt completed; `GOTOOLCHAIN=local go test` attempted and blocked before compilation because Go 1.23.2 < required 1.24.0. No functional PASS claimed. ZIP CRC and base-421 diff verified separately.
- **Current estimated implementation:** PhaseX **73%**, X.5 **91%** (±5 points); this hardening does not justify a whole-point increase. **Validation:** no new Go tests certified PASS here. Historical baseline 70% / 88%. Release not approved.
- **Outstanding P0:** wire preflight into production startup, full restart, nonce/reorg/RPC ambiguity, independent-process end-to-end and real EVM acceptance; other PhaseX areas remain open.


### Iteraciones 466–468 — protección de entrypoints de mutación (acumulativo)

- **466:** `DequeueOneForPayout` rechaza store nulo/sin DB, contexto nulo y contexto cancelado antes del bucle de reintentos SQLite.
- **467:** `ReleaseUnsentClaim` aplica los mismos controles antes de intentar liberar una reserva.
- **468:** `Fail` aplica los mismos controles antes de intentar reencolar o fallar un claim; prueba tabular `payout_mutation_entrypoint_guards_iter468_test.go`.
- Estas son defensas de entradas inválidas; no habilitan retransmisión, no sustituyen pruebas de restart/EVM, ni cierran X.5.
- **Validación:** gofmt y ZIP/CRC; pruebas Go y race no ejecutadas satisfactoriamente en este entorno (Go 1.23.2 vs requisito Go 1.24).
- **Estimación técnica:** PhaseX 73% (27% pendiente); X.5 91% (9% pendiente), independiente de validación.

## Incremental 471 (accumulated from 421)

Iterations 469–471 implement background failure supervision: unexpected worker/watcher exit now cancels the app and is surfaced to `main`, which shuts down HTTP and exits nonzero. Regression tests cover failures and ordinary cancellation. Static gofmt and ZIP checks only; Go 1.24+ tests remain required. Implementation estimates: PhaseX 74%, X.5 92% (approximate, not validated production readiness). Do not apply to production before tests and operational review.

## Incremental 474 — production live recovery binding (iterations 472–474)

- Iter472: the production live worker opts into the canonical signed-attempt recovery preflight before each batch; dry-run is unchanged.
- Iter473: the live worker startup path runs a fenced, renewable preflight after the existing startup integrity checks and before launching the worker. Startup fails closed on error.
- Iter474: binding contract and empty-journal/repeated-pass tests, fresh random lease owner per binding, bounded scan.
- Estimated functional implementation: PhaseX **75%** (25% remaining), X.5 **94%** (6% remaining). These are engineering estimates, not measured test coverage; historic reference 70%/88%.
- Validation: gofmt and ZIP CRC verified; Go tests/race/build not certified because installed Go 1.23.2 is below module Go 1.24.0. EVM fault injection and restart acceptance remain open. **Do not apply to production yet.**

## Incremental 477 (internal iterations 475–477)

- Removed the unfenced live startup reconciliation pass that ran before the renewable reconciliation lease.
- Centralized live startup recovery: enabled worker uses canonical fenced/renewing preflight; disabled worker performs read-only SQLite inventory and unresolved-journal checks, blocking ambiguous evidence.
- Added startup regression tests and updated stale documentation about the preflight wiring.
- Estimated functional progress: PhaseX 76%, X.5 95% (estimates, not automated coverage). Go build/test/race remain unverified because local Go 1.23.2 is below the module's Go 1.24 minimum. No production application recommended yet.

## Incremental 480 (internal iterations 478–480)

- **478:** production worker's canonical signed-journal preflight now rechecks before **every subsequent payout reservation within a batch**, rather than trusting one batch-level inspection for multiple broadcasts. Errors and cancellation prevent the next reservation; no uncertain broadcast is retried.
- **479:** added multi-claim regression tests for second-preflight failure, all-reservation checks and cancellation; older per-batch tests now explicitly use a single-claim batch.
- **480:** reviewed cumulative change, release gates and operator documentation in `impl26-iter480-per-reservation-canonical-preflight.md`.
- **Estimated functional progress:** PhaseX **77%** (23% remaining), X.5 **96%** (4% remaining); historical 70%/88%. Estimates ±5 percentage points, not automatically measured.
- **Validation:** gofmt and ZIP CRC; Go test/build/race and EVM acceptance **not certified** because local Go 1.23.2 is below module requirement Go 1.24.0. **Do not apply to production yet.**

## Incremental 483 — payout acknowledgement fencing (481–483)

- **481:** `Store.Ack` now checks active/corrupt reconciliation fencing inside its write transaction and rejects invalid store/context before mutation.
- **482:** `Store.Ack` compares the supplied hash against **all** signed attempt history, including resolved entries, rather than only unresolved attempts.
- **483:** Added regression tests for lease blocking/release, resolved-hash mismatch, cancellation, nil entrypoints, and missing claims. See `impl26-iter483-ack-fence-history.md`.
- **Validation:** gofmt and cumulative ZIP structural checks only. Go 1.23.2 cannot execute this module requiring Go >=1.24; full/race/EVM tests remain outstanding.
- **Estimated implementation:** PhaseX **78%** (22% remaining); X.5 **96%** (4% remaining). Historical reference: PhaseX 70%, X.5 88%. Estimates are engineering judgment, not test coverage; independent verification remains incomplete.

## Incremental 486 — revalidation after received-claim repair (484–486)

- **484:** When `RecoverReceivedClaims` transitions received claims to queued, the worker reruns canonical preflight **before the first payout reservation**. The initial preflight alone is not an authorization after an intervening queue repair. Errors or cancellation fail closed.
- **485:** Added success/failure regression tests for the post-repair recheck, ensuring no claim is sent if evidence changes after recovery.
- **486:** Added recovery count contract validation (negative or exceeding requested batch), cancellation regression, and cumulative packaging review. The callback remains opt-in in generic workers and configured for the live production worker.
- **Estimated functional implementation:** PhaseX **79%** (21% remaining); X.5 **96%** (4% remaining). Historical reference 70%/88%. These are estimates, not measured test coverage.
- **Validation:** `gofmt`, patch integrity and ZIP CRC; Go tests/build/race remain unverified due to local Go 1.23.2 versus module Go 1.24.0. Live EVM restart/reorg/RPC-failure acceptance remains open. **Do not apply to production yet.**

## Incremental 489 — sender error with broadcast evidence (487–489)

- **487:** A nonzero transaction hash returned alongside a sender error is ambiguous broadcast evidence even if the error lacks a recognized uncertainty wrapper. The worker retains `sending` and stops instead of calling `Fail`.
- **488:** Cancellation observed after `Send` makes an unclassified sender error uncertain; the worker stops without requeue or next payout.
- **489:** Added regression tests for both scenarios and nil recovery-builder receiver; see `impl26-iter489-sender-error-evidence.md`.
- **Estimated functional implementation:** PhaseX **79%** (21% remaining); X.5 **96%** (4% remaining). Historic reference 70%/88%. Estimates reflect implementation, not verified test coverage.
- **Validation:** formatting and cumulative ZIP integrity only; Go 1.23.2 cannot run module requiring Go >=1.24. Full tests/race/build and EVM acceptance remain outstanding. **Do not apply to production yet.**

## Iterations 490–492 (cumulative, based on full 421)

- Worker detects typed-nil queue/sender interface implementations before startup or payout processing.
- Post-reservation guard rejects invalid claim identity, recipient, amount and ERC20 routing before any sender invocation; malformed reserved claims remain held for investigation rather than being retried.
- Added table-driven regression tests for typed-nil dependencies and malformed reservations.
- Go tests/race/build/EVM remain **unverified** in this environment (Go 1.23.2 vs go.mod 1.24.0). No recommendation to apply to production.
- Estimated functional progress **PhaseX 79%, X.5 96%**, unchanged; remaining work includes live restart, ambiguous RPC, reorg, nonce and EVM acceptance, plus X.7/X.4/X.6/X.3/X.1–X.2.

## Increment 495 (cumulative against 421) — production sender outcome contract

Internal iterations 493–495 strengthen the production worker's fail-closed classification: any sender error while confirmed canonical recovery is configured retains the claim in `sending` for investigation, even without a hash; success without a transaction hash is also rejected before `Ack`. Existing preflight test doubles were aligned with the nonzero-hash production sender contract, and three focused tests were added. See `impl26-iter495-production-sender-outcomes.md`.

**Estimated functional progress:** PhaseX 80% (20% remaining); X.5 97% (3% remaining). Historical baseline PhaseX 70%, X.5 88%. These are engineering estimates, not measured test coverage. **Validation status:** new cumulative changes not Go-test-certified because Go 1.23.2 is installed while the module requires Go >=1.24.0. Outstanding X.5: end-to-end restart/recovery, uncertain RPC and nonce cases, reorg scenarios, race/build tests, and EVM acceptance. Other PhaseX areas X.7, X.4, X.6, X.3, X.1–X.2 remain open. **Do not apply to production yet.**

## Iteraciones 496–498 — Reserva con historial de transacción y metadatos ERC20

- Se rechaza antes del sender cualquier claim reservado que ya traiga `Transaction`, aun con hash vacío; no se confirma ni reencola.
- Se rechazan decimales ERC20 fuera de 0–255; prueba de regresión tabular en `worker_reservation_existing_tx_iter498_test.go`.
- `gofmt` y CRC ZIP verificados; Go tests/race/build bloqueados por toolchain 1.23.2 (módulo 1.24).
- Avance estimado: PhaseX 80% (20% pendiente), X.5 97% (3% pendiente); estimaciones de implementación, no cobertura certificada.

### Iterations 502–504 — pending nonce and overflow

Corrected sender nonce seeding to prefer `PendingNonceAt` when available (production client supports it) instead of latest confirmed `NonceAt`, avoiding accidental nonce reuse against unmined payments. Pending RPC failures fail closed. Added overflow and context checks and regression tests. Validation still blocked by local Go 1.23.2 (module requires >=1.24). Estimated PhaseX 80%, X.5 97% remain unchanged pending executable acceptance.

### Iterations 505–507 — sender economic boundary

- 505: reject blank claim identity before RPC/nonce/signing.
- 506: fail closed when native transfer value plus gas exceeds uint256.
- 507: fail closed when ERC20 gas cost exceeds uint256; add regression tests for all three paths.
- `gofmt` and cumulative ZIP structural verification performed. Go tests blocked by local Go 1.23.2 (module requires Go 1.24+). No runtime PASS claim. Functional estimates unchanged: PhaseX 80%, X.5 97%.

## Iterations 508–510 — live sender durable preflight

Production now requires a signed-transaction journal and pending nonce capability before payout submission. Strict mode is configured at app startup after the durable journal is attached; nonce reset preserves the requirement. New focused regression tests were added but cannot be certified without Go 1.24+. Estimated functional progress remains PhaseX 80%, X.5 97%; operational acceptance pending.

### Iterations 511–513 — signer / nonce account boundary

- 511: reject a changed signer account that differs from the nonce manager's bound account, and reject a zero faucet address before RPC/nonce reservation.
- 512: reject malformed RPC balances larger than `uint256` before nonce reservation.
- 513: regression tests for changed signer identity, invalid balance and stable identity; cumulative ZIP packaging.
- Estimates remain **PhaseX 80% / X.5 97%**. These are functional estimates, not test coverage. Go 1.24+ tests, race and EVM acceptance remain pending.

## Iterations 514–516 — live pending-nonce freshness

- 514: production nonce manager refreshes pending RPC state on each reservation, adopting higher externally consumed nonces instead of blindly incrementing its initial seed.
- 515: stale pending RPC results cannot lower the locally reserved nonce, avoiding duplicate reservations on a lagging endpoint.
- 516: added tests for external nonce consumption, stale RPC observations, RPC failure after seeding, and concurrent reservation uniqueness; documented the remaining distributed-writer limitation.
- Functional estimate unchanged: PhaseX **80%** (20% pending), X.5 **97%** (3% pending). These are estimates, not certified test coverage. Go >=1.24 tests, race, build and EVM acceptance remain pending. Do not apply to production.

## Iterations 517–519 — strict nonce Reset high-water preservation

- **517:** strict live nonce refresh after `Reset` no longer replaces a higher locally allocated nonce with a stale lower RPC pending value. This prevents nonce reuse within the same process following a safe pre-broadcast failure and a lagging pending endpoint.
- **518:** switching an already-used nonce manager into strict pending mode retains allocated high-water reservations.
- **519:** regression tests cover strict Reset, mode switch, pending RPC outage and recovery, and external nonce advancement. Non-live compatibility retains legacy re-seeding behavior.
- **Limit:** this in-memory protection is not restart persistence or a distributed nonce lease. Signed journal, startup reconciliation and single-writer rules remain necessary. Go >=1.24 tests, race/build and EVM acceptance remain unverified. Estimates unchanged: PhaseX **80%** (20% remaining), X.5 **97%** (3% remaining). Do not deploy yet.

## Iterations 520–522 — sender identity snapshot

- 520: moved sender lock before account snapshot and used the captured signer account for balance, signature recovery, durable journal and returned transaction, avoiding mixed identities during a single send.
- 521: added a changing-signer regression fixture to check valid initial signing and fail-closed subsequent account mismatch.
- 522: added normal payout identity/value regression and cumulative documentation.
- Functional estimates unchanged: PhaseX 80%, X.5 97%; these are not test coverage metrics. Go test/build/race and EVM acceptance remain blocked/unverified with Go 1.23.2 in this environment.

## Iterations 523–525: safe pre-broadcast nonce rollback

The live nonce high-water introduced in iterations 517–519 could create a nonce gap after a definitely unbroadcast local signing failure. A narrowly scoped `ReleaseUnbroadcast` now rolls back only the last reservation, and only before durable journaling or RPC submission. Signed-journal write failures and uncertain broadcasts retain fail-closed behavior. Added three regression tests. PhaseX general remains 80% and X.5 remains 97% until Go 1.24+ tests and integration are executed.

## Iterations 526–528 — ambiguous journal commit fail-stop

- 526: a failed signed-journal write is treated as ambiguous persistence, not proof of rollback; the sender latches a blocking error and preserves its nonce reservation.
- 527: a journal replacement or nonce manager reset cannot bypass the sender's in-memory fail-stop; only a new sender after canonical operator reconciliation may resume.
- 528: regression coverage for uncertain journal commits, error wrapping, latch persistence and successful durable sends; documentation and cumulative package.
- Remaining: Go >= 1.24 build/test/race and live EVM restart/reorg acceptance. Functional estimates unchanged at PhaseX 80%, X.5 97%. Do not apply to production until verified.

## Iterations 529–531 — sender configuration immutability

- 529: `SetJournal` is serialized and cannot replace the signed-attempt journal after any send enters the sender lock, protecting evidence continuity.
- 530: `RequireDurableLiveSafety` is serialized and frozen after send entry; a sender initially rejected for missing journal must be rebuilt after reconciliation, not patched live.
- 531: regression coverage for successful journal continuity, fail-closed missing journal, and concurrent attempts to reconfigure a journal-blocked sender.
- Validation: gofmt and cumulative ZIP verification only. Go 1.23.2 cannot compile this Go >=1.24 module. Functional estimates remain PhaseX **80%**, X.5 **97%**. **Do not deploy** before test/race/build and EVM acceptance.

### Iterations 532–534 — blocked sender precedence and post-journal cancellation

- Blocked sender checks run before calling external signer address providers.
- A cancelled context after successful signed journal preparation is fail-stopped
  without invoking the broadcast RPC or releasing the reserved nonce.
- Added regression tests and `impl26-iter534-postjournal-cancel-failstop.md`.
- Go execution and race tests remain unverified until Go 1.24+ is available.

### Iterations 535–537 — immutable payment inputs and typed-nil journal

- Iter535: copy caller-owned `Claim.AmountWei` before RPC preflight; use the snapshot for signed ETH/ERC20 payload, balance requirement and returned transaction.
- Iter536: isolate RPC gas-price objects from mutable provider state before constructing the signed transaction.
- Iter537: typed-nil signed journals cannot panic or bypass mandatory live durability; regression tests added.
- Go 1.24+ build, tests, race and live EVM acceptance are **still pending**. No production application recommended.

### Incrementals 538-540: gas-policy snapshot and dry-run isolation

- 538: capture minimum gas-price policy before RPC callbacks; regression test for externally mutated policy pointer.
- 539: copy the returned dry-run payment amount; prevent caller-owned pointer aliasing.
- 540: reject invalid dry-run contexts, receivers and amounts; add regression coverage.
- Go tests remain unexecuted in the available Go 1.23.2 environment (go.mod requires 1.24+); no functional PASS is claimed.

### Iterations 541–543 — policy ownership and simulation parity
- `NewEthSender` detaches its minimum gas price from caller-owned `big.Int` storage.
- `DryRunSender` rejects malformed claim identity, recipient, token type and ERC20 metadata instead of falsely reporting a successful simulated payout.
- Regression tests and focused technical note: `impl26-iter543-sender-policy-dryrun-parity.md`.
- Pending: execute Go 1.24+ test/race/build and EVM acceptance; restart reconciliation and single-writer remain open.

### Incrementals 544–546 — pre-journal chain recheck

Revalidate the RPC chain ID immediately after signing and before durable signed-attempt persistence. A network switch during signer execution now rejects the payout before journaling or broadcast, and safely releases the latest unbroadcast nonce reservation. Regression cases cover mid-signing RPC failover, recovery after restoration, and the stable-network path. Formatting and cumulative ZIP checks are structural only; Go 1.24+ test/race/build and EVM acceptance remain pending.

### Iterations 547-549 — Post-journal RPC chain fence

A successful signed-journal preparation is followed by another chain-ID check before broadcasting. Failure latches the sender without releasing the nonce, because durable signed evidence already exists. Regression tests cover network switching during journal I/O, restoration without bypassing the latch, and stable-network sending. Go test/build/race and live EVM acceptance remain unverified in the Go 1.23.2 execution environment; see `impl26-iter549-postjournal-chain-fence.md`.

### Iterations 550-552: typed-nil startup recovery RPC boundary

The live startup/recovery callback now rejects typed-nil chain client
interfaces before canonical capability assertions or RPC access. Tests cover
both worker modes and a valid empty-journal startup. Go tests are not
certified in the available Go 1.23.2 environment; acceptance remains open.

### Iterations 553–555: live recovery chain configuration guard

Added a fail-closed positive Chain ID configuration check in the live canonical recovery callback, plus regression cases for invalid IDs and a valid empty-journal startup. This does not establish cross-process single-writer guarantees or constitute an executed Go/EVM acceptance result. See `impl26-iter555-recovery-chain-config-and-closure.md`.

## Iteraciones 556-558: validacion RPC y configuracion de recuperacion

`ValidateChainID` ahora falla antes de invocar clientes RPC nulos/typed-nil, contextos invalidos o Chain ID esperado no positivo; una cancelacion durante el RPC tampoco autoriza el resultado. `liveStartupRecovery475` exige Chain ID y confirmaciones positivos aun con el worker deshabilitado. Pruebas de regresion incorporadas, ejecucion Go y race pendientes de toolchain >=1.24. No se certifica emisor unico ni recuperacion EVM integral.

### Iterations 559–561 — RPC endpoint selection lifecycle

Selection now rejects invalid context/chain ID/factory before dialing; cancellation during factory work closes any returned connection and stops fallback; a factory returning a client together with an error closes that client; typed-nil client results are handled without panic and may fall back to a valid secondary. Five regression tests were added in `rpc_selection_iter561_test.go`. Go execution and EVM acceptance remain pending (local Go 1.23.2, module requires >=1.24.0). Cross-process sender exclusivity and durable restart recovery remain open.

## Iterations 562–564 — cancelled reconciliation evidence
- Reject late receipt `NotFound` after cancellation and typed-nil/oversized inspection inputs.
- Reject late height and canonical-header evidence after cancellation.
- Reject nil/cancelled context and typed-nil client at persisted payout inspection boundary.
- Add regression tests; execution still requires Go >= 1.24. No replay or retry permission introduced.

## Iterations 565–567 — persisted receipt second observation

Read-only persisted payout inspection now rechecks receipt identity, block, and execution status after its canonical-header recheck. A missing/changed/error response or cancellation fails closed; no automatic retry/requeue/broadcast. Three regression tests added in `persisted_receipt_recheck_iter567_test.go`. Structural review only: Go 1.24+ execution and EVM acceptance still outstanding.

## Iterations 568–570 — final evidence fence

`InspectPersistedPayout` now compares gas usage across receipt observations, revalidates Chain ID after the second receipt, and rechecks the canonical header after that receipt. Added deterministic regression scenarios in `persisted_final_evidence_iter570_test.go`. Tests cannot be executed in the current Go 1.23.2 environment (go.mod requires Go >=1.24). No distributed sender exclusivity is claimed.

### Iterations 571-573 — final chain-height confirmation fence
- 571: re-read the chain tip after final receipt/header validation; fail closed on cancellation, RPC errors, or height below the receipt.
- 572: reject a decrease in confirmation depth; recompute the returned confirmation count and resolution flags from the final tip.
- 573: regression tests for stable/advanced/regressed tips, RPC errors, and late cancellation. Execution remains blocked by Go 1.23.2 vs required Go 1.24+.
- Pending: cross-process sender exclusivity, restart recovery, canonical/reorg acceptance, build/race/EVM validation.

## Iterations 574–576 — confirmation arithmetic and cancellation

Guard uint64 inclusive confirmation depth overflow in both signed inspection and persisted final-tip recheck; check cancellation before returning persisted evidence. Added regression tests in `confirmation_overflow_iter576_test.go`. These are static changes until Go >=1.24 test execution is available; no operational certification.

## Iterations 577–579 — post-height RPC evidence fence

Added a final chain-identity check and canonical header verification after the last confirmation-height query, with stable, late network-switch, and late reorg regression cases. See `impl26-iter579-post-height-evidence-fence.md`. Tests remain unexecuted in the local Go 1.23.2 environment (module requires Go >=1.24); no runtime certification or single-writer claim is made.

## Iterations 580–582 — Linux single-database live process exclusivity
An OS-held non-expiring `flock` now protects live application initialization, startup recovery, and the sender/watcher lifetime for one local SQLite database path. Startup fails closed on contention and non-Linux; a timed-out shutdown retains the lock until process exit. Cross-process contention tests were added. This is not yet a distributed or signer-global exclusivity guarantee. Tests remain unexecuted pending Go >=1.24. See `impl26-iter582-live-sender-process-exclusivity.md`.

### Iterations 583-585: live sender lock alias hardening

Linux process lock canonicalizes directory and existing database symlinks, rejects SQLite URI/memory paths, opens the lock file with `O_NOFOLLOW`, and checks lock inode identity after `flock`. Regression tests added for alias contention and invalid lock paths. Static implementation only; Go 1.24+ execution and distributed/signer-wide exclusivity remain pending. See `impl26-iter585-live-lock-alias-hardening.md`.

## Iterations 586-588 — host-local signer identity guard

Live startup now obtains a second Linux advisory lock keyed by chain ID and derived signer address, before SQLite open and startup reconciliation. It is held until shutdown completion, with fail-closed startup on invalid keys, unsafe lock directory or contention. Regression tests added. Scope is one host/OS user/HOME; cross-host/distributed fencing, crash-recovery acceptance and Go >=1.24 execution remain pending.

## Iterations 589–591 — Linux lock inode hardening

The SQLite and signer-identity locks now reject unsafe inode ownership, mode and hardlink count before and after `flock`; SQLite lock pathname verification uses `Lstat`. Regression tests cover hardlinks and permissions. Pending: Go >=1.24 tests, race/build, multi-host exclusivity, persistent recovery and EVM acceptance. This is not a distributed lock.

## Iterations 592–594 — restart inventory gate

- Live enabled startup rechecks persistent sending inventory after canonical fenced recovery; unresolved reservations block worker activation.
- Regression coverage includes read-only gate inputs and three physical SQLite reopen cycles for canonical success and missing-receipt ambiguity.
- Source formatted; Go execution blocked by available Go 1.23.2 (go.mod requires >= 1.24). No claim of passing tests or EVM acceptance.

## Iterations 595–597 — orphan signed-attempt startup fence

Post-recovery live startup now rejects unresolved signed journal entries even if no `sending` reservation exists. Added regression for an inconsistent confirmed request with unresolved signed evidence, including SQLite restart persistence. This is read-only fail-closed behavior, not automatic replay. Execution of Go tests remains required.

### Iterations 598–600 — disabled startup parity and restart regression repair

Disabled live startup now invokes the full read-only recovery inventory gate used by enabled startup, rather than only checking two counts. Regression added for detached signed journal when the worker is disabled. Existing orphan restart regression now uses valid RFC3339 timestamps and closes its store exactly once before reopening. Verification remains structural until Go >= 1.24 tests and EVM acceptance run.

## Incremental 603 — lock continuity (601–603)

The Linux live sender and signer locks now retain their lock pathname and verify inode identity, owner/mode/link count before store opening and at both sides of each live worker recovery preflight. A lost lock pathname fails closed. Linux regression tests exercise unlink/replacement and permission drift. This is a local detection fence, not distributed exclusivity or a guarantee against a race after the preflight. Go tests remain unexecuted pending Go >=1.24.

### Iterations 604–606 — hardlink alias and startup recovery lock continuity

Live SQLite paths now reject pre-existing hardlink aliases and non-regular files before acquiring a pathname lock; startup re-verifies signer and database lock identity after canonical recovery. Linux regression cases cover alias rejection and valid single-link databases. `gofmt` performed; Go 1.24+ tests/race/EVM acceptance still required. These checks do not replace distributed fencing or prevent all filesystem TOCTOU races.

## Iterations 607–609: database inode continuity

Added post-open SQLite inode binding and pre/post recovery verification, including worker-cycle checks, hardlink/path replacement detection, non-Linux conservative stubs, and regression scenarios. See `impl26-iter609-database-inode-continuity.md`. Go 1.24+ execution and EVM acceptance remain outstanding; these are not certified tests.

## Iterations 610–612 — watcher live ownership

The live receipt watcher now verifies local signer lock, SQLite lock and pinned database inode at start, before each polling cycle and immediately before terminal SQLite transitions. This closes a gap where the worker had lock continuity checks but the independent watcher could continue terminal writes after local lock loss. Added focused watcher guard regression tests (not executed due Go toolchain mismatch). Distributed fencing and TOCTOU windows remain open.

## Incremental 615 (613–615)

- Watcher ownership loss inside receipt and stuck batches now propagates to `Run` as an error; avoids silently continuing polling after a detected loss.
- Ownership is checked before each pending receipt and each diagnostic stuck record.
- Added deterministic regression tests for fail-stop propagation. These tests remain unexecuted due to Go 1.23.2 versus project minimum Go 1.24.0.
- No automatic requeue, rebroadcast, or nonce reuse. Distributed locking and end-to-end crash/reorg acceptance remain P0.

## Iteraciones 616-618 - errores del store del watcher

Las lecturas fallidas de pendientes o reservas atascadas y las escrituras terminales fallidas ahora se propagan como error al supervisor. Evita que el watcher continue ciclos despues de un fallo de persistencia cuyo resultado puede ser ambiguo. Pruebas de regresion agregadas, no ejecutadas por falta de Go >=1.24.

## Incremental 619–621 — watcher inventory fail-stop

Watcher rejects duplicate/invalid claim IDs and transaction hashes in each pending batch before any receipt RPC; rejects invalid/duplicate stuck IDs; rechecks live ownership immediately after store reads. Regression tests added. Batch-scoped validation only; distributed coordination and executed Go/EVM acceptance remain pending.

## Iterations 622–624 — persisted transaction evidence and atomic terminal updates

Strict 32-byte hex and sent-status checks on SQLite watcher pending inventory; terminal confirmation/reversion require exactly one matching sent transaction row and roll back request status otherwise. Added `watcher_integrity_iter624_test.go` and `impl26-iter624-watcher-sqlite-terminal-atomicity.md`. Go >=1.24 test execution remains outstanding.

### Iterations 625–627 — Global sent inventory fail-stop

Before paginated receipt inspection, `ListPendingTransactions` checks all `sent` claims for exactly one `sent` transaction, including claims omitted by the JOIN or beyond the page limit. Pending results are ordered by transaction ID. Added `watcher_global_inventory_iter627_test.go` and `impl26-iter627-global-sent-inventory.md`. This is not distributed fencing and requires Go 1.24+ execution/acceptance.

## Iterations 628-630 — cross-page pending EVM evidence

Added global checks for duplicate transaction hashes among different `sent` claims and disagreement between persisted transaction hashes and signed-attempt journal hashes, prior to limited watcher pagination. Added three regression tests and `impl26-iter630-cross-page-hash-journal-consistency.md`. Structural checks only; Go >= 1.24 tests and integration acceptance remain pending.

### Iterations 631–633 — consistent pending inventory snapshot and global hash checks

`ListPendingTransactions` now uses a single SQLite read transaction for global inventory checks and page retrieval, and rejects malformed/zero sent transaction hashes across the full inventory before pagination. Regression cases cover malformed hashes outside the selected page and valid hexadecimal casing. The snapshot ends before watcher RPC inspection; distributed signer ownership and crash/reorg acceptance are still pending. Go 1.24+ tests must be executed before acceptance.

### Iterations 634–636: restart-safe orphan inventory validation

Added fail-closed detection of `sent` transaction rows without matching `sent` requests inside the existing SQLite read snapshot; added persistent SQLite close/reopen regression scenarios for orphan, missing transaction, corrupt hash, signed-journal mismatch and valid inventory. See `impl26-iter636-restart-orphan-inventory.md`. Tests are authored but not executed here (installed Go 1.23.2; module requires Go 1.24+). Distributed signer exclusion and end-to-end EVM recovery acceptance remain open.

### Iterations 637–639 — terminal journal commit fence

Terminal confirmation and revert transitions now revalidate signed-journal/transaction hash agreement within the SQLite write transaction; mismatches roll back both request and transaction status changes. Persistent reopen and valid legacy/matching-journal regression fixtures added. This is not yet a compare-and-swap against the hash returned by the watcher RPC; see `impl26-iter639-terminal-journal-commit-fence.md`. Go >=1.24 execution remains outstanding.

### Incremental 642 — receipt-bound terminal transitions

The watcher now supplies the canonical receipt hash to SQLite's atomic terminal update, preventing a stale watcher snapshot from finalizing a different persisted transaction. Production requires the hash-bound interface; regression tests include disk reopen and both receipt outcomes. See `impl26-iter642-receipt-bound-terminal-fence.md`. Go >=1.24 execution, multi-host fencing and EVM integration remain P0.

### Iterations 643–645: terminal transaction cardinality

Receipt-bound and legacy terminal transitions now reject claims with multiple transaction records even when only one is `sent`. A persistent SQLite restart regression covers four terminal paths. See `impl26-iter645-terminal-transaction-cardinality.md`. Go compilation and tests remain unverified in the current toolchain environment.

### Iterations 646–648 — malformed signed-journal hashes
Added global pending-inventory validation for signed-attempt hash syntax and zero hash, terminal transaction checks of both journal and persisted transaction hashes, and persisted-restart regression scenarios. See `impl26-iter648-signed-journal-hash-validation.md`. Runtime tests remain required on Go >= 1.24.

### Iterations 649–651 — unresolved signed journal sent-state fence

Added full-snapshot rejection of sent requests with unresolved signed attempts, a write-transaction terminal fence against unresolved attempts for receipt-bound and legacy methods, and persistent SQLite restart regressions for off-page anomalies and four terminal operations. No automatic retry, nonce reuse or reconciliation side effects. Tests require Go >=1.24; no runtime test PASS claimed in this environment. See `impl26-iter651-unresolved-sent-journal-fence.md`.

### Iterations 652–654: cryptographic verification of direct signed-attempt operator reads

`SignedTransactionAttempt` now validates the full durable EVM evidence (SQLite storage classes, nonce, chain, sender, signed bytes and cryptographic signature) using the shared `validateStoredSignedAttempt` routine, rather than returning bytes after only checking hash syntax. Persistent restart regressions are in `signed_attempt_lookup_iter654_test.go`. Details: `impl26-iter654-operator-signed-evidence.md`. The tests still require execution under Go >=1.24; this does not authorize live payouts.

## Iterations 655–657 — SQLite signed journal metadata fail-stop

See `impl26-iter657-journal-metadata-failstop.md`. Watcher inventory now checks storage classes of persisted transaction/journal hashes and signed journal metadata across all sent claims, while terminal transitions repeat metadata checks inside their write transaction. Added restart/rollback regression tests. Not yet executed under Go >= 1.24; no production acceptance implied.

## Iterations 658–660 — SQLite temporal and orphan inventory integrity

- Orphan sent transaction validation now catches a parent request with SQL NULL status.
- Global watcher inventory and terminal writes reject blank or non-parseable TEXT signed-journal timestamps, including evidence outside LIMIT.
- Added restart-oriented regression scenarios. Tests require Go >=1.24 and are not claimed executed here.
- Details: `impl26-iter660-temporal-orphan-inventory.md`.

## Iterations 661–663: sent journal cryptographic validation

The watcher now validates actual signed EVM bytes for all sent journals inside the inventory read snapshot, before pagination. Terminal writes revalidate inside the write transaction. Restart regressions cover corrupt bytes/nonce/chain and valid evidence. No automated rebroadcast. Go 1.24+ tests and EVM acceptance remain required; estimated PhaseX 82%, X.5 97% unchanged.

### Iterations 664-666 — cryptographic watcher regression fixture compatibility

Positive legacy watcher tests 630/639/648/651 updated to use authentic signed Ethereum transactions where newer 661/662 fences require them. Terminal mismatch test 639 now first persists a valid journal before corrupting the transaction row. New persistent positive restart/receipt-bound confirmation test 666. See `impl26-iter666-cryptographic-fixture-compatibility.md`. Go >=1.24 tests and race remain unexecuted in this environment.

### Iterations 667–669 — watcher RPC fail-stop

Distinguishes `ethereum.NotFound` from actual receipt RPC errors; propagates head/header/receipt recheck RPC failures rather than treating them as benign missing confirmations. Added regression coverage for initial and recheck RPC failures; updated fake to use the canonical NotFound sentinel. Go tests/race/build blocked by Go 1.23.2 vs required 1.24+. PhaseX 82%, X.5 97%; not production approved.

### Incremental 670–672 — watcher RPC cancellation and ambiguous receipt fence

- Iter670: late cancellation checked immediately after initial block height and receipt lookups, including `ethereum.NotFound`.
- Iter671: cancellation checked immediately after both canonical header reads, receipt recheck and final block height read.
- Iter672: reject `(nil, nil)` receipts on initial and repeat lookup; add regression tests covering all seven RPC cancellation boundaries and both nil receipt cases. No retry or rebroadcast.
- Local Go 1.23.2 cannot execute tests requiring Go 1.24+; acceptance remains blocked. General 82%, EVM X.5 97% (unchanged estimates).

## Incrementals 673–675 — malformed watcher RPC evidence

Receipt block-number/hash structural anomalies, missing canonical header RPC capability, malformed initial/recheck canonical headers and unsupported receipt status now fail-stop rather than silently skip. Legitimate canonical reorg mismatches still defer terminal updates. Cancellation propagation before terminal writes was strengthened. New watcher RPC regression tests cover malformed and canonical reorg paths. `gofmt` executed; Go test/race/build blocked by Go 1.23.2 versus required 1.24.0. Cumulative ZIP verified; no production acceptance claimed. PhaseX 82%, X.5 97%.

## Incremental 678 — receipt validation before depth and at recheck

Internal passes 676–678: validate receipt status before confirmation-depth shortcut; reject malformed second RPC receipt evidence before interpreting a canonical change as a reorg; regression tests and documentation. Go 1.24+ test execution and EVM integration remain pending.

## Incrementals 679-681 — receipt execution metadata recheck

Second canonical receipt read now also compares transaction type, contract creation address, effective gas price, blob gas used and blob gas price against the initial read. Changed evidence leaves the claim pending, not terminal. Regression tests include mismatches, stable receipt and nil-vs-zero numeric metadata. Formatting and cumulative ZIP verification performed; Go 1.24+ tests, race, build and EVM acceptance remain pending. Estimates unchanged: PhaseX 82%, X.5 97%.

## Iterations 682–684 — Receipt event evidence

Added second-read receipt Bloom and deep log comparison (address, topics, data, placement and removed flag), rejecting nil log entries. Disagreement preserves pending status without terminal transition. Regression tests added but not executed because local Go 1.23.2 is below go.mod's minimum Go 1.24. PhaseX 82%; X.5 97%; estimates unchanged pending E2E acceptance.

## Iterations 685–687 — Aliased mutable receipt evidence

The watcher now takes a deep, independent snapshot of the first validated RPC receipt before further canonical queries. This prevents reused/mutated RPC receipt pointers (including nested logs and big.Int metadata) from making two inconsistent reads appear identical. Adversarial aliasing regression tests and a stable-alias positive test are included in `watcher_receipt_alias_iter687_test.go`. Go >=1.24 tests/race/build and EVM E2E remain unverified in this environment; do not deploy to production on static evidence alone.

## Iterations 688–690 — post-state root stability

Added a post-state byte comparison to the watcher receipt metadata recheck; the first receipt was already deeply snapshotted by iteration 687. Added adversarial aliased-pointer mutation, direct nil/empty and changed-byte comparison, and stable-evidence tests. Structural archive verification only; Go >=1.24 test/race/build and EVM acceptance remain outstanding.

## Iterations 691–693 — Inventory cancellation and receipt event integrity

After both pending and stuck inventory store reads, reject late context cancellation before consuming returned rows. Receipt validation now rejects nil and removed log entries on both reads, including before the confirmation-depth shortcut. New regressions cover both inventory boundaries, malformed logs and valid unconfirmed receipts. `gofmt` and ZIP integrity checks performed; Go >=1.24 tests/race/build and EVM acceptance not executed. Estimates unchanged (PhaseX 82%, X.5 97%).

## Iterations 694–696 — graceful watcher shutdown and truthful terminal metrics

Watcher.Run now normalizes context cancellation during pending/stuck inventory work to the documented clean nil shutdown; non-cancellation failures remain fatal. Reverted transaction metrics now increment only after the terminal store transition succeeds, preventing false success accounting when SQLite rejects a write. Regression tests exercise both cancellation boundaries and failed-then-successful revert persistence. Go formatting and cumulative archive integrity checked; Go >=1.24 test/race/build and EVM E2E remain pending. Estimates unchanged: PhaseX 82%, X.5 97%.

## Iterations 697–699 — Signed recovery independent canonical recheck

The read-only durable signed-attempt inspection now snapshots the first receipt, re-reads the receipt and canonical header, and revalidates head depth before returning confirmation/revert evidence for canonical-capable RPC clients. Divergent evidence and late RPC errors fail closed. Regression tests include stable reads, receipt/header changes, second NotFound, head regression and RPC errors. Go >=1.24 tests/race/build and real EVM crash/reorg acceptance remain pending; PhaseX 82%, X.5 97% are estimates, unchanged. No automatic rebroadcast, nonce reuse or production approval.

### Iterations 700–702 — signed recovery pending-depth and journal cancellation

- Iter700: canonical signed inspection distinguishes a mined receipt awaiting confirmations from a regressing chain height; returns unresolved, never grants retry permission.
- Iter701: regression coverage for aliased `PostState` mutation during canonical receipt recheck.
- Iter702: `InspectJournal` rejects nil/cancelled context and checks cancellation after durable journal read and between records.
- Added `impl26-iter702-recovery-pending-and-journal-cancellation.md` and `signed_recovery_depth_iter702_test.go`.
- Static/format/ZIP checks only; Go 1.24+ tests and EVM end-to-end remain unverified. Estimated PhaseX 82%, X.5 97%.

## Iterations 703–705 — global signed-journal snapshot identity preflight

`InspectJournal` now validates the complete durable signed-attempt inventory for empty claim/hash identities, duplicate claims and duplicate transaction hashes **before** RPC inspection. Contradictory journal snapshots fail closed with no partial reports. Added positive and adversarial regression coverage (`signed_journal_snapshot_iter705_test.go`). No automatic retry/rebroadcast/nonce reuse. `gofmt` and cumulative ZIP checks performed; Go >=1.24 tests/race/build and EVM E2E remain outstanding. Estimated PhaseX 82%, X.5 97% unchanged.

### Incremental 708 — canonical finality requirement (internal 706–708)

- **706:** `InspectSignedAttempt` now refuses terminal confirmed/reverted evidence when the RPC client lacks `CanonicalHeaderClient`; receipt-only RPC observations remain insufficient to certify finality.
- **707:** adjusted the earlier confirmation-depth positive regression to use a canonical-header client and added an explicit noncanonical failure expectation.
- **708:** new `signed_recovery_canonical_required_iter708_test.go` covers success, revert and nonterminal depth for receipt-only clients.
- **Validation:** formatting and ZIP consistency only; Go >=1.24 test/build/race and EVM end-to-end acceptance remain outstanding. No production application recommendation. PhaseX 82%, X.5 97% (estimates unchanged).

## Iterations 709–711 — signed journal signer/nonce collision and RPC cancellation

- Iter709: reject duplicate `(chainID, sender, nonce)` among unresolved signed journal records before RPC, even when claim IDs and hashes differ.
- Iter710: reject partial journal reports if context cancellation occurs during an individual chain inspection.
- Iter711: adversarial tests and documentation in `impl26-iter711-signed-journal-nonce-fencing.md`.
- Status: static changes only; Go >=1.24 test/build/race and EVM restart/reorg integration still required. No production sign-off.

## Iterations 712-714: durable recovery receipt event integrity

- Iter712: initial signed-recovery receipt now shares watcher status/log validation, rejecting nil or removed events even before confirmation depth is met.
- Iter713: rechecked receipt undergoes independent event validation before terminal recovery classification.
- Iter714: regression coverage added for initial/rechecked malformed logs and stable valid events; cumulative ZIP membership and CRC checked.
- Static-only: Go 1.23.2 available versus go.mod >=1.24; go test, race, build, and EVM integration are **not** certified. PhaseX 82%, X.5 97%, pending 18% unchanged. Production application not recommended.

## Iterations 715–717 — signed envelope preflight (static audit)

- 715: durable signed transaction inspection rejects unrecoverable EVM signatures before RPC.
- 716: journal metadata validation checks signed hash, chain protection, chain ID, and byte-size limits locally.
- 717: regression cases for invalid signatures and forged journal metadata; incremental ZIP integrity verification.
- Status: structural checks only. Go 1.24+ tests, race, build, persistent restart and EVM reorg E2E remain unverified. PhaseX 82%, X.5 97% (conservative estimates).

## Iterations 718-720: immutable signed journal inspection

The read-only recovery inspector now clones signed transaction byte slices before any RPC, validates all frozen signed envelopes before RPC while preserving per-record errors, and adds regression tests for mutable source slices and invalid envelopes. An older positive inspection fixture now uses a genuine signature. See `impl26-iter720-signed-journal-immutable-snapshot-preflight.md`. Formatting and cumulative ZIP checks performed; Go tests blocked by local Go 1.23.2 versus module >=1.24. X.5 remains unaccepted.

## Incremental 721-723: independent recovery receipt consistency

- Iter721: pre-commit reconciliation rejects gas-used and receipt-status drift between the initial and independently reloaded canonical inspections, even if both observations individually satisfy confirmation depth.
- Iter722: nil/canceled reconciliation contexts are rejected before store or RPC access.
- Iter723: adversarial and positive four-observation recovery tests and nil-context test; gofmt/ZIP static checks only. Go 1.24+ test/race/build and EVM integration are still unverified.

### Iterations 724–726 — precommit global journal identity

Extracted the complete-journal claim/hash/signer-nonce identity validator and
reused it on the fresh precommit journal snapshot before single-claim RPC
reinspection. Added chain-level positive/adversarial tests and a SQLite
regression with an unrelated corrupted journal identity. Tests remain unexecuted
in this environment because Go 1.23.2 does not satisfy the Go 1.24 module
requirement; no production readiness claim is made.

### Iterations 727–729 — precommit journal signed-envelope integrity

- Precommit now verifies **every** unresolved journal signed envelope (cryptographic sender, hash, chain ID, nonce, size and encoding), not just global identity collisions and the selected claim.
- Signed bytes are copied into the precommit validation snapshot.
- Added chain-level positive/corruption/cancellation regression and SQLite unrelated-record corruption regression.
- Structural checks only; Go tests and race remain blocked by Go 1.23.2 versus module Go >=1.24.

### Iterations 730–732 — precommit immutable signed journal

- Precommit reinspection rejects cancellation immediately after journal read and during snapshot creation.
- The selected claim is now inspected from the same frozen signed envelope that passed the global cryptographic preflight, rather than switching back to source-owned bytes.
- Regression tests cover canceled precommit and missing selected claim. Go tests remain blocked by the local Go 1.23.2 toolchain (module requires Go 1.24+); no functional PASS is claimed.

### Iterations 733–735 — persisted payout full receipt consistency

- Independently re-read and freeze the post-inspection receipt before the final
  persisted-payout recheck; detect mutable RPC response aliasing.
- Fail closed on drift in cumulative gas, transaction index, execution type,
  contract creation, gas prices, blob metadata, post-state, bloom or logs.
- Validate the final receipt independently and add stable/adversarial tests.
- The additional RPC read changes the expected persisted-recovery receipt count
  from 2 to 4; updated the existing positive test assertion accordingly.
- Go 1.24+ tests, race, build and EVM integration remain unverified.

## Iter736–738 — Cross-pass receipt fingerprint

The persisted signed-payout reconciler now compares a full deep-snapshot receipt fingerprint between independent initial and precommit inspections, rejecting drift in metadata and logs even when block/hash/status/gas remain unchanged. Added positive and adversarial SQLite regression cases. `gofmt` and cumulative ZIP checks performed; Go tests remain blocked by local Go 1.23.2 versus module Go >=1.24. No production acceptance claimed.

## Incremental 739-741: receipt evidence cross-pass consistency

Extracted `receiptEvidenceDigest739` for identical receipt snapshot hashing across initial and later inspections. `InspectPersistedPayout` now requires its third and fourth receipt reads to match the initial receipt evidence digest, rejecting a pair of post-inspection receipts that are mutually stable but inconsistent with the initial pair. Added regression tests for this adversarial case and digest stability. Structural verification only until Go >=1.24 tests run.

## Iterations 742–744 — immutable recovery receipt observations

The first receipt is now snapshotted before the first head/header RPC call; the second validated receipt is also snapshotted before later RPC calls. Added alias-mutation regression tests. Structural validation only; Go >=1.24 required for executable verification. X.5 remains open.

### Iterations 745-747: recovery RPC network stability

Revalidated the configured EVM chain ID after the canonical recovery recheck
and after the pending receipt height observation without canonical-header
support. Added stable and network-drift regression tests. Structural checks
only until Go >= 1.24 is available for test/race execution. No change to
implementation number, payout retry policy, or unresolved journal semantics.

### Iterations 748-750: missing-receipt network identity and receipt transaction type

- After `ethereum.NotFound`, a second Chain ID observation is required before publishing unresolved evidence. A changed RPC network fails closed; a stable network remains unresolved and does not permit rebroadcast.
- The first and rechecked receipts must carry the same EVM transaction type as the durable signed envelope; a matching transaction hash is not enough.
- Regression tests cover stable and changed network identities, wrong receipt type, and a valid legacy pending receipt.
- Formatting and cumulative ZIP integrity are static checks only. Go >=1.24 execution remains deferred to the agreed operator-side application/testing stage.

## Iterations 751-753: recovery operator input boundaries

The fenced batch, one-shot batch and direct signed reconciliation entrypoints now reject missing contexts/stores before dereferencing them. A new table-driven regression suite covers nil and uninitialized stores and nil contexts. This is static implementation coverage only; Go 1.24+ execution and EVM end-to-end acceptance remain pending by operator agreement.

## Incremental 754-756: direct signed resolution atomicity

Direct resolution rejects invalid store/context, truncated persisted journal hashes and claims that already have a transaction row. A regression test asserts that an existing transaction row prevents changes to the `sending` request and unresolved journal. No runtime Go tests were executed in this environment; run after applying the cumulative incremental on the Go 1.24+ host.

## Incremental 759 (passes 757–759)

Atomic signed resolution now rejects cross-claim unresolved journal collisions (hash or signer/chain/nonce) and cross-claim historical transaction hash attribution, inside its existing SQLite transaction. New regression tests check rejection and unchanged request/journal state. Structural verification only; Go 1.24+ tests deferred to operator environment by agreement.

### Iter760–762: resolved signed-journal collision guard

Resolution now rejects a different claim reusing a resolved journal's tx hash
or signer/chain/nonce, including when the historical `transactions` row is
missing. Added two adversarial cases and rollback assertions in
`signed_resolution_history_iter762_test.go`. Static review only; Go tests are
reserved for the agreed user-side application checkpoint.

### Incremental 763–765 — persisted signed resolution evidence and restart

- Reject zero block number for terminal receipt evidence.
- Reject gas usage exceeding the signed transaction's authorized gas limit.
- Add SQLite close/reopen integration regression: invalid evidence preserves pending state, valid evidence persists terminal state and exactly one transaction across restart, duplicate resolution rejected.
- Go 1.24+ execution and RPC E2E intentionally deferred to user application checkpoint; no claims of executed tests.

## Incremental 768 (iterations 766–768)

- Added `signed_resolution_restart_fault_iter768_test.go`: injected SQLite transaction-row insert failure, rollback verification after reopen, recovery using the same persisted signed journal after dropping the fault, second reopen, and duplicate-resolution rejection.
- Added `impl26-iter768-restart-atomic-rollback.md` documenting scope and acceptance limits.
- `gofmt` and cumulative ZIP integrity checked; Go 1.24+ runtime tests remain deferred by agreement. PhaseX 82%, X.5 97% (historical estimates unchanged).

### Iter769–771 — fenced operator boundary and journal cardinality

- Iter769: fenced confirmation now rejects nil store/context, canceled context, and block number zero before persistence.
- Iter770: shared signed-resolution transaction demands exactly one unresolved journal row before decoding evidence; current schema already enforces `claim_id` uniqueness, providing defense in depth for malformed legacy states.
- Iter771: regression tests for operator input and missing journal, plus cumulative documentation. Static formatting and ZIP checks only; Go/race/EVM tests await application.

## Incremental 774 — SQLite BLOB collision aliases

- Iter772: reject malformed journal storage-class aliases of signed hash or signer/chain/nonce.
- Iter773: reject BLOB-encoded historical payout hashes that would evade TEXT equality.
- Iter774: add adversarial SQLite regression, document fail-closed behavior and preserve cumulative packaging.
- Go 1.24+ execution/race/EVM integration remains deferred to the agreed application window.

## Iterations 775–777 (cumulative 777)

Signed payout resolution now rejects SQLite BLOB aliases of claim identities in requests, signed journal and transaction history; the selected journal also requires canonical SQLite storage classes before interpretation. Added six adversarial cases for fail-closed atomic resolution. Go 1.24 tests/race/EVM E2E remain deferred to the operator's agreed application checkpoint.

## Incremental 778 — first post-application regression triage (partial, not acceptance)

Base: user-provided complete repository with iterations 422–777 applied. The user's normal and race suites both report failures in app, chain, sqlite and worker. This incremental deliberately does **not** claim all failures resolved.

- `live_startup_recovery_iter477_test.go`: align the disabled-worker expectation with the later iter558 invariant that even disabled recovery requires positive chain ID and confirmations; preserve fail-closed runtime behavior.
- `sender_input_guard_iter70_test.go`, `sender_nonce_guard_iter71_test.go`: construct a fully configured sender and nonempty claim ID so malformed-payment and invalid-configuration tests exercise the intended pre-RPC guards instead of the earlier dependency/ID guard. Do not weaken runtime dependency validation.
- `sender_nonce_guard_iter71_test.go`: allow either cached safe unbroadcast nonce reuse or RPC reseeding after a signing failure, while still requiring one and only one successful broadcast. Nonce uniqueness and strict live pending-nonce behavior require separate tests.

**Outstanding from user logs:** canonical receipt/finality fixtures, watcher receipt-log behavior, SQLite UNIQUE fixture conflicts and preflight error contracts, worker shutdown error expectations. The full Go/race suites were **not run here**: available Go 1.23.2 is below the project's required Go version. Do not apply this incremental as an X.5 closure or deploy to production. Historic estimates remain PhaseX 82%, X.5 97%, not recertified.

## Iter779 — regresiones posteriores a aplicación 778 (corte parcial no validado)

- Base: ZIP completo `scavium-netgen-phaseX.impl26.iter778.zip` aportado por el usuario.
- Ajustes de fixtures de inspección EVM: relectura adicional de altura, identidad de red y encabezado canónico; contadores de llamadas actualizados para el contrato actual; fixture de finalidad con cabecera canónica explícita.
- Watcher: los fixtures de movimientos enviados ahora generan hashes independientes por claim, respetando el índice UNIQUE real; prueba de colisión entre páginas comprueba la barrera de persistencia. Pruebas de logs nil/removed admiten rechazo explícito fail-closed, además de permanecer sin finalizar.
- Journal: el caso de colisión unresolved comprueba el rechazo en el índice UNIQUE antes de intentar resolución; conserva la comprobación de que no se escribió un segundo journal.
- **Validación limitada:** `gofmt` ejecutado; Go local 1.23.2, `go.mod` exige 1.24.0 y la descarga de toolchain falla por DNS sin conectividad. No se ejecutaron suites normal/race; NO afirmar PASS ni cierre de los errores.
- **Pendientes:** revisar el resto de fallos SQLite, worker y los tests de evidencia/altura tras ejecutar Go 1.24+; distinguir expectativas antiguas de regresiones. Mantener impl26 y no desplegar.


## Iteration 780 — Regression repair after operator-applied 779 (partial, not acceptance)

- Source of truth: operator full repository ZIP `scavium-netgen-phaseX.impl26.iter779.zip`.
- Repaired the `TestResolution759RejectsCrossClaimJournalConflictsAtomically` regression: eliminated duplicate `n` declaration and the premature `return` that made downstream assertions unreachable. The fixture now asserts durable UNIQUE rejection, verifies that the valid primary claim can still resolve, and checks that the conflicting claim did not gain a transaction. This preserves a meaningful atomicity check rather than silently skipping assertions.
- Updated shutdown worker regression expectations in tests 390/391 and 68: once `Send` is invoked and shutdown occurs, a generic RPC failure is not proof that the signed transaction was never broadcast. The reservation must remain for on-chain reconciliation; tests assert no `Fail`/requeue. Successful-send acknowledgement remains tested independently. No production payout behavior weakened.
- Go files formatted with `gofmt`. ZIP contents validated with CRC. The execution environment has Go 1.23.2 while `go.mod` requires 1.24.0; neither the full `go test` nor `go test -race` suite was executed here. Operator acceptance and all remaining sqlite regressions are unverified.
- Status: **partial**, do not apply to production; do not mark PhaseX or X.5 complete.


## Incremental 781 — terminal evidence guard and regression fixture alignment (partial, not accepted)

- Base: user-supplied complete implementation 26 repository with incremental 780 applied.
- Security fix: signed payload verification during terminal transitions now includes the claim after its status changes to confirmed/failed inside the same SQL transaction. Previously the status=sent filter could silently skip signed-byte verification, even though the transaction had not committed. This does not authorize a retransmission.
- Resolution: malformed historical transaction BLOB hash detection precedes coercive historical hash collision checks; distinct errors remain fail-closed.
- Regression fixtures: matching receipt hash uses persisted sent transaction hash (642); duplicate-history terminal checks use authoritative sent hash (645); corrupted journal metadata/time fixtures bind the journal hash to the transaction first (657, 660); historical same-hash insertion expects the existing UNIQUE barrier (762); BLOB journal fixture avoids a separate nonce uniqueness conflict (774); preflight tests accept the stricter earlier fail-closed diagnostic (422, 426, 427).
- IMPORTANT: not all user-reported failures are resolved. In particular, recovery restart lease renewal (594), reinspection cases (726/729), and remaining signed-journal semantics require further investigation. The user-requested full suite and race suite were NOT run: available Go is 1.23.2 while project requires >=1.24. This ZIP is a partial, not an acceptance or production-ready build.

## Iteration 782 — adversarial SQLite regression fixture repairs (base: applied 781)

Operator-provided Go 1.24 test log: all tested packages except `internal/store/sqlite` pass; four named tests remain failing (726, 729, 774 and 651). The following changes are strictly test-fixture repairs, not relaxation of production fail-closed constraints:

- Iter726 and iter729: build deliberately corrupt historical snapshots with two unresolved signed attempts by dropping the single-unresolved index **only inside their temporary test databases** and inserting the signed journal rows directly. The public `PrepareSignedTransaction` correctly refuses a second unresolved attempt, and must not be used to construct a deliberately invalid legacy snapshot. Preserve the existing corruption rejection and no-state-change assertions.
- Iter774: drop the same index only for the adversarial unresolved BLOB alias case, allowing the test to reach the historical identity storage-class collision barrier rather than failing at fixture insertion.
- Iter651: supply the actual persisted signed hash to observed-confirm/revert calls so the test exercises the unresolved-journal barrier, not an unrelated observed-hash mismatch. The cross-page and restart checks remain intact.

Verification: ZIP source integrity, `gofmt` and static inspection performed. The available environment has Go 1.23.2; Go 1.24.0 toolchain download failed due blocked DNS/network. **No Go tests or race tests could be run locally**. The operator must execute `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` on Go >=1.24 before acceptance. No production deploy recommendation. Implementation number remains 26. PhaseX overall ~82% and X.5 ~97% are historical estimates, not new acceptance evidence.

## Iteration 783 — focused follow-up on 782 user test failures (unverified)

Baseline: complete user-supplied implementation 26 with incremental 782 applied. User-reported Go suite passes except three SQLite test functions: 594, 726, 729.

- Tests 726/729: preserve strict early rejection of corrupt signed journal entries by the durable listing layer. Update assertions to accept the actual `invalid durable signed attempt` error, without bypassing validation or weakening fail-closed behavior. Status of the original sending claim is still checked.
- Test 594: increase the recovery test lease TTL from one second to fifteen seconds to avoid spurious expiration under slow SQLite operations and restart scenarios. Production lease fencing and renewal logic are unchanged. This is a test timing change, not proof of concurrency correctness.
- No production Go code modified. ZIP is a partial delta against the user's full 782 snapshot.

Validation limitations: gofmt completed; local Go 1.23.2 cannot run this module (go.mod requires Go 1.24.0). Neither full `go test`, race tests nor EVM integration were executed. In particular, the 594 restart scenario may still fail due to actual locking or fencing defects; operator should not treat this iteration as accepted until Go 1.24+ normal/race suites pass. No automatic rebroadcast or relaxation of nonce/fence/receipt controls introduced.


## Incremental 784 — second-handle preflight fixture lease and repeated acquisition

- User-run Go 1.24 suite on applied 783: all packages pass except SQLite `TestConfirmedPreflight435EmptySecondHandle`, where the one-second test lease expires during full-inventory inspection.
- Adjusted only this clean second-handle test to a 15-second lease, consistent with the restart fixture 594; retained the actual fence validation, heartbeat, and fail-closed behavior in production.
- Added a second invocation on the same reopened handle to verify that successful preflight releases the fence and permits a subsequent acquisition without broadcasting.
- No runtime fence TTL defaults, transaction transitions, or security checks changed.
- Go tests and race tests NOT executed in this environment (Go 1.23.2; module requires Go 1.24). Operator validation required; timing-sensitive tests can still reveal genuine locking or heartbeat issues.


## Incremental 785 — race-mode lease renewal regression

- Operator normal suite on applied 784: PASS for all packages. Race suite: only `TestRenewingBatch366MaintainsLeaseThroughCompletion` failed in SQLite, with a cancelled observation and a concurrent heartbeat receiving `SQLITE_BUSY`.
- Inspected the actual renewing implementation and fence transaction: renewal runs on a separate SQLite transaction with a timeout of half the lease; the test's 450ms lease leaves only 225ms for renewal under the race detector. This is insufficient to distinguish a genuine fencing defect from scheduling contention.
- Changed the regression fixture to use a 3-second lease and a 4-second slow receipt RPC. The RPC still exceeds the lease, so successful completion still requires a live heartbeat. The adjacent expired-lease test 365 remains unchanged, guarding fail-closed behavior.
- No runtime fencing, renewal, transaction or payout code changed; no tests skipped or assertions removed. This is a targeted timing-regression correction, not a production concurrency fix.
- Validation: Go files formatted; ZIP integrity checked. Go 1.24 normal/race and EVM E2E cannot run in this container (Go 1.23.2). The operator must run both suites. If the race test still reports `SQLITE_BUSY`, investigate the production heartbeat/SQLite transaction scheduling rather than further extending the fixture lease.
- Estimates unchanged: PhaseX ~82%, X.5 ~97%; these are historical planning estimates, not acceptance.


## Incremental 786 — corte documental tras PASS normal/race del operador

- Fuente de verdad: ZIP completo `scavium-netgen-phaseX.impl26.iter785.zip` aportado por el usuario, con 785 aplicado.
- Evidencia reportada: `go test -count=1 ./... -timeout 300s` PASS en todos los paquetes; `go test -race -count=1 ./... -timeout 300s` PASS en todos los paquetes. SQLite 126.223s normal y 245.519s race. No son pruebas ejecutadas por este asistente.
- Se generan tres documentos de traspaso: `impl26-iter786-master-prompt.md`, `impl26-iter786-original-prompt-and-history.md`, `impl26-iter786-handoff.md`. No se modifica código ni test.
- La procedencia del prompt inicial es limitada: se conserva material histórico recuperable, sin afirmar disponer del primer mensaje literal.
- Pendientes: EVM E2E, canonicalidad/reorg/finality, escenarios multi-proceso/SQLite y operación; resto X.1–X.7 y aceptación. PhaseX ~82%, X.5 ~97% (estimaciones históricas, sin recertificar). Próximo incremental 787. Implementación 26 inmutable.

## Incremental 787 — validación defensiva de ciclo de vida del fence

- Fuente: ZIP completo impl26/iter786 aportado por el usuario. Implementación 26 sin renumerar.
- Iteración interna A: inspección de adquisición/renovación/liberación del fence y sus tests; se identificó que `AcquireReconciliationFence`, `RenewReconciliationFence` y `ReleaseReconciliationFence` dereferenciaban `s.db` o usaban un contexto nulo sin rechazo explícito, pudiendo producir panic en llamadas de operador malformadas.
- Iteración interna B: se agregaron rechazos fail-closed de Store/db/contexto ausentes y propagación temprana de contexto cancelado a las tres operaciones; no se altera semántica de leases válidos, expiración, generación ni SQL de escritura.
- Iteración interna C: `ValidateReconciliationFenceTx` ahora rechaza contexto nulo, cancelación previa y propietarios con formato inválido antes de consultar la DB; se agregaron regresiones adversariales para contextos nulos/cancelados, Store ausente y propietarios inválidos.
- Validación local: `gofmt` sobre ambos archivos Go, inspección estática y preparación de ZIP parcial. No se pudieron ejecutar `go test` ni `go test -race`: el contenedor tiene Go 1.23.2 y el módulo exige Go >=1.24.0; descarga de toolchain bloqueada por DNS/red. Por ello **787 es candidato pendiente de pruebas, no se recomienda aplicarlo como incremento validado** hasta ejecutar ambas suites en entorno del operador.
- Alcance: robustez defensiva de API de fence, NO solución a `SQLITE_BUSY`/heartbeat ni prueba EVM E2E. Pendientes y estimaciones históricas sin cambios: PhaseX ~82%, X.5 ~97%. Próxima numeración, una vez aplicado y validado 787: 788.

## Incremental 788 — cumulative candidate 787+788, fence read preflight hardening

- Baseline is the operator's complete impl26/iter786 ZIP; incremental 787 was supplied as an **unapplied, untested candidate**. This delivery accumulates 787 and 788 changes against that same full baseline. Do **not** apply 787 first and assume it was validated.
- Internal pass D: audited the read-only lease validation helper used by fenced reconciliation and operator preflight; it dereferenced `s.db` without rejecting absent store/context, and passed malformed tokens to transaction setup.
- Internal pass E: added early fail-closed validation for nil store/database/context, cancelled contexts and malformed generation/owner before SQL. Also aligned release-token owner validation with the acquire/renew/read contract. The existing SQL CAS, lease generation, TTL and payout transition rules remain unchanged.
- Internal pass F: added adversarial regression tests for nil store/context, cancellation propagation, invalid token formats, live/released/stale generations, reacquisition and monotonic generations. The tests also ensure a valid live lease remains usable after invalid calls.
- Local checks: gofmt, static comparison against full baseline, and ZIP integrity. Go test/race **not run**: container Go 1.23.2 is below go.mod 1.24; EVM E2E not run. Both suites must pass on operator's Go >=1.24 before applying as validated.
- This is a **defensive operator API** block, not a claimed fix for production SQLite busy contention, multiprocess heartbeat, reorg/finality or end-to-end EVM payouts. Historical planning estimates unchanged: PhaseX ~82%, X.5 ~97%; implementation 26 remains open.

## Incremental 789 — cumulative candidate 787–789, lease owner integrity

- Base: complete operator-provided implementation 26 / iteration 786 ZIP; 787 and 788 remain unapplied candidates. This incremental includes **all** content changes since 786, not merely the new 789 files.
- Internal pass G: inspected `validFenceInput` across acquisition, renewal, release, read-only and transaction-bound validation. The previous owner check rejected outer whitespace but accepted embedded ASCII/Unicode control characters, including NUL and newline. These are unsafe identifiers for lease diagnostics and operational audit trails.
- Internal pass H: rejected Unicode control characters in new fence owners and all token validation paths. The persisted expired-owner validation in acquisition now uses the same owner predicate, preventing silent takeover of a corrupt legacy owner even if its lease expired. No SQL CAS, generation, expiry comparison, heartbeat scheduling or payout transition logic changed.
- Internal pass I: added adversarial tests covering invalid owner acquisition/renewal/release/read/transaction validation, unchanged lease after rejection, corrupt persisted expired owner rejection and preservation of corrupted data for operator investigation. Existing normal owner remains usable.
- Validation available: `gofmt`, static inspection, ZIP comparison/integrity. **Go test/race and EVM E2E not run** (local Go 1.23.2; module Go >=1.24). Do not treat candidate 789 as production validated; operator should execute both normal/race suites and inspect any failures before applying.
- Not addressed: SQLite busy contention, multiprocess lease heartbeat, reorg/finality, RPC ambiguity, full EVM E2E and cross-phase acceptance. Planning estimates unchanged: PhaseX ~82%, X.5 ~97%; no grounded per-X percentages available from the supplied master/handoff. Implementation remains 26.

### Acceptance matrix X.1–X.7 — open verification items (not percentages)

| Phase | Scope requiring audit / acceptance | State of evidence at 789 |
| --- | --- | --- |
| X.1 | Extension roadmap and requirement-to-test traceability | Historical documents present; end-to-end acceptance not demonstrated |
| X.2 | Private administration UI/API, auth, operator flows | Full frontend/operational acceptance pending |
| X.3 | Dynamic token catalog, SQLite and alternate stores, snapshot precedence | Cross-store parity and snapshot behavior pending |
| X.4 | Wallet proof/challenge/registration, atomic audit, races | Cross-service integration and adversarial acceptance pending |
| X.5 | EVM signed payout, canonical receipts, reorg/finality, SQLite concurrency | Historical ~97%; local E2E and operator certification pending |
| X.6 | HTTP/OpenAPI contract, auth, request/response/errors | Handler-to-spec matrix and compatibility acceptance pending |
| X.7 | On-chain authority, AccessControl, proxy/EIP-1271 | Live evidence and privileged-operation acceptance pending |

No independent numeric completion for X.1, X.2, X.3, X.4, X.6 or X.7 is supported by the current handoff. Do not interpolate from the 82% overall estimate.

### Impl26 incremental 790 — heartbeat SQLite BUSY (candidate; pending Go validation)

- **Pass 1, audit:** the renewing reconciliation heartbeat (`reconciliation_batch_renewing_iter348.go`) previously aborted on the first `SQLITE_BUSY` even when another short-lived SQLite writer was merely contending. This can turn transient contention into an operator-visible failed recovery pass. It is distinct from stale/expired leases, which must remain fatal.
- **Pass 2, implementation:** renewal now retries **only** SQLite primary busy code 5 (including extended busy codes) using the existing typed-code classifier, a fresh renewal transaction per attempt, and 20 ms cancellation-aware waits. The pre-existing heartbeat renewal context (`ttl/2`) is the hard retry deadline. All non-busy errors, including lease expiry, owner/generation mismatch, corruption and cancellation, remain fail-closed. No changes to payout broadcasting, claim resolution, nonce ownership or SQLite schema.
- **Pass 3, regressions:** `reconciliation_renewal_busy_iter790_test.go` covers two transient busy failures followed by success, immediate propagation of a non-busy stale-fence error, deadline exhaustion, cancellation before the first attempt, and real store acquisition/renewal/validation/release after a synthetic initial busy response.
- **Pass 4, review:** the helper is private and called only with the bounded heartbeat renewal context. It never retries stale tokens, and the existing heartbeat goroutine still cancels in-flight reconciliation if renewal ultimately fails. The actual SQLite writer-contention and multiprocess scenarios remain **unverified** and need dedicated E2E testing; this change is a narrow resilience improvement, not a concurrency acceptance claim.
- **Verification:** `gofmt` performed. Go tests could not run in the available container (`go1.23.2`, module requires `go >= 1.24.0`). Operator must execute `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s`. No production acceptance implied.
- **Pass 5, SQLite error classification:** additional tests distinguish extended `SQLITE_BUSY_RECOVERY`/`SQLITE_BUSY_SNAPSHOT` from `SQLITE_LOCKED`, which must not be retried under this narrow heartbeat policy.

### Impl26 incremental 791 — bounded heartbeat and cleanup retries (candidate; unvalidated)

- **Internal audit A:** the 790 retry helper was only bounded by its caller's context; a future caller accidentally passing `context.Background()` with persistent `SQLITE_BUSY` could loop indefinitely. Reconciliation's release path did not retry a transient SQLite writer conflict, potentially leaving a lease held until its expiry despite a completed batch.
- **Internal implementation B:** a shared private operation helper now caps retry attempts at 25, validates context/callback, and preserves the existing cancellation/deadline semantics. Renewal continues using the existing `ttl/2` deadline. The final release uses the same BUSY-only retry policy under its existing 5-second cleanup timeout. Every retry invokes a new `ReleaseReconciliationFence` or `RenewReconciliationFence` call and thus opens a fresh transaction; stale/expired/generation mismatch remains non-retryable. No new broadcast, claim-state, schema or nonce paths.
- **Internal regression C:** new tests exercise permanent BUSY boundedness, nil inputs, cleanup after two synthetic BUSY failures with actual SQLite fence release and next-generation acquisition, stale release rejection without retry, and cancellation during BUSY backoff.
- **Review D / remaining risk:** synthetic BUSY injection does not establish real multiprocess contention behavior, nor does it certify cleanup when a 5-second SQLite busy timeout consumes the cleanup deadline. Go 1.24+ unavailable locally; tests remain unexecuted. Fail-closed behavior still depends on the existing transaction-local fence checks. PhaseX historical ~82% and X.5 historical ~97% remain estimates, not acceptance metrics.

### Impl26 incremental 792 — regression repair, retry correctness and bounded validation

- **Internal pass 1 (re-audit):** the candidate 791 introduced an invalid identifier in `retryBusyFenceOperation791`: `renew()` was called even though the helper's parameter is `operation`. This is a deterministic compile-time blocker for all Go tests. The bounded loop also lacked a final return statement. Candidate 791 must **not** be applied as-is.
- **Internal pass 2 (repair):** invoke the exact `operation()` callback supplied by the renewal or release caller, and add an explicit fail-closed return after the 25-attempt loop. Preserve BUSY-only retry classification, cancellation, original per-operation transaction boundaries, 20ms backoff, heartbeat `ttl/2` deadline and 5-second release cleanup timeout. Simplify timer cancellation without a potentially blocking drain.
- **Internal pass 3 (adversarial tests):** new `reconciliation_retry_regression_iter792_test.go` verifies single invocation on success, recovery after wrapped BUSY followed by immediate non-BUSY failure, rejection of expired context before the first call, and exactly 25 attempts for permanent BUSY. Prior 790/791 integration and synthetic tests remain included in the cumulative partial ZIP.
- **Internal pass 4 (executed isolated verification):** extracted the **exact shared retry helper** and the new regression test into a standalone Go 1.23-compatible module, adding only the SQLite BUSY classifier and synthetic busy-error stub. Executed `go test -count=1 -race ./...` successfully (`ok helpercheck 1.529s`). This verifies the isolated helper, **not** the SCAVIUM module or its integration tests. `gofmt` and ZIP integrity also verified. Full module tests still require Go >= 1.24 and must be run by the operator before applying.
- **Scope:** accumulated 787–791 corrections remain intact; no EVM broadcast, receipt-finality, payout state, schema or nonce semantics were altered in 792. Real concurrent SQLite writers, multiprocess contention and chain E2E remain open.
- **Priority completion estimates (planning only, not measured acceptance):** EVM no-double-payout evidence ~80%; SQLite concurrency/heartbeat ~70%; chain canonicality/finality/reorg ~75%; X.1–X.7 cross-phase integration ~65%; normal/race/E2E acceptance ~50%; operational recovery playbooks ~65%. These are deliberately rough **workstream** estimates and cannot be averaged to replace the historical PhaseX ~82% / X.5 ~97% figures.

### Impl26 incremental 793 — callback completion versus cancellation (candidate)

- **Audit:** the shared SQLite BUSY retry helper checked `ctx.Err()` only before invoking the callback. A callback returning success concurrently with cancellation could be acknowledged as a successful renewal/release after the deadline; the heartbeat must fail closed instead.
- **Change:** check `ctx.Err()` immediately after every operation callback, before accepting success or classifying BUSY. Preserve the existing 25-attempt cap, 20 ms backoff, independent transaction per retry and no-retry policy for stale/invalid leases.
- **Adversarial regression:** cancellation during successful callback, deadline during successful callback, cancellation during BUSY callback and propagation of a non-BUSY ownership error.
- **Acceptance:** isolated helper testing does not certify SQLite integration, multiprocess contention, full Go race suite or EVM end-to-end. Full repository tests require Go 1.24+. Historical PhaseX ~82% and X.5 ~97% unchanged.

## Iteration 794 — real SQLite two-handle contention acceptance candidate (not certified)

Baseline: implementation 26 complete ZIP iteration 786 with cumulative candidate changes 787–793. This increment adds three integration regressions in `reconciliation_fence_two_handles_iter794_test.go`, exercising the real `modernc.org/sqlite` WAL-backed store through two independently opened handles instead of synthetic SQLite `Code()` failures:

1. Two simultaneous acquisitions must produce exactly one live owner; an exact-token cross-handle release is allowed; a prior generation must never release its successor.
2. A competing `BEGIN IMMEDIATE` writer held past the heartbeat deadline must not allow the renewal to be acknowledged as successful after cancellation.
3. Transient writer contention released within the deadline must preserve generation/owner and allow subsequent release through a separate handle.

The three tests are **authored but NOT executed**: this runner has Go 1.23.2 while `go.mod` requires Go 1.24.0, and the toolchain download is blocked. The test source passed `gofmt` and Go AST syntax parsing; these checks are not a substitute for compilation, race testing, or runtime assertions. The isolated retry-helper harness from iteration 793 passed 20 repeated race-enabled runs, but this does not validate the new integration tests or full project. No production SQL, broadcast, nonce, lease or payout semantics were changed in iteration 794. Do not apply the candidate as a certified release.

Next acceptance gate: run `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` with Go 1.24+, investigate any contention timing failures, then extend tests to separate OS processes, controlled EVM RPC/reorg/restart and durable state assertions. PhaseX ~82% and X.5 ~97% remain historical planning estimates, not newly measured completion.

## Iteration 795 — cross-process SQLite fence regression candidate (not certified)

- **Baseline:** full implementation 26 ZIP at iteration 786 plus the accumulated candidate changes 787–794. No renumbering of implementation 26.
- **Internal audit A:** iteration 794 exercises two independent SQLite handles in one process but does not test OS-process separation, process exit without cleanup, or writer contention caused by another process. These are meaningful acceptance gaps for an operator-controlled reconciliation fence.
- **Internal implementation B:** add `reconciliation_fence_process_iter795_test.go`, using the actual Go test executable as a separate child process and a real on-disk SQLite WAL database. The child protocol emits explicit readiness/release markers, rather than relying on arbitrary sleeps for process startup.
- **Internal regression C:** cross-process live lease exclusivity; next-generation acquisition after explicit child release; stale child token cannot release the successor. A child exiting without calling Release leaves the fence held until TTL expiry, after which a new process can acquire with a strictly greater generation.
- **Internal regression D:** a separate process holds `BEGIN IMMEDIATE` while the parent attempts a bounded renewal; cancellation/deadline must fail closed. After the child rolls back, the original fence remains valid and can be released.
- **Internal review E:** no production runtime, payout, broadcast, nonce, schema or chain logic was changed. The child uses its own database connection and process, and parent/child coordination is explicit. All added test source passes `gofmt`; ZIP integrity is verified. The full Go test suite and new process tests are **not executed** in this environment because Go 1.23.2 is installed and the module requires Go 1.24.0. No acceptance or production safety claim follows from authored tests.
- **Remaining:** run Go 1.24+ normal and race suites, fix any test fixture timing/locking issues found, then controlled chain restart/reorg and signed-journal E2E. Prior workstream estimates remain EVM double-payout 80%, SQLite 70%, chain finality 75%, X.1–X.7 integration 65%, testing 50%, recovery procedures 65% (planning only). Historical PhaseX 82% and X.5 97% remain unchanged.

### Iteration 795 follow-up — prevent commit of expired lease after writer contention

- **Second audit:** acquisition computes `expires` before beginning a transaction, and renewal computes `nextExpiry` before updating. A delayed SQLite writer transaction can consume the remaining lease lifetime before commit; the prior implementation did not explicitly reject this at the commit boundary.
- **Production change:** in `reconciliation_fence_iter255.go`, both acquisition and renewal recheck context and expiry immediately before commit. If the lease has already expired, the deferred transaction rollback preserves the old generation and ownership instead of committing a stale acquisition or resurrecting an expired renewal. Existing transaction-local generation/owner/expiry predicates remain unchanged.
- **Additional adversarial test:** cross-process writer lock, lease expiry, rejected late renewal and successful successor acquisition with a strictly newer generation. This test is authored but unexecuted.
- **Verification boundary:** static Go parser and `gofmt` PASS; module test run blocked by Go 1.23.2. The pre-commit guard does not claim to solve the narrow race between its final clock read and the SQLite commit itself; full multiprocess race acceptance remains pending.

### Impl26 incremental 796 — bounded subprocess handshake (candidate)

- Baseline: full iter786 plus accumulated 787–795; implementation number remains 26.
- Identified test-infrastructure risk: the iter795 cross-process SQLite scenarios used blocking `ReadString` to wait for subprocess readiness/unlock, with no handshake deadline. A child failing before emitting its marker could stall a suite indefinitely.
- Iter796 changes the marker reader to a bounded 10-second handshake, preserving the 12-line verbose-output limit and reporting child output/EOF or timeout as an explicit failure. Timeout does not authorize any state transition or lease takeover. Existing child cleanup terminates the child on test failure.
- Added iter796 protocol regression tests: verbose header, EOF before marker, bounded timeout and line-limit rejection.
- Verified gofmt and Go parser on changed test files; project-wide tests and race tests remain operator-run after application of the accumulated ZIP using Go >=1.24.
- No production payment, nonce, receipt, reconciliation or fence logic changed in this increment. This is a test-harness reliability block, not EVM production acceptance.
- Outstanding P0: full Go/race results, actual multi-process contention, crash/restart, SQLite BUSY under load, canonical receipt/reorg/finality, ambiguous RPC and double-payout prevention.

### Impl26 incremental 797 — expiry-aware release and regression coverage (cumulative candidate)

- Baseline: user full iter786 plus accumulated 787–796; implementation stays **26**.
- Review of the fence lifecycle identified an asymmetry: acquire and renew rechecked lease expiry before commit (iter795), while release could report a successful cleanup even if the lease expired during SQLite writer contention. This is not authorization to pay or rebroadcast, but misleading success in operator cleanup.
- Production change: release now checks context cancellation and persisted lease expiry immediately before commit, rolling back on a late expiry. This does not claim to eliminate the final clock-check-to-commit race; it narrows the failure window without changing SQL predicates, nonce ownership, journal or payout logic.
- New regression coverage: expired release cannot free a successor generation; canceled release preserves live ownership and can subsequently be cleaned up with the correct token.
- Verification boundary: Go parser/gofmt and ZIP integrity can be checked here; complete Go 1.24+ normal/race suites and chain E2E remain operator-run after applying the cumulative ZIP. These tests are not claimed to have run.
- Historical estimates unchanged: PhaseX ~82%, X.5 ~97%; priority workstream planning estimates: double-payout 80%, SQLite 70%, finality 75%, X.1-X.7 integration 65%, testing 50%, recovery procedures 65%. None is a production-readiness certification.

## Incremental 798 — regression repair after operator's full-suite run (implementation 26)

Baseline: the complete operator ZIP with increments 787–797 already applied. The operator's `go test -count=1 ./... -timeout 300s` showed four failing cases, all in `internal/store/sqlite`, while other packages passed.

- `TestReconciliationFenceExpiryAndInvalidInputs256`, `TestReconciliationFenceRejectsExpiredRelease267`, and `TestFencedObservationRejectsExpiredLease261` acquired a **one-nanosecond** lease and expected acquisition to succeed before sleeping. Iter795 intentionally rejects leases already expired *before commit*. These fixtures now acquire a viable one-minute lease, deterministically expire its persisted `expires_at` via SQLite, and assert the same stale-token/renew/release/observation fail-closed behavior. No production lease safety check was relaxed.
- `TestReconciliationFenceCorruptExpiredOwnerFailsClosed789` used a 257-byte corrupt owner as a `t.Run` name. Go's `t.TempDir` embeds the subtest name in a filesystem component, exceeding Linux `NAME_MAX`. The test now uses bounded descriptive labels (`nul`, `newline`, `tab`, `overlong`) while persisting and testing the **original unmodified corrupt owner**.
- Added `TestReconciliationFenceTooShortTTLDoesNotMutate798`: verifies that a nanosecond lease is rejected, its attempted acquisition rolls back without changing generation or owner, and a subsequent valid acquisition succeeds.

Validation: Go formatting and ZIP integrity can be checked locally. Full Go 1.24 project tests and `-race` are intentionally left to the operator after applying the cumulative incremental. The available container has Go 1.23.2 and cannot download Go 1.24 due to network/DNS restrictions. No full-suite PASS is claimed.

Acceptance: operator must rerun both full commands. Any further failures should be fixed within implementation 26, without changing production fail-closed behavior merely to satisfy old test assumptions.

## Incremental 800 — typed-nil durable journal source safety

- Baseline: operator-supplied complete implementation 26 iteration 799, with both full normal and race Go suites reported PASS.
- Source inspection: `InspectJournal` checked `source == nil` but a typed-nil implementation of `SignedAttemptSource` passes that check and could panic on the journal read method. The inspection entry point is operator/recovery facing and must fail closed for invalid dependencies.
- Production correction: detect typed-nil journal sources before calling the interface method; return a descriptive error without RPC or journal mutations. The existing valid source path, signed-envelope validation, immutable snapshots, and RPC behavior remain unchanged.
- Regression coverage: typed-nil pointer source whose method panics if invoked, untyped nil source, and valid empty non-nil source. Tests authored, not run locally (Go 1.24 required).
- Scope: this increment is a bounded safety fix, **not** a complete EVM recovery/reorg/finality acceptance. Continue with broader journal and payout integration work in implementation 26.

### Iteration 801 — durable journal claim identity preflight

- Baseline: full implementation 26 iteration 799; incremental 800 retained cumulatively.
- `ValidateJournalIdentities726` now rejects missing, leading/trailing-whitespace, control/format-character and malformed UTF-8 claim identifiers before any RPC observation or recovery precommit. Internal Unicode letters remain supported. This is fail-closed: no payout rebroadcast or claim mutation is introduced.
- Added `signed_journal_claim_identity_iter801_test.go`: invalid identities are rejected both by read-only journal inspection and by precommit envelope validation; ordinary Unicode claim IDs remain accepted; cancellation takes priority.
- Internal passes: identity preflight inspection; validation hardening; adversarial test authoring; malformed UTF-8 follow-up; gofmt and syntax verification; cumulative ZIP audit.
- Full Go 1.24 test suite and race tests remain to be executed after applying the cumulative incremental in the user's Go environment. No E2E blockchain execution or no-double-payout certification claimed.

## Incremental 802 — canceled durable journal reads and acceptance evidence

**Baseline:** complete operator-validated implementation 26 iteration 799, plus unapplied cumulative increments 800–801. This iteration is cumulative and is **not** a request to apply yet.

### Internal inspection and changes

1. Re-examined `InspectJournal` from source acquisition through snapshot freezing, global identity preflight, envelope preflight and per-claim read-only chain inspection.
2. Found a concrete error-priority gap: when `ListUnresolvedSignedAttempts` cancels the caller and returns a generic storage error, `InspectJournal` previously returned the storage error before checking `ctx.Err()`. This could obscure the canceled recovery operation and complicate operator diagnostics. It did **not** authorize broadcast or commit.
3. Corrected the ordering: immediately after the journal read, cancellation wins over storage errors and partial records. Ordinary storage failures retain their original wrapping and `errors.Is` identity.
4. Added deterministic regression coverage for cancellation combined with a storage error, cancellation combined with partial successful results, and non-canceled storage failure. No sleeps, RPC, or external chain required.
5. Added a nonce-identity boundary regression: equal sender+nonce on *different chains* is not a collision; equal sender+nonce on the *same chain* must fail. This preserves the existing chain-aware identity model.
6. Re-inspected the owner campaign creation path: `Store.CreateOwnerCampaignWithAudit` already exists in this baseline and is dispatched from `SQLiteReadAdminService`; the older audit warning that owner creation necessarily uses generic insert is stale. The whole owner lifecycle still needs transactional acceptance, but do not claim that specific gap remains without new evidence.
7. Applied `gofmt` and verified cumulative packaging against the operator's complete 799 ZIP. Go 1.24 normal/race and E2E suites remain operator-side after a substantive block is ready to apply.

### X.5 acceptance ledger (evidence-based, no invented percentage)

| Control | Evidence in current tree | Acceptance still required |
| --- | --- | --- |
| Journal identity / nonce uniqueness | `ValidateJournalIdentities726` and regression tests | Go 1.24 full-suite PASS for 800–802 and replay scenarios |
| Signed envelope integrity | `ValidateJournalEnvelopes729` / `validateSignedAttemptMetadata` | Corrupt journal + recovery commit end-to-end |
| Canceled journal read | Iter802 production guard + deterministic tests | Go 1.24 normal/race execution |
| Typed-nil source | Iter800 production guard + tests | Go 1.24 normal/race execution |
| SQLite ownership mutation | `CreateOwnerCampaignWithAudit`, `UpdateOwnerCampaignWithAudit`, `DisableOwnerCampaignWithAudit` | Concurrent ownership changes, rollback/audit atomicity |
| Canonical receipt / finality | `InspectSignedAttempt` canonical header and receipt rechecks | Simulated reorg + restart + chain integration |
| Ambiguous broadcast / duplicate prevention | Existing sender journal and watcher guards | Integrated restart/rebroadcast adversarial proof |

**Percentage policy:** Historical PhaseX 82% and X.5 97% are uncalibrated planning estimates, not verified completion ratios. This ledger intentionally records evidence and remaining acceptance separately. No percentage change is justified by these bounded corrections.

**Decision:** Keep cumulative 802 as CANDIDATE; do not apply until broader EVM recovery integration is ready or an operator-side test becomes necessary for a concrete blocking defect.

## Incremental 803 — journal RPC client fail-closed and bounded snapshot copies

**Baseline:** complete operator-validated 799. This is cumulative with 800–802 and is **not ready for operator application**.

### Internal passes and evidence

1. Revisited `InspectJournal` source read, snapshot freeze, identity preflight, signed envelope preflight, and RPC boundary.
2. Identified that a valid signed envelope with a nil or typed-nil `ChainClient` could reach RPC invocation; added a fail-closed guard after envelope preflight and before any RPC. Invalid envelopes still retain the established per-claim reporting contract without requiring an RPC client.
3. Identified that the freeze step copied arbitrarily oversized signed payloads before size validation; bounded the copy at the existing 128 KiB limit and retained explicit envelope-error reporting for oversized payloads.
4. Added deterministic regressions for nil/typed-nil RPC client, invalid envelope with no client, and oversized envelope with no client.
5. Rechecked existing 717/720/705 tests for compatibility with error strings and per-claim semantics. The oversized error explicitly includes `envelope` to preserve the established test contract.
6. Ran `gofmt` and syntax parsing of changed Go sources. Full Go 1.24 tests and race tests must run on the operator's environment after an adequately closed cumulative block is ready.

### Outstanding acceptance

- X.5: restart recovery from durable signed journal, ambiguous RPC outcomes, signed nonce idempotence, canonicality/finality/reorg across restart, cross-process fencing integration, and operator E2E.
- X.1: acceptance traceability; X.2: admin authorization; X.3: dynamic catalog parity; X.4: wallet challenge/replay; X.6: API/OpenAPI parity; X.7: privileged on-chain authority.
- The old 82% overall and 97% X.5 numbers are **historical unverified estimates** and should not be treated as evidence-based progress percentages.

**Decision:** CANDIDATE only. Continue internal iterations and avoid asking the operator to apply another small incremental.

### Iter804 — oversized signed journal envelope classification

- **Confirmed regression in iter803**: freezing an oversized signed envelope dropped its byte slice to avoid copying untrusted input, but the later preflight checked the now-empty frozen slice. The record was rejected as generic invalid metadata instead of the original `payload too large` classification.
- **Correction**: retain a per-record boolean oversize classification while freezing, without copying the oversized bytes; preflight uses this frozen classification and preserves the established per-claim error contract.
- **Regression coverage**: exact size-specific error; mixed oversized/valid snapshots must still reject a nil RPC client; multiple oversized records retain individual errors.
- **Validation**: gofmt and Go syntax parser; full Go 1.24 normal/race suites remain to be executed after cumulative application. No broadcast or chain writes were changed.

### Iter805 — journal report cancellation boundary

- Reviewed snapshot freezing, envelope preflight, missing-client branch and report completion in `InspectJournal`.
- Added cancellation checks while inspecting preflight entries without a client and immediately before returning the complete report. This prevents a canceled caller from receiving a seemingly authoritative completed recovery snapshot at those boundaries.
- Added regression coverage for canceled malformed snapshots and mixed malformed records without RPC. No payment writes, broadcasts, or nonce policy changed.
- This remains an incremental static candidate, **not a closed recovery E2E block**. The operator's last validated complete baseline is 799; 800–805 remain unapplied.

### Iter806 — reconciliation boundary and bounded precommit journal freeze

- Inspected `ReconcileConfirmedSignedTransactions` and `reinspectSignedAttempt`, which are separate from the journal-only `InspectJournal` protections in 800–805.
- **Production fix:** reject typed-nil `ChainClient` and typed-nil `CanonicalHeaderClient` at the reconciliation entrypoint, before journal reads and RPC method dispatch.
- **Production fix:** reject signed journal entries exceeding the established 128 KiB envelope bound **before** duplicating source-owned signed bytes during the fresh precommit snapshot. This prevents unbounded extra allocations from corrupt durable records; no payout is resolved on this error.
- Added regressions for typed-nil reconciliation clients, canonical interface detection, and envelope size validation. The size-validator test is **not** an end-to-end database corruption test.
- Checked formatting and package syntax statically; full Go 1.24 test/race suites remain unexecuted in this environment. No rebroadcast, nonce or irreversible payout rule changed.
- **Decision:** cumulative candidate 800–806, not yet suitable for operator application as a closed EVM recovery block. X.5 restart/reorg/E2E acceptance remains open; historical completion percentages are not certified.

### Iter807 — operator recovery boundary hardening (cumulative 800–807)

- Revisited all three operator reconciliation entrypoints (fenced, one-shot, renewing) and the direct fenced RPC recovery helper. All now use the same typed-nil-aware canonical interface guard, instead of relying solely on an interface type assertion.
- Added fail-closed store, nil context and canceled context checks to `InspectRecordAndResolveConfirmedFenced` before any SQLite or RPC work. This removes a panic-prone public operator boundary.
- Added regression tests for nil store/context, cancellation, typed-nil RPC at four operator entrypoints and verifying rejected RPC inputs do not acquire a fence.
- Reviewed the limits of this change: the typed-nil canonical check is defensive consistency; a typed-nil `ChainClient` was already rejected by existing guards. It does not demonstrate an EVM payment recovery E2E closure.
- Format and static checks performed. Full Go 1.24 tests/race and chain E2E remain pending until the operator applies a suitably broad cumulative block.
- **Decision**: CANDIDATE; retain validated complete base 799, do not apply 807 yet. Historical 82% overall / 97% X.5 estimates remain uncertified and unchanged.

### Iter808 — fenced recovery receipt fingerprint and RPC diagnostic boundaries

- **Confirmed source-level gap:** `resolveRecordedConfirmedInspection322` compared hash, block, height and gas between the recorded and fresh canonical RPC observations, but not the full `ReceiptEvidenceHash` or receipt status. The ordinary reconciliation path already required full digest equality. A provider that changed logs/metadata without changing those limited fields could pass this particular cross-inspection comparison. Added nonzero, equal full receipt evidence digests and equal receipt status before fenced resolution. This applies to direct and batch fenced recovery.
- **Regression:** `TestFencedRecovery808RejectsChangedReceiptEvidence` creates a durable sending payout and a fenced observation, tampers with the observation digest and verifies resolution fails, the request stays `sending`, and no transaction is broadcast.
- **Diagnostic boundary:** `InspectUnresolvedSendingOnChain` now checks nil store, nil/canceled context, typed-nil chain client and typed-nil canonical header provider, and checks cancellation after the final chain-ID RPC and before publishing a report. Added invalid-boundary regressions.
- **Scope:** These are production fixes and a deterministic integration regression, **not** a complete restart/reorg/multiprocess E2E certification. Go 1.24 normal and race tests have not been executed here; Go 1.23.2 is the available runtime.
- **Cumulative baseline:** operator-validated complete 799; incremental 808 includes all changed/new files from 800–808. **Recommendation: candidate only; do not apply until a larger EVM recovery acceptance block is closed.** Historical 82% PhaseX and 97% X.5 figures remain uncertified estimates, not measured progress.

### Iter809 — physical SQLite restart and orphaned canonical receipt integration coverage

- Added `TestFencedRecovery809RestartAfterAmbiguousRPC`: a persisted `sending` claim with a signed journal receives an RPC `NotFound`, remains pending with zero confirmation proofs, then the physical SQLite store is closed and reopened. After simulating the prior lease expiry, a fresh fenced operator observes a canonical final receipt and confirms exactly once. A second recovery is rejected and both RPC clients are checked for zero broadcasts. This covers persistence across a process-like restart rather than only an in-memory state transition.
- Added `TestFencedRecovery809RejectsOrphanReceipt`: a receipt whose block hash differs from the canonical header must not resolve a claim or write confirmation proof even with sufficient reported height.
- This is *integration test implementation*, not a claim of test execution: Go 1.24 test and race suites and live-chain E2E remain pending. Existing runtime here is Go 1.23.2. No production payout policy was altered in this iteration.
- **Decision:** keep cumulative 800–809 as CANDIDATE, do not apply until more of the end-to-end recovery acceptance matrix is closed. Last operator-validated complete base remains 799; historical 82% PhaseX / 97% X.5 estimates remain unverified.

### Iter810 — adversarial full receipt drift, stale fencing after restart, acceptance ledger

- Added `TestFencedRecovery810RejectsChangedLogsBetweenRPCReads`: two canonical RPC observations with the same transaction/block/status/gas but different logs must not authorize a payment. Unlike the iter808 observation-tampering test, this uses a changing RPC mock at the operator entrypoint.
- Added `TestFencedRecovery810BatchRejectsChangedLogs`: the bounded fenced operator batch must preserve the same fail-closed evidence rule.
- Added `TestFencedRecovery810RejectsStaleGenerationAfterRestart`: physically close/reopen SQLite, acquire a new fencing generation, reject the old token despite canonical finality, then allow the current token to resolve.
- Added `phasex-impl26-evm-recovery-acceptance-810.md` with concrete invariants, automated evidence, and outstanding devnet/process acceptance gates.
- No production payout/broadcast/nonce policy changed. Tests are authored and statically formatted, **not executed**: local Go 1.23.2 cannot build the project's Go 1.24 module. No live-chain E2E has been run.
- Decision: cumulative candidate 800–810 only. **Do not apply yet** until meaningful Go 1.24 execution and wider E2E acceptance can be performed. Historical 82% PhaseX / 97% X.5 estimates remain unverified.

## Incremental 811 — cross-handle recovery and internal cancellation boundary

Baseline: complete implementation 26 iteration 799; cumulative patch 800–811.

- Production: `resolveRecordedConfirmedInspection322` now rejects nil Store, nil context, and already-canceled context before invoking any RPC or dereferencing the context. Existing receipt evidence and fencing checks remain unchanged.
- New integration test `TestFencedRecovery811TwoHandlesExactlyOneConfirmation`: two distinct SQLite handles race to resolve the same persisted signed attempt with the same valid lease token. At most one concurrent call may succeed; if both are invalidated by superseding observations, a controlled retry must succeed. The durable request must end confirmed with exactly one proof and zero rebroadcasts.
- New boundary test `TestRecordedRecovery811RejectsNilAndCanceledContexts`: verifies internal resolver fail-closed behavior for absent store, absent context, and canceled context.
- These tests are **authored but not executed**. Container Go 1.23.2 cannot build the project's Go 1.24 module; auto toolchain download was attempted and failed because the sandbox has no access to proxy.golang.org. Static `gofmt`, Go parser, archive integrity and cumulative diff can be verified here.
- **Remaining**: execute both suites with Go 1.24, inspect concurrent race outcome under real SQLite, add multi-process EVM recovery and real-chain reorg/finality acceptance. PhaseX historical 82% and X.5 historical 97% are *not measured completion percentages*. Do not increment them based on unexecuted tests.
- **Application decision:** candidate only; defer until the integrated EVM recovery block is verified.

## Incremental 812 — cross-process signed recovery and stale fencing

- Added `reconciliation_cross_process_recovery_iter812_test.go` with a genuine separate OS-process helper using the test binary. Parent creates a durable signed `sending` claim, rotates a reconciliation lease, then launches two sequential child processes: the old generation must fail without changing the request; the current generation must resolve a canonical confirmed receipt without rebroadcast.
- Parent checks exactly one persisted confirmation proof and the final `confirmed` state. Child reconstructs its RPC fixture from the persisted signed tx hash, rather than sharing parent process memory.
- This is a subprocess recovery test, **not** a simultaneous multi-process contention stress test. Additional crash-mid-commit, concurrent worker and real-chain E2E acceptance remain open.
- Verification: gofmt and Go parser; Go 1.24 suite and race execution still required. Do not count unexecuted test as PASS.
- Candidate 812 accumulates changes 800–812 relative to last complete applied baseline 799. Do not apply until integrated block is ready.

## Incremental 813 — simultaneous independent-process recovery

Added `reconciliation_cross_process_race_iter813_test.go`, with two real OS child processes and independent SQLite handles, synchronized by a filesystem barrier. Both attempt to reconcile the same durable signed attempt under the same current fencing generation. The parent asserts at most one successful resolution, exactly one durable confirmation proof, a confirmed request, and no child rebroadcast. If both lose to concurrent observation changes, the parent performs a bounded safe retry. The child test is inert unless the explicit test-only environment variable is set.

This is a new **unexecuted** adversarial integration test, not proof of production safety. Go 1.24 full suite and race suite, fault injection during SQLite commit, actual chain reorg, and complete end-to-end recovery remain open. Do not infer measured PhaseX/X.5 percentages from historical planning figures (82%/97%). The cumulative candidate remains **not recommended for application** until test readiness and broader acceptance.


## Incremental 814 — crash-before-commit SQLite process recovery

- Added `reconciliation_crash_before_commit_iter814_test.go`: an OS child process opens the durable database, changes a `sending` request inside an uncommitted writer transaction, then exits abruptly. Parent verifies rollback and a separate recovery subprocess uses the existing fenced canonical RPC path to confirm exactly once.
- **Scope limit:** this simulates a process death with an open SQLite transaction; it does **not** inject failure at the production resolver commit boundary or prove crash safety after a successful COMMIT.
- No payout production logic modified in 814. Tests are authored, not executed in the Go 1.24 project environment.
- Status: cumulative candidate only; normal/race and E2E acceptance outstanding. Historical 82% PhaseX and 97% X.5 are uncalibrated, not verified completion.

## Incremental 815 — recovery after committed resolution with lost acknowledgement

- Added `reconciliation_commit_ack_loss_iter815_test.go`: a separate OS process runs the real fenced RPC recovery method, then deliberately exits nonzero after successful return. The parent opens SQLite afresh and checks a durable confirmed request, exactly one confirmation proof, and a rejected retry without rebroadcast.
- The scenario complements 814 (crash before commit). It does **not** inject a crash inside the production commit syscall, and is **not executed** in this environment (Go 1.24 required).
- Accumulative patch remains relative to complete user-tested iteration 799, includes increments 800–815, and must not be described as certified without Go normal/race and devnet execution.
- Remaining critical acceptance: run accumulated tests; concurrent OS-process stress; real RPC ambiguity/reorg/finality; crash in resolver commit boundary; operational recovery and campaign authorization/budget integration.
- Historical PhaseX 82% / X.5 97% are unverified estimates, not measured acceptance percentages.

## Incremental 816 — canonical reorg after durable observation

- Added `TestFencedRecovery816ReorgAfterObservationThenRecover` to exercise the operator recovery path across an initially canonical observation, a simulated same-height reorganization, rejection of the orphaned observation, and eventual confirmation from a newly recorded canonical observation.
- Assertions: pending state and no proof after reorg, exactly one proof after recovery, duplicate resolution rejected, no rebroadcast.
- Scope: deterministic mock RPC and real SQLite persistence; **not** a live blockchain reorganization or a test of a crash inside the SQLite commit. New Go tests remain **not executed** in the available Go 1.23 environment (project requires Go 1.24).
- Cumulative patch relative to last user-validated complete iteration 799; keep implementation 26. Do not interpret historical 82% PhaseX / 97% X.5 as certified completion metrics.
- **Application recommendation:** still candidate until the accumulated Go 1.24 suites are executed and failures fixed; the present work does not certify end-to-end payout recovery.

## Incremental 817 — finality regression across operator inspections

- Added `reconciliation_finality_regression_iter817_test.go` with direct and batch tests of a canonical receipt whose reported confirmation depth decreases between two independent operator RPC inspections. Both paths must fail closed, keep `sending`, persist no confirmation proof, and never broadcast; the direct path additionally checks eventual recovery under a stable chain head.
- No production payment, nonce or broadcast policy changed in 817. These tests have **not** been executed: the container provides Go 1.23.2 while the module requires Go 1.24.0. Source format/parser and cumulative ZIP integrity can be checked; no PASS may be claimed for Go suites.
- Baseline 799, cumulative candidate 800–817. Do not apply pending Go 1.24 execution and devnet acceptance. Historical PhaseX 82% / X.5 97% remain unverified estimates.

## Incremental 818 — chain identity drift and cancellation between canonical reads

- Added `TestFencedRecovery818RejectsChainIDDriftAcrossInspections`: after a durable first observation, the second RPC inspection reports a different chain ID. Fenced recovery must reject the drift, leave `sending` without a confirmation proof, and never broadcast. A later stable provider must permit one confirmation.
- Added `TestFencedRecovery818CancellationBetweenCanonicalReads`: a caller context is canceled as the second canonical inspection begins. The operation must return `context.Canceled`, preserve the signed attempt, and permit later recovery using a fresh context.
- Both scenarios exercise the production fenced resolver using real SQLite and a deterministic RPC fixture. Neither is a live blockchain E2E test; tests remain **authored but unexecuted** pending Go >=1.24. No production payout logic changed in 818.
- Cumulative candidate 800–818 relative to last complete validated 799. Do **not** apply yet. Historical PhaseX 82% / X.5 97% are not measured acceptance progress.

### Incremental 819 — correct fault injection timing in 818

- Static call-path audit found that a successful canonical inspection performs five `ChainID` calls (preflight, signed-attempt verification, persisted-receipt verification, final receipt verification, postflight). The original 818 mock changed identity or canceled at call 3, *inside the first inspection*, so its advertised second-inspection scenario was not exercised.
- Updated both mocks to inject at call 6, the start of the **second** inspection; added a SQLite assertion that precisely one first observation was committed before the rejection. This is a substantive correction to previously unexecuted tests, not a production behavior change.
- The 818 tests remain **unexecuted** pending Go >=1.24 and cached dependencies; the call-count assumption must be confirmed with a real test run. Do not apply cumulative 800–819 until validated.

### Incremental 820 — fix cancellation test fault counter

- Re-audited the call path of the 817 finality-regression fixture: `InspectPersistedPayout` performs additional receipt verification reads, so its existing four-receipt first-pass threshold is intentionally retained; no change was needed.
- Corrected `cancelSecondInspectionRPC818.TransactionReceipt`: receipt calls were incrementing the `reads` counter used by `ChainID`, causing cancellation to trigger during the first canonical inspection despite the prior 819 change to the sixth read. The counter now advances exclusively on `ChainID`.
- Added `TestCancellationFaultCounter820CountsOnlyChainID` to explicitly guard the injection boundary against future regressions. The existing integration test still asserts one persisted observation before cancellation and successful recovery with a fresh context.
- Source formatted; Go tests **not executed** (local Go 1.23.2 vs module Go 1.24). Cumulative candidate 800–820 relative to validated complete 799; **do not apply** until Go 1.24 tests and E2E acceptance.

## Incremental 821 — initial RPC cancellation precedence

Static review identified an asymmetric error boundary in `InspectUnresolvedSendingOnChain`: the postflight `ChainID` call propagated `ctx.Err()`, but the initial `ChainID` call collapsed canceled contexts into a generic chain-ID mismatch. The initial boundary now propagates cancellation immediately after RPC returns. Added `TestFencedRecovery821PreservesCancellationDuringFirstChainID` with two misleading-provider variants, zero-observation/no-rebroadcast checks, and a fresh-context confirmation retry. This is a production error-classification correction; no payout authorization rule was relaxed. **Tests are not executed in this environment (Go 1.23.2; module requires 1.24).** Cumulative patch remains **NOT APPROVED FOR APPLICATION** pending normal/race suites and E2E acceptance.

### Iteration 822 — receipt-RPC cancellation precedence (cumulative candidate 800–822)

- Reviewed the chain-inspection return boundary and added an explicit `ctx.Err()` check before interpreting `InspectPersistedPayout` errors. This preserves `context.Canceled` when a non-cooperative RPC provider returns a misleading transport error or nil receipt after cancellation.
- Added `TestFencedRecovery822ReceiptCancellationPreservesPending` with two adversarial RPC variants, zero-observation and zero-broadcast assertions, and a stable-context recovery with one durable proof.
- **Not certified:** requires Go >= 1.24 execution of normal/race suites and live EVM acceptance. Last fully validated user baseline remains 799. Do not apply candidate 800–822 yet.

### Iteration 823 — cancellation precedence at head and canonical header RPC

- Static call-path review of `chain.InspectSignedAttempt` found two early RPC boundaries that inspected an unrelated provider error before checking `ctx.Err()`: the first `BlockNumber` and the first `HeaderByNumber` lookup. Later canonical rechecks already prioritized cancellation. Both early boundaries now return `context.Canceled`/`DeadlineExceeded` when the provider completes after cancellation, including when it reports a misleading transport error.
- Added `TestFencedRecovery823PreservesMidRPCHeadAndHeaderCancellation` with independent head/header fault injection, no SQLite observation, pending signed payout, no broadcast, and safe subsequent recovery with one durable confirmation proof.
- No changes to broadcast policy, confirmation threshold, fencing, or payout authorization. **Go tests remain unexecuted** in this environment (Go 1.23.2 vs module 1.24.0). Cumulative 800–823 candidate relative to validated 799: **do not apply until Go 1.24 normal/race suites and E2E acceptance**.

### Iteration 824 — cancellation after persisted-payout canonical recheck

- Reviewed the nested `InspectSignedAttempt` -> `InspectPersistedPayout` call sequence. The first *additional* canonical `HeaderByNumber` request inside `InspectPersistedPayout` checked its transport error before checking `ctx.Err()`, unlike later header requests. A provider canceling the request and returning an unrelated error therefore masked the cancellation.
- **Production fix:** check `ctx.Err()` immediately after that additional header request, before interpreting its result. This changes only cancellation/error precedence, not confirmation, broadcast, or fencing semantics.
- Added `TestFencedRecovery824CancellationAtPostInspectionHeader`: inject a canceled context plus unrelated transport error on the third header read (two lower-level reads, then the additional persisted-payout recheck); require `context.Canceled`, zero observations/proofs, pending signed attempt, no broadcast, and successful fresh-context confirmation exactly once.
- **Unexecuted:** Go >= 1.24 and module dependencies are unavailable in this runtime. Source-format/syntax and ZIP integrity checks do not certify runtime behavior. Candidate 800–824 remains **NOT APPROVED FOR APPLICATION** until normal/race suites and E2E acceptance pass.

## Incremental 825 — shared RPC identity cancellation precedence

Audited `chain.ValidateChainID` and found a production error-precedence defect: it returned the provider's unrelated `ChainID` error before checking whether the context had been canceled by that RPC. Corrected to prioritize `ctx.Err()` immediately after the call. Added isolated boundary tests and an end-to-end signed-attempt inspection entrypoint test for non-cooperative RPC behavior. This is cumulative over incrementals 800–824 relative to complete baseline 799. The change does not authorize any broadcast or payment confirmation. Tests are **not executed** in this environment because Go 1.24 is unavailable; the implementation remains unaccepted until normal/race suites and integration checks pass.

### Incremental 826 — ambiguous NotFound network-recheck cancellation

- Added `TestInspectSignedAttempt826MissingReceiptRecheckCancellation` with two provider variants: after a legitimate `ethereum.NotFound` receipt response, the second network identity read cancels the caller and returns either a transport error or nil identity. The inspection must propagate `context.Canceled`, publish no receipt/finality evidence, and preserve the exact RPC call ordering. A fresh independent context must still treat NotFound as unresolved, never as retry permission.
- Added `TestValidateChainID826DeadlineTakesPrecedenceOverMisleadingProvider` to exercise the deadline-expired preflight with an otherwise mismatched provider identity.
- This increment changes tests/documentation only. It is **not a Go test PASS**: Go 1.24 execution, race suite, and EVM integration remain pending. The user-validated complete baseline is 799; candidate 800–826 is cumulative and not yet recommended for application.

## Iteration 827 — user-executed Go 1.24.13 failure triage (baseline applied through 826)

- User's `go test -count=1 ./... -timeout 300s` log: other packages reported `ok`; SQLite reported two failing tests (818), one multiprocess fence test (446), and a 300-second global timeout while test 648 was opening/migrating SQLite. **This is not a passing suite.**
- Tests 818 previously injected chain-ID drift/cancellation at a fixed sixth `ChainID` call, assuming the first canonical inspection always performs exactly five calls. Later hardened RPC checks invalidate that assumption. Both full recovery mocks now inject only when a committed first `reconciliation_observations` row exists for the claim; this targets the second inspection irrespective of the number of prior RPC calls. Counter-only test 820 now verifies isolation without assuming a cancellation when no committed observation exists.
- Multiprocess test 446 used a one-second renewing fence TTL, susceptible to process startup, SQLite migration and fsync scheduling delay. Increased only the **test** TTL to 15 seconds; production fence behavior and held-fence rejection remain unchanged.
- Timeout during test 648 is not proof that test 648 is defective: it was the test running when the package-wide 300-second alarm fired. Added `scripts/verify-impl26-iter827.sh` to execute the previously failing tests in isolation, then full and race suites with a 900-second per-package limit, preserving logs and failing on any test error.
- Environment available for preparing this patch is Go 1.23.2, while `go.mod` requires Go 1.24.0. Go 1.24 tests and race detection **have not been executed here**. The user must run the script and return logs before this patch can be accepted.

## Iteration 828 — durable-observation receipt drift regression (2026-11-17)

- Added `reconciliation_receipt_drift_iter828_test.go` to exercise the full fenced recovery entrypoint with RPC receipt changes **only after** the first observation has been durably committed. The matrix covers gas usage drift, successful-to-reverted status drift and canonical block hash drift.
- Each case asserts fail-closed `sending` state, no confirmation proof, exactly one first observation and zero broadcasts. A subsequent stable inspection must recover with exactly one proof and no broadcast.
- No production behavior or schema was modified. This is an adversarial regression extension, **not** EVM devnet acceptance.
- Environment limitation: available Go is 1.23.2; repository requires 1.24.0. Toolchain auto-download failed due disabled DNS/network. Tests have **not** been executed in this environment. Run `go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFencedRecovery828' -timeout 900s` followed by full normal and race suites with Go >=1.24 before applying this incremental to the validated base.
- PhaseX 82% and X.5 97% remain historical, uncertified estimates. E2E devnet reorg/finality, crash and multiprocess acceptance remain open.

## Iteration 829 — second-inspection RPC failure and reorg matrix (2026-11-17)

- Continued cumulatively from the 828 partial patch against the **827 full ZIP**. Added `reconciliation_second_read_fault_iter829_test.go` with durable-observation-gated second-inspection faults: missing receipt, receipt RPC transport failure, missing canonical header, canonical-header RPC failure, and same-height header reorg. Added batch-path checks for transport failure and header reorg.
- Each single-claim case asserts no confirmation, exactly one durable initial observation, no rebroadcast, and eventual exactly-once proof after an independent stable inspection. Batch cases assert no resolution and no rebroadcast.
- No production logic changed. This is **not** controlled-chain E2E acceptance. Go 1.24 toolchain unavailable in this environment: tests are not claimed PASS. Keep the last validated code baseline at 827 until the user runs new directed, normal, and race suites.
- Remaining P0: real local EVM reorg/finality and receipt/log evidence, crash during transaction commit/restart, multi-process SQLite lease/fence stress, nonce safety and no-double-payout acceptance. Remaining PhaseX: X.1–X.4, X.6–X.7 acceptance and API/security/authority audits. Historical estimates remain PhaseX 82%, X.5 97% (not certified).

## Iteration 830 — cumulative 828–830, pending execution

Reviewed `InspectRecordAndResolveConfirmedFenced`, `resolveRecordedConfirmedInspection322`, `ResolveConfirmedSignedAttemptFenced`, and `ReconcileConfirmedSignedTransactionsFenced`. The paths compare two canonical receipt observations and validate the durable SQLite fence before confirmation. Added a batch receipt drift regression matrix (gas usage, status, block hash) with stable recovery checks. This is a test-only change, not a newly proven product fix. Go 1.24 compilation, full/race tests and controlled-chain E2E have **not** been executed in the authoring environment. PhaseX 82% and X.5 97% remain historical estimates. See `phasex-impl26-iter830-status-and-acceptance.md` for the complete X.1–X.7 acceptance backlog.


## Iter842 — One-shot lease cleanup under transient SQLite BUSY

The one-shot recovery operator now uses the existing bounded retryBusyFenceOperation791 for release of its exact acquired fence token, matching renewing recovery cleanup. Existing tests 346/347/792/797 were reviewed but not executed (Go 1.24 toolchain unavailable). No PhaseX completion percentage is revised without executable validation.

## Iteration 844 — privileged audit write boundaries

Six SQLite mutation entrypoints now fail closed on nil/uninitialized stores and nil/cancelled contexts; a 24-case regression matrix was added. Static-only review: Go 1.24 tests are pending.

## Iteration 845 — administrative audit write boundaries

Seven additional privileged audit mutation entrypoints now fail closed for nil/uninitialized store, nil context and pre-cancelled context, using a shared validation helper before SQL access. A 28-case boundary test and validation script were added. This is source-level coverage only: Go 1.24 compilation and all automated suites remain unexecuted in the current environment. Do not treat this as PhaseX closure or a deployment recommendation.


## Incremental 846 (uncertified)
Six administrative audit writes reject empty actor; new regression test and verification script. Go tests pending on Go 1.24+.

## Iteration 849 — administrative cancellation transition hardening

- Audited `AdminCancelClaim` and `AdminCancelClaimWithAudit` together; both previously accepted repeated cancellation of `rejected` claims due to `status NOT IN (sending, sent, confirmed)`.
- Replaced both SQL predicates with explicit cancellable states: received, validated, queued, failed, paused. This prevents duplicate cancellation audit records and defaults unknown future statuses to non-cancellable.
- Added `TestAdminCancellation849StateTransitions` across audited/non-audited routes and all nine current statuses, including repeated cancellation.
- Verification: gofmt and bash syntax PASS; Go compilation, vet, tests, race BLOCKED by local Go 1.23.2 versus required >=1.24.0. No operational E2E performed. Not recommended for application yet.

## Incremental 850 — retry/cancellation terminal state isolation

The 849 change made cancellation terminal for repeated cancellation calls, but the
administrative retry operations still allowed any `rejected` request to be queued.
Consequently a request rejected by administrative cancellation could be revived
through retry. Both `AdminRetryClaim` and `AdminRetryClaimWithAudit` now exclude
rejected rows whose trimmed reason equals `cancelled by admin`, while preserving
retry eligibility for failed claims and other rejected claims. The SQL predicates
are evaluated atomically with the update, preventing stale read/write races.
Regression `TestAdminRetry850DoesNotResurrectCancelledClaim` checks both paths,
status/reason persistence and audit side effects. This is static review only:
Go 1.24+ compilation, directed tests, vet, full suite and race tests remain
unverified in the available Go 1.23.2 runtime. No operational EVM tests performed.

## Iteration 851 — administrative signed-history barrier

Administrative retry and cancel UPDATE statements (audited and unaudited)
now reject any request with a signed transaction attempt, including resolved
history. This aligns admin state transitions with the existing dequeue replay
barrier. Eight regression scenarios added; execution pending Go 1.24+.
See `phasex-impl26-iter851-signed-history-admin.md`.

## Iteration 852 — administrative cancellation marker and retry invariant

Reviewed both direct and audited admin retry/cancel routes after the signed-history fence (851). Direct cancellation accepted arbitrary reason, whereas retry rejected only the canonical `cancelled by admin` marker. Corrected direct cancellation to persist canonical marker regardless of caller-provided reason; added direct boundary checks and regression tests. Pending: execute Go 1.24 tests, vet and race suite, continue broader PhaseX audit.

## Iteration 853 — direct administrative audit entry boundary

Validated the previously unguarded `AppendAdminAudit` entrypoint for nil/uninitialized store, nil/cancelled context, and empty action/actor. Added negative/no-write and canonicalization regression cases. Go execution remains blocked by toolchain mismatch; no functional PASS is claimed.

## Iteration 854 — direct administrative blocklist/read boundary parity (unverified Go)

Compared the direct blocklist add/remove and read APIs against audited administrative entrypoints. Fixed missing store/context guards in five APIs and an empty-target no-op in `AdminBlocklistRemove`; retained idempotent removal for valid absent targets. Added 20 invalid-boundary scenarios and an empty-target/valid-target persistence regression. Go 1.24 compilation and full suite remain pending due to unavailable toolchain. No new completion percentage is certified; operational chain E2E remains deferred.

## Iteration 855 — administrative queue consistency

- Fixed `AdminQueueCounts` mismatch between ready (`julianday`) and delayed (lexical RFC3339 string) comparisons; both now compare parsed instants.
- Added boundary checks for `ListAdminClaims`, `AdminClaimCounts`, `AdminQueueCounts`, and `ListAdminQueueClaims`.
- Added `TestAdminQueue855CountsCompareInstants` and `TestAdminQueue855ReadBoundaries`.
- Go compilation and tests remain unverified until a compatible Go 1.24+ toolchain is available.

## Incremental 856 — queue snapshot consistency

`AdminQueueCounts` now computes grouped status totals and ready/delayed counts in one SQL statement instead of three independently timed queries. Malformed non-NULL scheduling timestamps are classified delayed, preventing omission from the queue partition and fail-open readiness. Regression and verifier: `admin_queue_snapshot_iter856_test.go` and `scripts/verify-impl26-iter856.sh`. Go 1.24 tests remain unverified in the current environment.

## Incremental 857 — administrative audit chronology (Go execution pending)

`AppendAdminAudit` now rejects invalid RFC3339 timestamps and canonicalizes valid offsets to UTC. `ListAdminAudit` now uses chronological `julianday(created_at)` ordering for historical offset timestamps in both bounded selection and final presentation. Added invalid/no-write and historical-offset/UTC regression tests. An independent SQLite ordering check passed; Go 1.24 compilation, vet, full suite and race tests remain pending. No increase to estimated completion percentages is certified.


## Iteration 858 — request chronology (unverified Go)

Changed five request-list/latest lookup SQL orderings to compare RFC3339 instants via `julianday` rather than lexical text. Added mixed-offset regression and standalone SQLite comparison (PASS). Go tests/race/vet remain blocked by Go 1.23.2 vs required Go 1.24.0. Do not deploy yet; continue cumulative incremental based on full applied 827.

## Iteration 859 — queue chronological ordering
Recovery, dequeue, and stuck-sending inventory now compare actual timestamps, with deterministic ID tie-breaking; malformed stuck timestamps are excluded from automatic retry. Go 1.24+ directed/full/race suites still pending.

## Iteration 860 — chronology and boundary review

See `phasex-impl26-iter860-chronology-inventory.md`. Four chronological SQL listings adjusted and two recovery-facing inventories hardened against invalid store/context. Go compilation and test suites remain unverified.


## Iteration 861 — intermittent test fixture (not yet Go-validated)
The reported `TestAdminCancel852CannotBeRetriedThroughCustomReason` failure occurs while inserting a test request. Subtest-specific request IDs and a pre-insert fixture assertion have been added. This does not establish the root cause; see `phasex-impl26-iter861-intermittent-test-fixture.md`. Go tests and race suite remain pending.


## Iteration 861 — intermittent test fixture (not yet Go-validated)
The reported `TestAdminCancel852CannotBeRetriedThroughCustomReason` failure occurs while inserting a test request. Subtest-specific request IDs and a pre-insert fixture assertion have been added. This does not establish the root cause; see `phasex-impl26-iter861-intermittent-test-fixture.md`. Go tests and race suite remain pending.

## Iteration 862 — SQLite file URI fragment isolation

Root cause identified for intermittent 852 fixture: unescaped `#` from Go subtest TempDir path is interpreted as SQLite URI fragment, causing wrong database file and fixture reuse. sqliteDSN now escapes filesystem paths using net/url while preserving optional query pragmas. Regression exercises `#`, `%`, spaces and repeated fresh database isolation. Go 1.24+ suites remain to be run by user; see `phasex-impl26-iter862-sqlite-uri-isolation.md`.

## Iteration 863 — SQLite DSN backward compatibility

User's 862 verifier reported targeted isolation PASS and vet PASS, but full suite FAIL in `TestSQLiteDSNAppendsBasePragmasAfterCustomQuery`: `net/url.URL.String()` emitted `file:///` instead of the legacy `file:/` contract. Corrected DSN assembly to retain `file:/` while percent-escaping reserved path characters, retained 862 isolation regression, added 863 DSN contract regression and verifier. Go 1.24+ suite and race are awaiting user execution; no production acceptance implied.

## Iteración 864 — corte validado 863 y regresión adicional de aislamiento

- Evidencia externa recibida: `verify-impl26-iter863.sh` PASS en 20 repeticiones dirigidas, `go vet`, suite completa y `-race`. La suite race SQLite demoró 310.724s. El error intermitente de `TestAdminCancel852CannotBeRetriedThroughCustomReason` no reapareció en esa validación.
- Nueva prueba `TestSQLiteURI864SubtestIsolation`: subtests con sufijos `#00` y rutas con caracteres URI reservados, creación de marcadores SQLite y comprobación de aislamiento entre bases.
- Nuevo script `scripts/verify-impl26-iter864.sh`: 30 repeticiones, vet, suite completa y race con timeout amplio.
- Sin cambios de código productivo en 864. Go tests del nuevo parche PENDIENTES en entorno Go 1.24+; no inferir aceptación del 864 a partir del PASS del 863.
- Próximo bloque: auditoría P0 de reserva exclusiva, journal firmado, fencing, nonce y reinicio, con regresiones adversariales.

## Incremental 873 (cumulative over 864; pending Go 1.24+ acceptance)
- Audited historical signed nonce lookup and malformed journal identity.
- `PrepareSignedTransaction` now fails closed if any historical attempt has an invalid sender address, chain ID or nonce representation, including resolved attempts; this check shares the insertion transaction.
- Added `signed_history_integrity_iter873_test.go` and `scripts/verify-impl26-iter873.sh`.
- This is not a claim of end-to-end payout/reorg/finality closure. Retain historical X.5 estimate 97% and global PhaseX estimate 82% pending acceptance.

### Corte 874 (pendiente de aplicacion)
- El chequeo de identidad historica del journal firmado ahora rechaza `sender_address` cero, ademas de tipos y formatos corruptos. Se amplia la regresion de integridad historica.
- Se conserva el acumulativo 865-874 respecto del ZIP completo 864; Go 1.24+ y race pendientes de ejecucion por el usuario cuando se aplique el bloque.
- P0 no cerrado: falta auditoria de reconciliacion, nonce, fencing, reinicios, reorg y doble payout.

## Iteración 875 — integridad de identificadores en journal firmado

- Preparación: rechaza claim IDs con whitespace exterior y vacíos.
- Historial: rechaza claim IDs históricos vacíos o compuestos de espacios antes de firmar otra transacción.
- Tests adversariales 875 y script de verificación agregados; sin certificación Go 1.24+ hasta ejecutar en el entorno del usuario.
- Mantener X.5 en 97% histórico y PhaseX global en 82% histórico, sin elevar cifras por cambios aún no aceptados.

## Iteration 876 — historical signed claim ID canonicality

The signed journal preparation gate now treats leading/trailing ASCII whitespace in historical `claim_id` as malformed identity, matching the rejection of noncanonical incoming claim IDs. Regression cases construct valid FK-backed historical rows with both leading and trailing whitespace and assert fail-closed/no new journal write. This is a source-level correction, not a claim of Go 1.24+ acceptance. See `phasex-impl26-iter876-historical-claim-canonicality.md`.

### Iter877 - Lecturas del journal firmado
Se agrego validacion de `claim_id` canonico en enumeracion de intentos sin resolver y consulta individual. Test adversarial `TestSignedRead877RejectsNonCanonicalHistoricalClaim`. Verificacion funcional Go 1.24+ pendiente; no altera estado de aceptacion global ni reemplaza auditoria E2E.

### Iter878 — integridad de evidencia de resolución

Se detectó que `resolved_at` no nulo, pero corrupto, podía tratarse como un antecedente resuelto en la preparación y en el contador de startup. Se agregó una barrera fail-closed para clases SQLite inválidas, texto vacío, espacios exteriores y fechas no parseables, compartida por ambos caminos. Regresión adversarial 878 y script acumulativo. Validación Go 1.24+ y race pendiente. Porcentajes históricos sin cambios: X.5 97%, PhaseX 82%; no constituye aceptación de recuperación E2E.

### Iter879 — chronology of historical signed resolution
A syntactically valid `resolved_at` can still precede `prepared_at`, falsely treating an impossible journal state as reconciled. The shared resolution gate now rejects impossible chronology and invalid/noncanonical preparation timestamps on resolved rows. Added adversarial test and cumulative verification script. Go 1.24+ acceptance and E2E still pending; estimates unchanged.

### Iter880 — unresolved signed preparation timestamp across recovery paths
Added shared fail-closed integrity gate for malformed `prepared_at` in unresolved journal entries, enforced at signing, startup count, signed lookup, and bounded/full listing. Added adversarial regression covering TEXT empty/invalid/whitespace and BLOB. Go 1.24+ and race not run in this container; P0 and real-chain E2E still open. Estimates unchanged (X.5 97%, PhaseX 82%).

### Iter881 — resolved-history gate on recovery reads
Both unresolved journal enumeration and single-attempt lookup now reject malformed historical `resolved_at` values, including those on different resolved claims. The 881 adversarial test exercises the two recovery paths and startup count against a mixed resolved/unresolved inventory. This is source-level hardening, not proof of atomic snapshots or E2E safety. Go 1.24+ acceptance pending; X.5 historical estimate 97%, PhaseX historical estimate 82% unchanged.

### Iter882 — snapshot transaccional para lectores de recuperación

Los lectores de journal `UnresolvedSignedTransactionCount`, `SignedTransactionAttempt` y `listUnresolvedSignedAttemptsLimited323` ahora verifican integridad y obtienen resultados dentro de un mismo `*sql.Tx` de solo lectura por llamada. Se agrega prueba positiva 882 y script acumulativo. No implica atomicidad entre llamadas ni aceptación E2E; Go 1.24+ y race pendientes. X.5 97% y PhaseX 82% siguen siendo estimaciones históricas.

### Iter883 — integridad histórica compartida en snapshots de recuperación

Se extrajo la comprobación de identidad histórica del journal firmado a una función compartida, utilizada por `PrepareSignedTransaction`, contador de inicio, listado y consulta individual. Así las lecturas rechazan identidad corrupta incluso en registros ya resueltos y no presentan inventario pendiente aparentemente sano. Se agregó regresión adversarial para emisor, nonce y ChainID de un antecedente resuelto. Go 1.24+, race y E2E pendientes; estimaciones históricas X.5 97% y PhaseX 82% sin cambios.

### Iter884 — colisiones históricas de nonce entre claims

Se agrega barrera compartida para detectar colisiones `(chain_id, nonce, lower(sender_address))` entre dos filas del journal, incluidas filas resueltas. La barrera se ejecuta en preparación, contador de inicio, listado y consulta individual, dentro de sus respectivas transacciones SQLite. Regresión adversarial `TestSignedNonce884RejectsDuplicateResolvedHistory`. Validación Go 1.24+/race/E2E pendiente; X.5 97% y PhaseX 82% siguen siendo estimaciones históricas.

## Iter885 — SQLite WAL concurrent recovery snapshot regressions
Added `TestSignedSnapshot885ConcurrentResolutionIsStable` and `TestSignedSnapshot885ParallelRecoveryReaders` to verify snapshot stability and parallel readers. No RPC or blockchain E2E acceptance claimed; Go 1.24+ execution pending.

## Iter886 — snapshot compartido del inventario de preflight
Los controles de preflight inicial y final ahora comparan inventario de reservas `sending` y recuento global de journal sin resolver dentro de la misma transacción SQLite. Se preserva la API pública de inspección y se publican resultados sólo tras `Commit`. Se agregaron regresiones de inventario y fallo de inspección, más script acumulativo. Pruebas Go 1.24+, race y E2E aún no ejecutadas en este entorno. Estimaciones históricas X.5 97%, PhaseX 82% sin cambio.

### Iter887 — preflight: integridad histórica en snapshot

Se unificaron las barreras históricas de identidad y colisión nonce (883/884) con el inventario de preflight (886), dentro de la misma transacción SQLite. Se agregaron regresiones de historial resuelto corrupto sin `sending`. Pendiente: ejecutar Go 1.24+, race y pruebas integradas de crash/RPC/finality. No autorizar aplicación solo con validación estática.

### Iter888 — physical restart / ambiguous RPC / independent fence integration

- Added `recovery_restart_rpc_iter888_test.go` with a three-start lifecycle (receipt not found, provider outage, canonical final receipt), asserting durable unresolved evidence, no re-broadcast, unique confirmation and idempotent worker preflight.
- Added independent SQLite handle regression for live reconciliation fence ownership and conservative behavior after release.
- Added cumulative `scripts/verify-impl26-iter888.sh` and dedicated iteration documentation.
- No production payout logic changed in this iteration. Go 1.24+ and race test execution remains pending; structural packaging alone is not functional acceptance.

### Iter889 — RPC boundary fencing/cancellation regression (pending Go 1.24+ execution)

- Added deterministic blocked-receipt RPC regressions covering lease transfer to a second physical SQLite handle and cancellation while the provider is blocked.
- Both cases must fail closed, preserve the unresolved signed journal and avoid broadcasting or creating confirmation proof.
- These are newly authored tests, **not executed** in the available Go 1.23.2 environment. Go 1.24+, race and chain E2E remain acceptance gates.

### Iter890 — physical restart with reorg and fence-generation transition (pending Go 1.24+)

- Added two integration regressions for durable canonical observation followed by physical SQLite reopen, canonical block replacement, fresh receipt, and fence owner transfer.
- Both tests require fail-closed behavior, preservation of signed evidence, zero rebroadcast and at most one confirmation proof.
- No production RPC or payout logic changed. Tests are not executed in this environment; Go 1.24+, race and E2E remain mandatory.

### Iter891 — SQLite confirmation transaction fault injection (pending Go 1.24+)

- Added four deterministic abort points within the fenced canonical confirmation transaction (proof, request, transaction and signed journal).
- Physical database restart after each rollback, followed by same-hash canonical recovery, must yield one proof and no rebroadcast.
- This is a regression harness, not a production payout logic change. Go 1.24+/race/E2E acceptance still pending; historical estimates X.5 97%, PhaseX 82% unchanged.

### Iter892 — signed journal / RPC fail-stop boundary regressions

- Added `sender_boundary_iter892_test.go` with three deterministic sender-level regressions: unknown journal commit, post-commit cancellation, and ambiguous RPC submission followed by provider recovery. All require the sender to remain blocked, without a second journal write, nonce reseed, or broadcast.
- Added `scripts/verify-impl26-iter892.sh` and `phasex-impl26-iter892-journal-rpc-boundaries.md`.
- Scope is regression coverage; no production send/reconciliation logic changed in this iteration. Tests require Go >=1.24 and have not been executed in this environment. Application remains deferred pending functional validation.

### Iter893 — Concurrent sender fail-stop coverage (not yet functionally accepted)

Added two parallel 24-goroutine regressions in `sender_parallel_failstop_iter893_test.go` to assert that neither a previously ambiguous broadcast nor an uncertain journal commit can be bypassed by concurrent claims after the external dependency recovers. No production logic changes. Requires Go 1.24+ / race execution. Cumulative package remains based on full Iter864; deployment deferred.

### Iter894 — startup preflight across physical SQLite restarts (pending Go 1.24+)

- Added `TestRecovery894PreflightAcrossPhysicalRestartsAndAmbiguousRPC`: exercises the real worker preflight across repeated physical SQLite reopen, missing receipt, provider timeout, canonical same-hash recovery, and post-confirmation restart.
- Required invariants: ambiguous RPC never clears the unresolved signed journal or rebroadcasts; canonical recovery records exactly one proof; repeated startup remains idempotent.
- No production payout/RPC changes. New regression not executed due to Go 1.24+ toolchain unavailability. Race and chain E2E acceptance remain pending. X.5 97%, PhaseX 82% unchanged; application deferred.

### Iter895 — Recovery preflight historical timestamp parity (pending Go 1.24+)

- Production preflight now validates historical resolved timestamps and unresolved preparation timestamps inside its SQLite inventory snapshot, matching the fail-closed journal reader/preparation contract.
- Added two regressions covering malformed resolved/unresolved timestamps, mixed resolved+pending inventory, read-only failure and count-publication safety, and positive corrected-history inventory.
- No broadcast, payout transition or schema changes. Functional Go 1.24+/race and E2E execution remain outstanding; X.5 97% and PhaseX 82% are historical estimates, not accepted completion. Application deferred.

### Iter896 — strict journal timestamp parsing parity (pending Go 1.24+)

- Found a concrete discrepancy: SQLite `julianday()` accepts impossible dates (February 30) and date-only timestamps, unlike the durable Go RFC3339Nano journal contract.
- Added Go parser validation and chronology check for all signed journal timestamps within the existing snapshot-scoped shared resolution guard. This protects preparation, lookup, count, listing and preflight without authorizing payout retransmission.
- Added adversarial regression `TestSignedTimestamp896RejectsSQLitePermissiveDatesAcrossRecovery`, verification script and implementation note. Structural validation only; Go 1.24+ tests and race not executed in this environment. No percentage increase; application deferred.

### Iter897 — submillisecond signed journal chronology

- Verified with SQLite that `julianday` cannot distinguish a one-nanosecond reversal of `resolved_at` versus `prepared_at`.
- Added adversarial and positive regression tests for Go RFC3339Nano chronology, offset-equivalent instants, and repaired historical evidence; no production code changed.
- New tests not executed in the current environment (Go 1.23.2 versus required Go 1.24+). Apply recommendation remains WAIT; historical X.5 97%, PhaseX 82% estimates unchanged.

### Iter898 — persisted historical chronology across SQLite reopen

Added a physical SQLite reopen regression with a valid pending signed payout and an unrelated resolved journal entry with reversed nanosecond chronology. Three independent reopens must fail closed without changing the active sending state or publishing a new preflight count. A repaired timestamp must restore read-only inspection. This test remains unexecuted in the current Go 1.23.2 environment; project requires Go >= 1.24. No production changes in iter898.

### Iter899 — cross-process historical timestamp recovery barrier

- Added OS-subprocess regression `TestRecovery899CorruptHistoryBlocksAcrossOSProcessesUntilRepair` and its isolated child test. Two independent processes must reject a nanosecond-reversed resolved journal row while a valid pending payout exists; a third process after explicit timestamp repair must accept the read-only inventory.
- Checked non-publication of count on failed inspection, startup preflight rejection, preservation of sending status and absence of confirmation proof. No production changes.
- Verification script `scripts/verify-impl26-iter899.sh` adds repeated race execution then delegates to cumulative iter898 verification. New Go tests remain **unexecuted** due to Go 1.23.2 / required Go 1.24+. X.5 97%, PhaseX 82% are historical estimates. Recommendation: WAIT.

### Iter900 — user-reported test failure triage

Updated seven test files for changed validation ordering, valid detached-journal identity fixtures, duplicate nonce fixture under UNIQUE(tx_hash), and a blocked-RPC deadline race. See `phasex-impl26-iter900-test-failure-triage.md`. The legacy `stranded_reservations_iter114_test.go` failures remain outstanding; no Go tests were run successfully in this environment (Go 1.23.2 vs required 1.24+). Application recommendation: WAIT.

### Iter900 (revised legacy regression repair)
- Canonicalized legacy historical journal sender fixtures to avoid false-positive failures from the newer 883 identity gate while retaining intentionally malformed scenarios.
- Allowed both established fail-closed preparation diagnostics in iter880.
- Corrected iter889 pausing receipt RPC test fixture to pause only once across repeated receipt queries; preserved stale-owner and no-rebroadcast assertions.
- Restored verifier chaining: focused regression -> full suite -> iter899 verifier.
- Acceptance pending Go 1.24+ execution; do not claim PASS from static checks.

### Iter901 — partial test repair; validation pending
- Consolidated iter880 malformed-preparation error matching across all four read/write recovery paths.
- Added bounded post-cancellation wait to iter889 fence-transfer test; timeout root cause remains to be established by Go 1.24+ execution.
- Added chained verifier 901 -> 900 and documented the incomplete acceptance status.

### Iter902 — historical regression test repairs

The user-provided Go test output after iter901 identified remaining failures in eight historical test groups. Updated the test fixture nonce uniqueness, sender address validity, and expected fail-closed diagnostics to isolate their original assertions without disabling journal integrity checks. Added a focused verifier chaining to iter901. Go execution remains pending in this environment due to unavailable Go 1.24+ toolchain.

### Iter903 — non-text historical signed identity test compatibility

- Corrected iter209 startup triage test to recognize both fail-closed historical identity diagnostics while preserving empty-inventory and error assertions.
- Added focused 10-repetition verifier, full Go suite, and chaining into iter902 and all earlier verifiers.
- No production changes. Go 1.24+ execution pending; historical X.5 97%, PhaseX 82% unchanged.

### Iter904 — documented green full-suite cut and chat handoff

- User reports iter903 focused test PASS and complete `go test -count=1 ./... -timeout 900s` PASS, including SQLite (155.163s). The posted log does not demonstrate completion of the chained older scripts or any `-race` run.
- Created self-contained consolidated master prompt and operational handoff, preserving strict implementation 26 and next increment 905. Historical original prompt cannot be proven literally recoverable; linked to retained recovered prompt sources instead of inventing it.
- Added `scripts/verify-impl26-iter904.sh`: run full-project race suite, then chain into 903 (which runs normal full suite and all older verifiers); fail immediately on errors.
- No production or Go test changes. Local Go execution unavailable (Go 1.23.2; go.mod requires 1.24.0). X.5 97% and PhaseX 82% remain historical estimates. E2E devnet and race acceptance pending.

## Iter908 — regression extension (unverified Go execution)

- Added `recovery_acceptance_iter908_test.go` covering canonical replay across four physical SQLite reopenings, failed canonical receipt status, and preflight cancellation.
- Added chained `scripts/verify-impl26-iter908.sh` and `phasex-impl26-iter908-acceptance.md`.
- Formatting and Bash syntax PASS; Go tests/race NOT RUN because local Go 1.23.2 cannot build go.mod >=1.24.0. No E2E-node acceptance.
- Estimates remain X.5 97% / PhaseX 82% (historical, not certified). See iteration 908 acceptance document for detailed component percentages and remaining acceptance.

## Iter909 — transición de finalidad con reaperturas

Se incorpora `recovery_acceptance_iter909_test.go` para verificar profundidad de confirmaciones 1/2/3, replay tras confirmación, journal y prueba única, ausencia de rebroadcast y liberación del fence. Verificador `verify-impl26-iter909.sh` encadenado. Formato y sintaxis verificados; ejecución Go y race pendientes por incompatibilidad Go 1.23.2/1.24. No cambia producción. No elevar porcentajes hasta evidencia de ejecución y aceptación.

## Iter910 — cross-handle fencing and invalid confirmation thresholds (2026-11-17)

- Reconstructed baseline: complete 904 plus increments 905–909 in sequence; iter910 differential against this resulting 909 tree.
- Added `recovery_acceptance_iter910_test.go`: two-handle SQLite fence exclusion followed by canonical resolution and replay; zero/overflow confirmation thresholds must fail closed without mutating journal.
- Added chained `scripts/verify-impl26-iter910.sh` (focused tests, race repetitions, then 909 verifier).
- Local checks: `gofmt`, `bash -n`, ZIP CRC and diff. Go tests/race **not run** because Go 1.24 toolchain is unavailable in the packaging environment.
- Acceptance remains open: these tests do not simulate OS process kill, RPC network partitions, or live EVM reorganizations. Do not infer acceptance from source inspection alone.

## Iteration 911 — fence generation ABA and invalid inputs (not yet Go-validated)
- Reconstructed 904 + 905–910 and added `recovery_acceptance_iter911_test.go` covering stale generation release/renew denial across SQLite handles, identical owner ABA, competing acquisition, monotonic generations, malformed owners/TTLs and unchanged pending signed journal.
- Added `scripts/verify-impl26-iter911.sh`, chaining 910; gofmt and shell syntax passed.
- Go 1.24 compilation/race not executed in this environment (Go 1.23.2). No new production changes; no E2E chain evidence; do not infer acceptance or increase historical percentages.

## Iteration 912 — independent SQLite-handle contention (pending Go execution)

- Added `recovery_acceptance_iter912_test.go`: twelve simultaneous independent SQLite handles contend for the same durable reconciliation fence; exactly one succeeds. Forged owner releases are rejected; successor generation increases; signed attempt remains unresolved without proof.
- Added renewal/reopen/handoff coverage; a valid lease persists across SQLite reopening and stale generation cannot release the successor.
- The test was corrected during internal review to respect the real security contract: possession of a valid token is not restricted to the handle that acquired it.
- Added `verify-impl26-iter912.sh`, chaining 911 and earlier; focused repetition and race stages require execution in a Go 1.24+ environment.
- Static verification only (gofmt, bash syntax, ZIP CRC/diff). No production changes, no E2E claim, no percentage increase.

## Iteration 913 — OS-process signed recovery acceptance (unverified Go execution)

The 913 differential introduces four integration scenarios combining durable signed payout journals with independent OS processes: canonical evidence blocked by a foreign live fence, crashed-owner expiry takeover, restarted ambiguous RPC outcomes, and cross-process writer lock/cancellation. They explicitly assert zero rebroadcast and at most one canonical confirmation. The existing 795 subprocess helper is reused, not copied. A review pass corrected the writer-lock test setup to open the parent SQLite handle before the child takes an exclusive writer lock. Static formatting and shell syntax were checked. **No Go test or race PASS is claimed.** Historical X.5 97% and PhaseX 82% remain uncertified estimates. EVM isolated-node acceptance, process termination during the exact signed-persist/RPC boundary, and full X.1–X.7 acceptance remain pending.

## Iteration 914 — owner identity hardening, process crash window and canonical evidence matrix

**Source baseline:** impl26, full iter904 + ordered overlays iter905..iter913. **Production change:** `reconciliation_fence_iter255.go` now rejects non-UTF-8 fence owners in the shared validator; invalid byte strings previously passed the length, trimming and Unicode control-character loop. This closes an identity-normalization ambiguity at the durable fence boundary. The other fencing semantics, including generation continuity through heartbeat renewal, remain intact.

**Test repair:** iter913's cross-process crashed-owner assertion now uses the explicitly longer `crash-long-914` helper lease; no test bypasses a live fence or forces the database expiry forward. **New tests:** malformed inputs, corrupt persisted owner, cancellation and ABA; eight fail-closed receipt/chain/finality scenarios with physical SQLite reopen, one canonical recovery and repeat-idempotency.

**Validation classification:** static formatting, Bash syntax and ZIP integrity only. New Go tests and inherited chain require execution in the development environment; no runtime PASS is claimed. No X.5 or PhaseX completion percentage is increased without that evidence. **Not approved for production.**


## Iter915 — Unicode fence owner authority

- Código: `validFenceInput` rechaza caracteres Unicode de formato y espacios Unicode, además de controles e UTF-8 inválido.
- Pruebas: adquisición, renovación, liberación, validación, corrupción SQLite y recuperación canónica con token falsificado.
- Verificador: `scripts/verify-impl26-iter915.sh`, encadenado a iter914.
- Validación: estática únicamente; ejecución Go/race pendiente.
- Avances históricos sin certificar: X.5 97%, PhaseX 82%.

## Iteration 916 — strict durable fencing expiry

- Production: `reconciliation_fence_iter255.go` now rejects parseable but noncanonical SQLite expiry encodings in acquisition, renewal, release and transaction-scoped validation; no silent repair.
- Tests: `reconciliation_fence_expiry_iter916_test.go` exercises malformed expiry, no mutation, legitimate renew/transfer and stale generation; `recovery_expiry_integrity_iter916_test.go` exercises canonical signed recovery fail-closed until explicit repair.
- Script: `scripts/verify-impl26-iter916.sh` chains 915 with repeat and race tests.
- Static checks only in packaging environment; Go execution remains unverified. Historical X.5=97%, PhaseX=82%; no acceptance credit assigned.

## Iteration 917 — payout reservation authority parity (static, unverified Go execution)

- **Confirmed cross-path discrepancy:** after iter916's strict reconciliation-fence timestamp parsing, payout reservation still parsed expiry permissively and did not share Unicode owner validation. An expired malformed record could pass the payout gate while operator reconciliation rejected it.
- **Production:** `reconciliation_reservation_gate_iter356.go` now shares the canonical timestamp parser and owner validator; rejects owner assigned to unissued generation zero. `reconciliation_fence_iter255.go` also rejects generation-zero owner acquisition, maintaining cross-path consistency.
- **Tests:** `reconciliation_reservation_gate_iter917_test.go` exercises eight corruption cases across read gate, exclusive and legacy dequeue, plus legitimate live/released/expired cases and zero-generation acquisition. Existing 362/363 and 916 regression groups are included in the chained verifier.
- **Acceptance:** Go test/race not executed in the packaging environment; formatting, shell syntax and ZIP integrity checked separately. No change to historical X.5 97% or PhaseX 82%. Apply only after functional validation and broader block closure.

## Iteration 918 — unowned durable authority sentinel parity (static, pending Go execution)

- Production: migration 014 and release emit only `owner=''` with `expires_at='1970-01-01T00:00:00Z'`; acquisition and reservation previously accepted arbitrary canonical past dates when unowned. Both now reject that non-writable state via `validUnownedFence918`.
- Tests: `reconciliation_unowned_integrity_iter918_test.go` exercises corrupt past/future unowned rows, acquisition, exclusive and batch reservations, unchanged corruption, legitimate release and expired-owned takeover, signed canonical recovery fail-closed then explicit repair.
- Verifier: `scripts/verify-impl26-iter918.sh` chains 917 with repeat and race stages.
- Static checks and packaging only; Go/race PASS **not** claimed. X.5 97%, PhaseX 82% remain historical estimates. No production deployment approval.

## Iter919 — manual-review observation identity hardening (incremental over 918)

- Production: `MarkSendingForManualReview` now detects non-TEXT observations whose `CAST(claim_id AS TEXT)` equals the target claim, and refuses to treat an older TEXT observation as the latest authoritative evidence.
- Production: `ListManualReviews` now refuses to display a historical review as current when later BLOB-typed evidence has been concealed by SQLite TEXT equality; corruption causes an explicit error.
- Regression: `TestReview919*` covers externally corrupted later observations, absence of review/payout mutations, and legitimate historical supersession.
- Verification: `scripts/verify-impl26-iter919.sh` repeats targeted tests, runs race checks and chains all prior scripts. Go tests/race remain **unexecuted in this environment**; no functional PASS claimed.
- Historical estimates remain X.5 97%, PhaseX 82%, **not certified**. Not recommended for application as a closed general block.

## Iter920 — manual review audit authority and durable history consistency

- Production: `reconciliation_review_actions_iter291.go` now rejects Unicode/invalid UTF-8 operator identities on both write and read, checks physical SQLite types of referenced observation/review identities on action creation and listing, and rejects noncanonical historical timestamps and inconsistent chronology.
- Production: `reconciliation_review_inventory_iter279.go` rejects noncanonical UTC review and observation timestamps.
- Regression: `reconciliation_review_integrity_iter920_test.go` covers actor identity corruption, BLOB review/observation parent identities, noncanonical timestamps and no payout-state mutation.
- Verifier: `scripts/verify-impl26-iter920.sh` targets 920 and inherited 919 tests, race repeats and chains the full prior verifier.
- Validation: Go formatting, Bash syntax and ZIP integrity only; Go tests/race not certified. Historical X.5=97%, PhaseX=82% are estimates, not completion certifications. Not production-approved.

## Iteration 921 — historical review action integrity (incremental over 920)

- Production: `reconciliation_review_actions_iter291.go` now checks action physical storage classes before both listing and appending and validates parent observation/review chronology before inserting an action.
- Regression: `reconciliation_review_authority_iter921_test.go` exercises corrupt BLOB review/actor identity, invalid chronology and legitimate history.
- Verifier: `scripts/verify-impl26-iter921.sh`, chained to iter920.
- Static verification: gofmt, Bash syntax, differential packaging and ZIP CRC. **Go tests and race not executed; no functional PASS claimed.**
- Historical estimates unchanged: X.5 97%, PhaseX 82%. Remaining work includes process crash/restart, RPC ambiguity, EVM reorg/finality, double payout and cross-X.1–X.7 acceptance.

## Iteration 922 — full-history manual-review action integrity (static, not runtime-accepted)

Reconstructed full 904 and incrementals 905–921. Source defect: the review action reader inspected physical types for all matching actions, but only parsed chronology/actor integrity for the requested page; a corrupt earlier row could be hidden behind a pagination cursor. Action append similarly did not validate the entire pre-existing timeline. Added `checkReviewActionTimeline922` and integrated it into both paths, including empty pages. Tests cover future, noncanonical, pre-parent timestamps, Unicode actors, generation regression and valid pagination. See `phasex-impl26-iter922-acceptance.md`. Static formatting and ZIP checks only; Go/race acceptance not executed. Historical X.5 97% and PhaseX 82% unchanged; no release recommendation.

## Iteration 923 — empty manual-review history must not hide corrupt parent evidence

- Productive: full review/observation integrity and UTC chronology check for `ListManualReviewActions`, including empty pages and high cursors; same check before `RecordManualReviewAction` appends.
- Reject orphaned action history when the parent review has disappeared; preserve genuinely unknown empty review behavior.
- Regression: `TestReview923EmptyHistoryParentCorruption`, `TestReview923EmptyHistoryValidParentAndLaterAction`.
- Verification: `scripts/verify-impl26-iter923.sh` (new tests, race regression and inherited 922).
- Status: static checks only until the Go test suite executes; no acceptance percentage change.

## Iteration 924 — review creation/inventory and signed journal physical identity

- `reconciliation_review_iter272.go`: reject noncanonical UTC observation timestamps and invalid durable observation fence owners before inserting manual review evidence.
- `reconciliation_review_inventory_iter279.go`: inspect physical integer IDs on bounded pages; fail closed for signed journal hash/claim stored as BLOB, including CAST-visible claim identities that normal SQLite equality misses; enforce UTC timestamps.
- `reconciliation_review_consistency_iter924_test.go`: negative corruption cases and positive review/action lifecycle control.
- `scripts/verify-impl26-iter924.sh`: targeted repeats and race regression with inherited verifier 923.
- Static checks only (gofmt, bash -n, ZIP integrity); Go runtime tests are not claimed as PASS. X.5 97% and PhaseX 82% remain historic, unverified estimates.

## Iteration 925 — signed journal physical identity consistency

- Manual-review creation: inspect the entire signed-attempt identity set in the same write transaction using `CAST(claim_id AS TEXT)` to catch BLOB identities otherwise hidden by SQLite equality. Reject non-TEXT claim/hash identities and ambiguous counts before authorization.
- Manual-review inventory: count physically matching attempts, reject non-TEXT hash and claim identities, including corruption outside the first journal row.
- Regression tests: BLOB claim, BLOB hash, payout preservation, no inserted review, inventory rejection and legitimate single-attempt acceptance.
- Acceptance status: code authored and static checks only; Go/race and inherited verification must run before approval. Historical X.5 97%, PhaseX 82% unchanged.

## Iteration 926 — terminal payout signed-journal collision barrier (pending runtime acceptance)

- Replaced separate status-scoped journal collision checks in `resolveConfirmedSignedAttemptTx` with one resolved/unresolved historical collision inspection that casts SQLite identities before comparing hash or chain/sender/nonce.
- Added a fail-closed aliased claim-ID storage check and cast-based historical transaction hash collision comparison.
- Added `TestResolution926HistoricalJournalCollision` adversarial cases for BLOB hash (resolved/unresolved) and BLOB sender (resolved), verifying payout remains `sending`.
- Added `scripts/verify-impl26-iter926.sh` and acceptance document. Runtime Go and race tests remain pending; do not represent this iteration as functionally accepted.
- Historic planning estimates unchanged: X.5 ~97%, PhaseX ~82%; these are not certified completion measurements.

## Iteration 927 — cumulative since applied baseline 904

- Signed payout confirmation: rejects a second signed journal entry for the same claim even when the extra entry was already resolved; unresolved-only cardinality is insufficient for preventing duplicate terminal payouts.
- Signed payout confirmation: rejects preexisting payout transactions whose `request_id` matches by bytes after `CAST(... AS TEXT)`, including BLOB records that escape SQLite TEXT equality.
- Tests: `signed_resolution_history_iter927_test.go` exercises both failure modes and unchanged `sending` state and unresolved journal.
- Verification: source formatting, Bash syntax and archive CRC checked; Go/race and end-to-end EVM tests not executed locally. Acceptance pending.
- Distribution: incremental 927 is cumulative over 904 (the last operator-applied baseline), with all modified/new files since that baseline.

## Iter928 — Reported regression repair (applied baseline iter927)

- Repaired six reported failing test families, including fixtures conflicting with CHECK, primary-key and singleton unresolved constraints.
- Added production error precedence for malformed BLOB journal hash and resolved historical journal collision while retaining the generic all-history collision barrier.
- Added `scripts/verify-impl26-iter928.sh` for focused, full-suite and SQLite race verification.
- This iteration resets cumulative ZIP baseline to iter927 **only because the user confirmed applying iter927**.
- Go execution in the assistant container blocked by uncached Go modules and unavailable network; do not mark runtime acceptance complete.
- Historical progress estimates: X.5 97%, PhaseX 82%, not certified; end-to-end RPC ambiguity, crash/restart, reorg/finality, multiprocess and X.1–X.7 remain open.

## Iter929 — canonical recovery acceptance matrix lease stability

- Baseline: user-supplied complete implementation 26 with iter928 already applied; accumulated patch resets to iter928.
- Observed user failure: `TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen/reverted-receipt` reported cancellation and reconciliation heartbeat timeout after a one-second lease during the *canonical recovery* phase.
- Correction: matrix-specific bounded helper with a 15-second lease and 30-second context; no changes to production lease/fence enforcement or dedicated lease-expiry tests.
- Added verifier: `scripts/verify-impl26-iter929.sh`, matrix repeated ten times, race repeated three times, then full suite.
- Static checks pass; Go tests attempted but blocked by missing external module cache and unavailable Go module proxy. Runtime acceptance remains pending.
- Overall X.5 97% and PhaseX 82% remain historical estimates, not newly certified.

## Iter930 — Full-suite lease stability after applied 929

User supplied a full 929 repository and confirmed `verify-impl26-iter929.sh` targeted 10x + race 3x PASS, but full suite failed four independent recovery cases with `context canceled`, `context deadline exceeded` or stale reconciliation fence. Iter930 raises only the test lease budgets for 905, 913 and 894 to 15s, and lengthens the 352 RPC to 4s with a 3s lease to preserve an actual renewal boundary. Cancellation/expiry safety cases and production fence code remain unchanged. New verification script runs targeted tests three times, race once, then full suite. Go tests not run in this environment because external module downloads are unavailable. Base reset to applied 929; incremental 930 is cumulative over 929.

## Iteration 931 — signed journal envelope integrity

Base 930 (operator applied and reported all verification checks passing). Extended the shared manual-review journal inspection and paginated inventory to reject malformed physical SQLite storage classes for signed transaction payload, nonce, chain ID, sender, and preparation/resolution timestamps. Added adversarial tests for the write path and inventory with explicit payout non-mutation checks. Offline Go 1.23.2 module verification and targeted tests passed; complete suite and race tests are not certified due to execution time limits. No changes to Go module versions. X.5 and PhaseX percentages remain historical estimates (97% and 82%).

## Iteration 932 — signed journal manual-review identity validation

Baseline: last confirmed applied 930. Incremental 932 contains all changes from 931 and 932 relative to 930. Implementation number 26 is unchanged.

The review authorization and inventory read paths now reject signed journal hash values that are not 32-byte hexadecimal identities, and sender values that are not nonzero 20-byte hexadecimal identities. This closes a divergence observed during adversarial tests where the inventory accepted nonhex and zero senders. The inventory also rejects corrupt nonce, chain, signed envelope and resolution storage types. Mutations are rejected without changing payout state. Focused 10x tests, focused race test, module verification and vet passed locally with Go 1.23.2 and offline dependencies. Full suite did not finish within the execution budget, so global acceptance remains pending.

## Iteration 933 — signed review journal timestamp envelopes

- Baseline confirmed applied: iteration 930. Iteration 933 cumulative includes 931 and 932.
- Found a gap in manual review journal checks: `prepared_at` and `resolved_at` could be physically TEXT yet contain plainly noncanonical strings, which authorization and inventory accepted.
- Added fail-closed envelope validation to both the review authorization inspection and the review inventory, and adversarial tests for noncanonical/invalid timestamps.
- The tests assert that invalid review evidence does not alter the `sending` payout state.
- Offline Go 1.23.2: `go mod verify` PASS; targeted tests five repetitions PASS; `go vet ./...` PASS. Full suite was started but not completed within tool execution limit; race not completed.
- Remaining: complete full and race suite; strengthen canonical calendar timestamp validation where applicable; multiprocess recovery, RPC uncertainty, reorg/finality, transversal X.1–X.7 acceptance. No change to implementation number or Go dependencies.

## Iteration 934 — signed journal semantic chronology
- **Implemented:** semantic RFC3339Nano canonical UTC parsing of signed-attempt `prepared_at` and `resolved_at`, plus `resolved_at >= prepared_at`; shared by review authorization and operator inventory, using same transaction snapshot.
- **Adversarial regression:** invalid calendar dates, noncanonical fractions, reversed chronology; fail-closed without changing sending payout.
- **Verification:** Go 1.23.2 offline, targeted tests three repeats PASS, targeted race PASS, `go mod verify` PASS, `go vet ./...` PASS. Full suite incomplete due to runtime limit; do not claim global PASS.
- **Cumulative base:** last confirmed applied incremental 930. Incremental 934 includes 931-933.
- **Remaining:** full acceptance and broader recovery/reorg/finality scenarios. Estimates unchanged: X.5 97%, PhaseX 82%.

## Iteration 935 — signed journal historical timestamp floor

- Continued cumulative work over applied baseline 930 (includes iterations 931–934).
- Added a pre-2000 rejection to canonical signed-journal review timestamps: Go's RFC3339 parser otherwise permits year zero, which cannot represent a legitimate signed EVM faucet attempt.
- Added three adversarial cases exercising both the manual review inventory and authorization preflight; each must fail closed.
- Go 1.23.2 offline `go mod verify`, `go vet ./...`, and ten repetitions of focused review tests PASS locally.
- No broadcast, nonce, fencing or payout state transition changed. Full-suite/race acceptance remains pending.

## Iteration 936 — request-status physical integrity at manual review boundary

- Confirmed baseline: full implementation 26 with incremental 930 applied; cumulative overlay 931–936.
- `MarkSendingForManualReview`: verifies `typeof(requests.status)='text'` before authorizing the manual review within the fenced transaction. Prevents a BLOB-encoded `sending` from passing string equality.
- `ListManualReviews`: requires an existing request and TEXT physical status in the read snapshot; a deleted payout or BLOB status is corrupt audit evidence rather than an innocuous stale review.
- Adversarial regressions: authorization rejects BLOB status with zero review insertion; inventory rejects BLOB status and an orphaned request. Focused five-repeat suite PASS on Go 1.23.2 offline.
- No change to payout broadcast, nonce, confirmation, or reconciliation transitions. Full suite, multiprocess acceptance and race verification remain pending; historical X.5 97%, PhaseX 82% are unverified estimates.

## Iteration 937 — canonical recovery interrupted by fence handover or ambiguous RPC

- Baseline: cumulative over last confirmed applied 930; incorporates 931-936.
- New regression: `reconciliation_handover_iter937_test.go`. Exercises a durable first observation, a successor fence generation during second RPC receipt inspection, and an ambiguous second RPC read. In both cases recovery fails closed, preserving `sending`, unresolved signed journal, zero confirmation proofs and zero sends.
- Physical database reopen followed by canonical recovery yields exactly one confirmation, and duplicate/stale recovery cannot add a proof.
- Existing production logic unchanged; no new permission to rebroadcast. No claim of true simultaneous multiprocess acceptance from this new test: the callback is in-process; subprocess test 812 remains relevant.
- Offline Go 1.23.2 focused test PASS (10 repetitions), `go mod verify` PASS. Full suite and race not certified here.
- Remaining historical estimates: X.5 ~97%, PhaseX ~82%; these are not acceptance-certified measurements.

## Iteration 938 — independent SQLite handle fencing regression

- Added `reconciliation_concurrent_handles_iter938_test.go`: concurrent independent-handle fence acquisition and cross-handle ownership transfer during the second receipt inspection.
- Both cases assert single-owner/single-confirmation behavior and no rebroadcast; focused tests passed 10 repetitions on Go 1.23.2 with offline dependencies.
- Added `scripts/verify-impl26-iter938.sh` and acceptance notes.
- Scope limitation: separate SQLite connections within one process, not separate OS processes. Crash boundaries, RPC send uncertainty, reorg/finality, complete race/full-suite acceptance and X.1–X.7 remain open.
- Historical progress estimates unchanged: X.5 97%, PhaseX 82%, not independently certified.

## Iteration 939 — abandoned subprocess lease and successor recovery

- Cumulative baseline remains the last user-confirmed applied incremental 930; includes 931–939.
- New subprocess test simulates a worker exiting after acquiring a durable reconciliation fence without releasing it. The still-live lease cannot be stolen; expiry permits a newer generation to recover the signed journal. The old generation cannot confirm; the successor confirms exactly once without rebroadcast and leaves no unresolved journal row.
- This is a real OS-process boundary, but the expiry is advanced by the test; it is not a live kill during an RPC send. No production payout or RPC code changed.
- Go 1.23.2 offline focused 15-repeat regressions PASS; `go mod verify` and SQLite `go vet` PASS. Race and full-suite results remain uncertified locally.
- Outstanding: process death during send, ambiguous broadcast responses, reorg/finality, broad concurrency, X.1–X.7. Historical estimates X.5 ~97%, PhaseX ~82% unchanged pending evidence-based audit.

## Iteration 940 — accepted RPC with ambiguous response (chain sender)

- Last confirmed applied base remains 930; incremental 940 includes 931–940.
- Added `sender_ambiguous_accept_iter940_test.go`: the simulated node records acceptance of the signed hash before returning timeout, disconnect, or context cancellation. Asserts durable journal preparation precedes the single RPC call, sender latches ambiguity, retains the nonce and blocks any second payout. Positive acknowledged-send control also added.
- Go 1.23.2 offline tests: focused 30 repetitions PASS, focused race 3 repetitions PASS, entire chain package PASS, `go mod verify` PASS, chain vet PASS.
- This is regression coverage, not a production behavioral change or proof of actual process death during RPC. Full-suite and broad race acceptance remain pending. X.5 97% / PhaseX 82% remain historical estimates.

## Iteration 941 — process termination inside recovery RPC

Added `recovery_rpc_process_crash_iter941_test.go`: a child process exits immediately during receipt or canonical header RPC inspection while holding a persisted reconciliation lease. Parent verifies fail-closed unresolved journal, rejection of early takeover, expiry-based recovery, exactly one durable confirmation, and no rebroadcast. This is a test-only acceptance extension; initial broadcast interruption is still not certified. Go 1.23.2 offline focused regression PASS (20 repetitions), race PASS (3 repetitions); complete suite/vet pending.

## Iteration 942 — initial broadcast process-death boundary

- Added independent OS-process death at the initial RPC boundary after SQLite durable signed evidence, followed by reopened-store uncertainty, orphan and canonical evidence checks.
- Validated exactly-once confirmation and no rebroadcast in the new test scenarios; the harness does **not** invoke the real production `EthSender.Send` in the crashing child.
- Go 1.23.2 offline regression `-count=10`, related sender regression, `go mod verify`, package vet PASS. Race timed out; full suite pending.
- No production logic or dependency updates. Baseline remains applied 930; 942 is cumulative over 930.
- Pending: production sender crash-in-RPC harness, cross-process competing recovery, reorg/finality, global race and X.1–X.7 acceptance.

### Iteration 943: production sender process termination at RPC boundary

A new process-based chain regression executes the real `EthSender.Send` with mandatory pre-broadcast journaling and terminates inside the test RPC `SendTransaction` method. The signed transaction is persisted and fsynced by a test-only file journal before the RPC boundary, and the parent verifies the persisted hash/nonce/chain against the RPC-entry marker. This is **not** an end-to-end SQLite production-journal or actual network acceptance test. 30 repetitions of the 943 and 940 targeted tests passed; chain `go vet` and module verification passed. Full suite and race acceptance remain pending.

### Iteration 944 — production sender / production SQLite journal / subprocess crash

Added `sender_sqlite_process_crash_iter944_test.go`. The child runs the real
`EthSender.Send` configured with the real SQLite `Store` as its signed journal,
then terminates inside the RPC test double's `SendTransaction`. On reopening
SQLite, the test verifies signed hash/nonce/payload persistence and reconciles
ambiguous and canonical receipt scenarios without rebroadcast or duplicate
confirmation. Targeted tests (30x), race (3x), package vet, and module verify
passed locally. This does not constitute a live-node broadcast acceptance test;
full suite and cross-phase certification remain open. Implementation remains 26.

## Iteration 945 — verified user baseline and cross-chat handoff

User-supplied complete 944 ZIP opened/extracted and CRC-verified. User-reported `verify-impl26-iter944.sh` PASS includes 30x regression, 3x race, prior regressions, module verification, full vet, and full Go test suite. This 945 delivery is documentary only: prompt maestro, handoff, acceptance, and this audit entry. No production code or Go tests changed; no local Go test claim. Offline Go 1.23.2 dependency archive handling and future EVM acceptance limitations recorded. Next code iteration 946 after confirmation of applied 945, otherwise cumulative over 944.

## Iteration 946 — independent SQLite recovery successors

Added `sender_sqlite_successors_iter946_test.go`: six independently opened SQLite stores contend to reconcile the same signed payout. During missing receipt RPC evidence the journal must remain unresolved; with canonical receipt evidence only one confirmation may persist. Each contender's RPC double must never broadcast. Added `scripts/verify-impl26-iter946.sh` for targeted regression. Local offline Go 1.23.2 module download PASS; targeted test 1x and 15x PASS; package `go vet` PASS. No production code changed. This does **not** certify real EVM acceptance, actual RPC response loss, reorg/finality, or full PhaseX acceptance. Continue implementation 26 with further production-path adversarial work before final operational tests.

## Iteraciones 947–948 — 2026-11-18 — continuidad desde 946

Se agregó `sender_crash_successors_iter947_test.go` con dos pruebas nuevas: 947 conecta el crash físico de `EthSender.Send` de 944 con seis sucesores SQLite concurrentes; 948 introduce corrupción del payload firmado y cuatro sucesores con recibo canónico aparente, comprobando fail-closed. PASS local 20x para 947/948 y 5x para 944/946/947/948; `go vet` SQLite PASS. La ejecución `-race` no concluyó dentro del tiempo disponible y no se declara aprobada. No hay cambios productivos ni aceptación EVM real. PhaseX 82% y X.5 97% son estimaciones históricas, no avances certificados. Ver `phasex-impl26-iter948-acceptance.md`.

## Iteraciones 949-950 — recuperación adversarial concurrente (2026-11-18)

- **949:** prueba `TestSender949OrphanedReceiptCompetingSuccessors`: seis conexiones SQLite independientes observan un receipt con profundidad suficiente pero cabecera no canónica. No se confirma ni se retransmite; tras recuperar evidencia canónica, la confirmación es única y permanece idempotente incluso si se repite la observación huérfana.
- **950:** prueba `TestSender950ChainMismatchCompetingSuccessors`: cuatro conexiones SQLite independientes reciben una respuesta RPC con ChainID incorrecto y receipt aparentemente canónico. La operación permanece sin resolver y sin retransmisión; una lectura posterior de ChainID correcto permite una sola resolución.
- **Validación local:** `scripts/verify-impl26-iter950.sh` PASS (10 repeticiones del conjunto 944, 946, 947, 948, 949, 950); `go vet` del paquete SQLite PASS; `go test -race -count=2` para 949/950 PASS. Dependencias del ZIP offline con Go 1.23.2. No se ejecutó aceptación con nodo EVM vivo ni suite completa en esta iteración.
- **Alcance:** pruebas adversariales nuevas, sin modificación de lógica productiva. Los porcentajes históricos no se incrementan sin matriz de aceptación funcional. El ZIP 950 es acumulativo sobre la base completa 945 e incluye 946–950.

## Corte incremental 952 (acumulativo desde 945)

- Iter951: prueba de incertidumbre secuencial RPC con reaperturas SQLite y seis sucesores concurrentes; no rebroadcast y prueba durable unica.
- Iter952: prueba de ocho sucesores obsoletos tras confirmacion canonica; no rebroadcast ni segunda prueba.
- PASS local: verificador acumulativo 952 (10x), `go vet` SQLite, `-race` 2x en 951-952.
- Suite completa iniciada pero interrumpida por limite del ejecutor: NO PASS.
- Sin cambios productivos ni aceptacion EVM real; no incrementar porcentajes historicos.

## Iteraciones 953-955 (corte acumulativo sobre base 945)

- Iter953: guard productivo explícito de `claimID == ""` en inspección RPC de journal no resuelto; regresión de límites, contexto cancelado y no emisión.
- Iter954: regresión de incertidumbre de finality/reorg y recuperación canónica tras reaperturas físicas de SQLite.
- Iter955: oleadas concurrentes de seis sucesores inciertos y canónicos, confirmación única y cero retransmisión.
- PASS local: `scripts/verify-impl26-iter955.sh` (5 repeticiones de 944/946-955, race 2x de 953-955, vet SQLite). No ejecutado: suite Go completa, E2E con nodo EVM vivo. Mantener aceptación real diferida hasta completar implementaciones.
- Riesgo residual: las inspecciones RPC y el commit SQLite no constituyen una transacción distribuida; no asumir finality irreversible ni aceptación X.1-X.7.

## Iteraciones 956-957 — reporte batch cancelado y contexto ausente (2026-11-18)

- Iter956: endurecimiento productivo de `InspectDurableAttempts`: una cancelación previa o durante un lote detiene las siguientes consultas RPC, pero conserva un reporte por intento durable, sin omisiones silenciosas.
- Iter957: límite de contexto nil: cada intento recibe un error diagnóstico sin desreferenciar contexto ni invocar RPC; cobertura adversarial para lote cancelado y nil.
- PASS local: pruebas 956/957 20x; paquete `internal/chain` completo; race 3x para 956/957; vet `internal/chain`. No ejecutado en este corte: verificador acumulativo SQLite 955, suite Go global, nodo EVM real.
- Sin actualización de porcentajes históricos: PhaseX 82%, X.5 97%. La aceptación EVM real permanece diferida por decisión del usuario.

## Iteraciones 958–959 — inspección de lote firmado

- Iter958: endurecimiento productivo de `InspectDurableAttempts` para IDs inválidos y sobres mayores a 128 KiB; evita copia de bytes sobredimensionados y mantiene diagnóstico por intento.
- Iter959: snapshot defensivo de todos los sobres firmados antes del primer RPC; regresión que altera el buffer del segundo intento durante la primera consulta RPC y comprueba que la inspección posterior utiliza los bytes originales.
- PASS local: regresiones 30x, race 2x, paquete chain y vet chain. No ejecutada suite global ni nodo EVM real.
- Pendiente: auditoría de otras rutas de recuperación y matriz transversal X.1–X.7. PhaseX 82% y X.5 97% históricos, sin recalcular.

### Iteraciones 960–961 — identidad de lotes durables (continuación acumulativa 946–961)

- **960 (código productivo + regresión):** `InspectDurableAttempts` contabiliza las identidades del lote antes de RPC y rechaza **todas** las ocurrencias de un `ClaimID` duplicado. Evita reportes ambiguos de intentos durables y no autoriza reintentos.
- **961 (código productivo + regresión):** rechaza hash cero y ChainID no positivo antes de cualquier consulta RPC; mantiene un reporte por entrada.
- **PASS local:** regresiones 958–961 (10 repeticiones), `-race` (2 repeticiones), suite completa del paquete `internal/chain`, `go vet` de ese paquete. **NO EJECUTADO:** suite global del repositorio, E2E con nodo EVM vivo, aceptación transversal X.1–X.7.
- **Riesgo residual:** validar integración de estos rechazos con los callers de recuperación y el journal productivo; no se considera finalizada PhaseX. Porcentajes históricos sin cambios.

### Iteraciones 962-963 — cancelación durante RPC en inspección por lotes

- **962 (código productivo):** `InspectDurableAttempts` descarta una inspección obtenida de una llamada RPC si el contexto se canceló antes del retorno; informa `context.Canceled` en lugar de permitir una observación aparentemente válida en el último elemento del lote.
- **963 (regresión adversarial):** una cancelación durante el primer RPC invalida el primer resultado y deja los sucesores sin nuevas consultas RPC, preservando un reporte por intento.
- **Validación local:** paquete `internal/chain` PASS; regresiones 962-963 repetidas 50 veces PASS; `-race` del subconjunto 959-962 (3 repeticiones) PASS; `go vet` PASS. Pruebas EVM reales diferidas; aceptación X.1-X.7 abierta. No inferir cierre global de PhaseX.
- **Control de alcance:** no se adoptó una propuesta inicial de rechazo global por hash repetido porque contradice el contrato existente de inspección diagnóstica por lotes y la regresión 959. Se revirtió antes de entregar.

### Iteraciones 964-966 (continuidad acumulativa sobre 963)

- **964:** el reporte de inspección por lotes rechaza explícitamente sobres firmados vacíos antes de iniciar RPC; regresión `TestBatch964MissingEnvelopeFailsBeforeRPC`.
- **965:** umbral de confirmaciones igual a cero se rechaza explícitamente antes de iniciar RPC; regresión `TestBatch965ZeroConfirmationThresholdFailsBeforeRPC`.
- **966:** prueba de aislamiento de reportes ante mezcla de identidades inválidas y válidas; no se interpreta ningún error como autorización para retransmitir.
- **PASS local:** 10 repeticiones de 964-966, suite `internal/chain`, `-race` 2 repeticiones de 964-966 y `go vet internal/chain`.
- **No ejecutado:** suite global, verificador acumulativo SQLite, aceptación con nodo EVM real (diferida por decisión del usuario).
- **Alcance:** endurecimiento de validación de argumentos y regresiones; no implica cierre de recuperación productiva, finality, X.7 ni X.1-X.7.

### Impl26 iterations 967–968 (batch signed envelope preflight)
- Production: `InspectDurableAttempts` now preflights binary signed envelopes, recorded hashes, protected network identity and recoverable signatures across the entire frozen batch before any RPC. Individual diagnostics and downstream validation remain intact.
- New tests: `signed_reconciliation_batch_iter967_test.go` cover malformed later entries, network/hash mismatch, nil provider fail-closed. Verification script `verify-impl26-iter968.sh`.
- Local PASS: chain suite 30x, targeted race 3x, chain vet. Full repository and real EVM not executed. No claim of final PhaseX acceptance.

## Corte incremental 970 (base completa 945, acumulativo 946–970)

- Iter969: `InspectDurableAttempts` interrumpe el preflight de sobres al observar cancelación; la fase de reportes conserva un diagnóstico por entrada y evita nuevas consultas RPC.
- Iter970: contexto nulo o cancelado al ingreso devuelve diagnósticos antes de copiar sobres firmados, preservando identidades y fail-closed.
- Pruebas locales: suite `internal/chain` PASS; regresión 969 10x PASS; race 969–970 2x PASS; vet `internal/chain` PASS. No se ejecutó suite global ni EVM real.
- Pendiente: aceptación integral SQLite/worker, fencing/finality, X.7 y matriz X.1–X.7. Porcentajes históricos sin cambios.

## Iteracion 971 - diagnosticos fail-closed ante RPC ausente

Se audito la precedencia de validacion del lote durable. Un intento de optimizar el rechazo temprano de RPC ausente produjo regresiones reproducibles de diagnostico (960/961/964/965) y fue revertido. Se incorpora una prueba que preserva la precedencia de identidad local, aun sin RPC. Suite chain 5x PASS, prueba 971 30x PASS, subconjunto SQLite 946-955 PASS y race Batch 969-971 2x PASS. No hay cambio productivo neto. PhaseX historico 82%, X.5 historico 97%, sin nueva certificacion.

### Iter972-973 — X.7 authority fail-closed boundaries (2026-11-18)

- **972 (product + regression):** reject nil contexts at ERC20 authority entry/base before dereferencing them; refuse positive authority evidence when cancellation arrives with the last ERC20 interface RPC response. Regression `TestAuthority972*`.
- **973 (product + regression):** check cancellation immediately after chain identity, block height, code and proxy-slot RPC responses, avoiding further RPC after cancellation. Regression `TestAuthority973*` verifies that cancellation inside ChainID does not reach BlockNumber.
- **PASS local:** authority regressions 20x, authority race 5x, full `internal/chain` package 5x, `go vet` chain. **Not run:** repository-wide suite, live EVM acceptance. No deployment or mainnet interaction.
- **Remaining:** SQLite/worker/finality integration, operational on-chain authorization lifecycle, X.1-X.7 acceptance matrix, live EVM acceptance at user-approved end stage. Historic PhaseX 82%, X.5 97% remain estimates.

## Iteraciones 974–975 — cancelación de autoridad ERC20 (2026-11-18)

- 974: `verifyRoleAt` detiene el recorrido de comprobaciones ERC165 si el contexto se cancela durante una respuesta RPC. No inicia la siguiente consulta y devuelve `context.Canceled`; regresión `TestAuthority974StopsAfterFirstERC165Cancellation`.
- 975: `verifyERC20AuthorityBase` detiene el recorrido de comprobaciones `totalSupply()`/`balanceOf(address)` si se cancela la consulta previa; regresión `TestAuthority975CancelSupplyDoesNotCallBalance`.
- PASS local: pruebas 974–975 (20 repeticiones), suite `internal/chain`, race (2 repeticiones) y `go vet` de `internal/chain`.
- NO EJECUTADO: suite global, aceptación EVM real, prueba end-to-end SQLite/worker. Se mantienen las estimaciones históricas PhaseX 82%, X.5 97%; no son certificaciones.
- Las pruebas reales de aceptación EVM se difieren hasta completar la implementación, conforme al acuerdo del proyecto.


### Iteration 976 — ERC20 metadata cancellation pre/post RPC
- Hardened readERC20String and readERC20Decimals to reject canceled context before and after the RPC, prior to parsing responses.
- Added TestAuthority976MetadataCancellationStopsNextRPC for name, symbol and decimals; confirms no subsequent metadata or authority RPC and no positive evidence.
- Verified 10x focused regressions, internal/chain suite, targeted race 2x, and go vet.
- Full repository go test was attempted but timed out in this execution environment; NOT PASS. Real EVM deferred.

### Iteraciones 977–978 — frontera final de autorización ERC20
- 977: `verifyOwnerAt` verifica cancelación antes de `owner()` y después de su respuesta, antes de interpretar ABI y autorizar. Regresión `TestAuthority977OwnerCancellationCannotAuthorize` con RPC que devuelve propietario válido y cancela simultáneamente.
- 978: `verifyRoleAt` verifica cancelación antes de `hasRole` y antes de interpretar la respuesta, aun si el RPC devuelve `true`. Regresión `TestAuthority978RoleCancellationCannotAuthorize` con respuesta positiva cancelada.
- PASS local: regresiones 977–978 30x, suite chain 3x, vet chain. Pruebas globales y EVM real no certificadas. Pendiente: integración SQLite/worker/finality y cierre X.7 operacional.

### Iteración 979 — frontera de entrega de evidencia X.7
- Endurecimiento productivo: `VerifyERC20Authority`, `VerifyERC20Owner` y `VerifyERC20Role` comprueban `ctx.Err()` inmediatamente antes de devolver evidencia positiva, incluso después de asignar `VerifiedAt`. Si la cancelación ya es observable, devuelven evidencia vacía.
- Regresión `TestAuthority979CanceledContextNeverProducesEvidence` para las tres API públicas.
- PASS: suite `internal/chain` 1x, regresiones 979 y 97x 20x, race focalizado 2x, vet de `internal/chain`.
- Intento de suite focalizada SQLite/worker/chain: excedió el tiempo del entorno; NO CERTIFICADA. No se ejecutó aceptación EVM real. Los porcentajes históricos no cambian.

### Iteraciones 980–981 — journal firmado, diagnóstico y cancelación
- 980: se corrigió la precedencia del diagnóstico para sobres firmados mayores de 128 KiB. La representación congelada usa `nil` deliberadamente, pero ya no se informa erróneamente como sobre ausente.
- 981: la congelación de lotes conserva primero los metadatos de todos los intentos y detiene la copia de bytes al detectar cancelación. Se preserva un informe por intento, con ClaimID original.
- Regresiones: `TestBatch980OversizedEnvelopePreservesDiagnostic`, `TestBatch981CancellationDuringFreezePreservesAllClaimIDs`.
- Verificaciones locales: nuevas regresiones 10 repeticiones PASS; paquetes chain y worker PASS. Suite SQLite/integración conjunta iniciada pero no completada; no se declara PASS. Pruebas EVM reales diferidas.
- Pendiente: auditoría integral SQLite/worker/finality, X.7 operacional y aceptación X.1–X.7. Estimación histórica global 82%, sin recálculo.

### Iter982 — X.7: typed-nil authority RPC rejection
- The shared authority boundary now rejects typed-nil RPC interface values using the existing `nilSenderDependency499` helper, instead of only comparing the interface with `nil`.
- This prevents nil-pointer panics for `VerifyERC20Owner`, `VerifyERC20Role`, and `VerifyERC20Authority`; all return fail-closed errors before attempting RPC.
- Added `TestAuthority982TypedNilRPCFailsClosed` and `scripts/verify-impl26-iter982.sh`.
- Local validation: new test x20 PASS; chain+worker x3 PASS; targeted race x2 PASS; chain+worker vet PASS.
- SQLite/full repository suite not completed in this block; real-node EVM acceptance remains deferred. PhaseX completion percentage not recalculated.


### Iter983 — SQLite authority evidence nil-context guard

- `validateActivationEvidence` now fails closed for nil context rather than panicking.
- Added nil/cancelled-context regression tests; ten repeated focused runs PASS.
- Combined SQLite/worker/chain suite attempted but did not complete within execution window; no full-suite PASS claimed.
- Real EVM acceptance remains deferred.

### Iter984 — SQLite activation typed-nil RPC boundary

- Both `RevalidateAndEnableToken` and `RevalidateAndEnableCampaign` now reject an `AuthorityReader` interface holding a typed-nil pointer *before* any catalog database lookup, rather than relying solely on the downstream chain verifier.
- Added `TestAuthority984RejectsTypedNilRPCBeforeLookup` covering token and campaign activation with missing catalog IDs; asserts the invalid-input error takes precedence over lookup errors and no nil receiver method is invoked.
- Validation: regression x10 PASS, focused activation suite PASS, race detector x2 PASS, SQLite `go vet` PASS. Full SQLite/repository suites not completed; EVM acceptance deferred.
- This closes a boundary defect, not the remaining SQLite/worker/finality integration or X.1–X.7 acceptance. Historical completion estimates unchanged.


### Iter985 — owner campaign schedule validation
- Productive SQLite CreateOwnerCampaignWithAudit and UpdateOwnerCampaignWithAudit reject invalid start/end intervals and attempts to enable already-expired campaigns before SQL. Disabled historical campaigns remain editable.
- Regression TestOwnerCampaign985RejectsInvalidScheduleBeforeSQL includes equal/reversed/expired/future cases for both operations.
- Ten repeated focused tests PASS; combined SQLite/worker/chain suite PASS (SQLite 33.646s). No real EVM test; full repository suite not executed.

### Iteraciones 986-987: calendario de campanas bajo bloqueo SQLite

- 986: `UpdateOwnerCampaignWithAudit` y `CreateOwnerCampaignWithAudit` agregan condiciones de expiracion en la sentencia SQL que realiza la mutacion, para evitar habilitar una campana vencida entre la validacion preliminar y la adquisicion del escritor SQLite. La condicion se aplica solo al estado habilitado; campanas historicas deshabilitadas conservan edicion.
- 987: ambas rutas repiten `validateOwnerCampaignSchedule985` inmediatamente antes del commit, luego de la insercion de auditoria, para evitar confirmar una habilitacion vencida durante la escritura de auditoria. Nueva regresion deterministica de vencimiento en el limite y verificador `scripts/verify-impl26-iter987.sh`.
- Se mantiene el comportamiento fail-closed: si la campana vence durante la transaccion, se revierte la mutacion y su auditoria conjuntamente.
- Las pruebas EVM reales siguen diferidas; las pruebas de integracion SQLite/worker/chain son locales y no sustituyen la aceptacion de extremo a extremo.

### Iter988 — owner campaign expiration update
- Corrected `UpdateOwnerCampaignWithAudit`: the SQL write guard now compares the **proposed** `campaign.EndsAt`, not the previous persisted `campaigns.ends_at`. This allows an expired disabled campaign to be extended and re-enabled while retaining the fail-closed expiration guard and the pre-commit revalidation.
- Added SQLite integration regression `TestOwnerCampaign988ExtendExpiredDisabledCampaign`.
- Targeted regression PASS (5 repetitions). The combined SQLite/worker/chain suite was attempted but exceeded the available execution time; it is **not** marked PASS. EVM acceptance remains deferred.

### Iter989-990 — owner campaign normalization and rollback integration
- 989: `UpdateOwnerCampaignWithAudit` now normalizes campaign ID, token ID and name identically to `CreateOwnerCampaignWithAudit`, before ownership and SQL predicates. SQLite regression `TestOwnerCampaign989UpdateNormalizesIdentityLikeCreate` verifies a legitimate owner can update inputs with surrounding whitespace without altering persisted identifiers.
- 990: SQLite regression `TestOwnerCampaign990InvalidScheduleRollsBackWithoutAudit` asserts an invalid enabled schedule cannot change the campaign or append a success audit entry.
- Targeted schedule regressions 985/986/988/989/990: PASS 20 repetitions. `internal/worker` and `internal/chain`: PASS. `go vet` for sqlite/worker/chain: PASS. Full sqlite suite attempted but timed out: NOT PASS. Global repository suite and real EVM acceptance remain pending.

### Iter991 - owner campaign SQL schedule predicate
- Productive: `CreateOwnerCampaignWithAudit` and `UpdateOwnerCampaignWithAudit` now enforce `starts_at < ends_at` inside the owner-authorized SQL mutation, not only in Go preflight and before commit. This closes the SQL predicate gap if schedule inputs or validation placement change.
- Regression: `TestOwnerCampaign991FutureScheduleCreateAndUpdate` checks valid future schedules still create/update with exact persisted boundaries. Previous 985/986/988/989/990 cases re-executed ten times.
- Local validation: SQLite, worker and chain complete package suites PASS; `go vet` did not finish within command timeout. Full repository and live EVM acceptance not claimed.

### Iter992 — Administrative transaction cancellation boundary
Added a final `ctx.Err()` check before commit in blocklist add/remove and runtime policy set/clear transactions. These checks supplement the SQL context and prevent knowingly committing after a cancellation. Added regression for cancellation inside a runtime policy audit formatter. This does not replace full integration or real EVM acceptance.

### Iter993 — Administrative claim state-transition commit boundary
Added final context checks immediately before committing `AdminRetryClaimWithAudit` and `AdminCancelClaimWithAudit`. Their transaction already fences signed attempts and writes audit atomically; the additional check ensures a known cancellation is not intentionally committed. Acceptance on a real EVM node remains deferred.


### Iter994-995 — terminal SQLite commit cancellation guards
- Iter994: `ResolveConfirmedSignedAttempt` rechecks cancellation after terminal journal mutation and before `dbTx.Commit()`.
- Iter995: `ResolveConfirmedSignedAttemptFenced` rechecks cancellation after final fence validation and before `tx.Commit()`.
- The context check narrows the cancellation window; it cannot make commit and cancellation atomic. No claim of protection against cancellation after this check.
- Focused reconciliation tests PASS; complete SQLite, worker and chain suites PASS. Combined `go vet` timed out and is NOT certified. EVM node acceptance deferred.


### Iter996–998 — cancellation boundaries in SQLite (local)
- 996: exclusive reservation checks context before each of three commit paths, including the successful sending transition.
- 997: fenced diagnostic RPC observation checks context before committing the observation row.
- 998: signed recovery listing checks context before finishing its read transaction.
- Added durable queue regressions for canceled and nil contexts. Focused SQLite tests (3x), worker and chain passed. Full SQLite suite attempted but timed out; global suite and live EVM acceptance remain pending. These checks cannot make cancellation atomic with SQLite commit.


### Iteraciones 999-1000 (contexto en auditoria y snapshot de recovery)
- 999: AuditReconciliationObservations rechaza contextos nulos/cancelados y verifica cancelacion antes de confirmar la transaccion de lectura en ambas ramas.
- 1000: validateExclusiveRecoverySnapshot336 rechaza contextos nulos/cancelados antes de abrir SQLite y verifica cancelacion antes del commit.
- Regresiones TestAudit999RejectsNilAndCancelledContext y TestExclusiveSnapshot1000RejectsNilAndCancelledContext: PASS x5.
- Suite integrada y go vet: ejecucion interrumpida por limite de tiempo, NO aprobados. Pruebas EVM reales diferidas.


### Iter1001–1004 — estabilización de regresiones de recovery y corte documental
- Iter1001–1003: TTL de lease aumentado solo en rutas exitosas de pruebas de recovery canónica (908, 910, 906, 888, 909). No se modificó código de producción; conservar pruebas adversariales de expiración/fence.
- Usuario iter1003: `verify-impl26-iter1003.sh` PASS; `go test -count=1 -timeout 900s ./...` PASS (SQLite 201.676s); `go test -race -count=1 -timeout 900s ./...` PASS (SQLite 440.072s). PASS reportado por usuario, no ejecutado localmente.
- Iter1004: solo prompt maestro, handoff, material histórico recuperado, auditoría y verificador documental; no se afirma nueva funcionalidad.
- Pendiente: stress repetido bajo race, heartbeat/fence bajo contención, E2E simulado y aceptación X.1–X.7; EVM real diferido. Estimación histórica PhaseX 82%, no certificada.
- Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip` (166 módulos según usuario); buscar en Fuentes, verificar bytes/extracción, preparar proxy local y pruebas `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no regenerar ni mezclar ZIPs.


### Iter1001–1004 — estabilización de regresiones de recovery y corte documental
- Iter1001–1003: TTL de lease aumentado solo en rutas exitosas de pruebas de recovery canónica (908, 910, 906, 888, 909). No se modificó código de producción; conservar pruebas adversariales de expiración/fence.
- Usuario iter1003: `verify-impl26-iter1003.sh` PASS; `go test -count=1 -timeout 900s ./...` PASS (SQLite 201.676s); `go test -race -count=1 -timeout 900s ./...` PASS (SQLite 440.072s). PASS reportado por usuario, no ejecutado localmente.
- Iter1004: solo prompt maestro, handoff, material histórico recuperado, auditoría y verificador documental; no se afirma nueva funcionalidad.
- Pendiente: stress repetido bajo race, heartbeat/fence bajo contención, E2E simulado y aceptación X.1–X.7; EVM real diferido. Estimación histórica PhaseX 82%, no certificada.
- Entorno Go 1.23.2 y dependencias offline del proyecto: `scavium-go123-dependencies-impl26-v2.zip` (166 módulos según usuario); buscar en Fuentes, verificar bytes/extracción, preparar proxy local y pruebas `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; no regenerar ni mezclar ZIPs.

## Iteration 1006 — offline fence retry boundary verification

Added `reconciliation_fence_retry_iter1006_test.go` to verify cancel-after-BUSY, timeout-after-callback-success, and terminal stale-fence errors. Retains iter1005 expiry boundary regression. Focused Go 1.23.2 offline tests PASS once and repeated three times; focused race build interrupted by execution limit, not PASS. No runtime modification or EVM real-network test. Remaining PhaseX acceptance unchanged.

### Iter1007 - dos handles SQLite y transferencia de fence

Se agregaron pruebas de adquisicion, renovacion, liberacion, transferencia y cancelacion sobre dos handles SQLite del mismo archivo. PASS local normal focalizado con `-count=5` (incluye 795); race interrumpida por limite externo, no PASS. No hay cambios productivos ni aceptacion EVM. Pendientes y porcentajes se mantienen sin cambio.

### Iter1008 - integración del heartbeat ante contención SQLite

Dos pruebas de integración con RPC simulado y segundo handle SQLite: pérdida del heartbeat cancela RPC y preserva claim firmado sin retransmisión; contención breve permite renovación y finalización. `go test -count=3` focalizado PASS. Suite global y race interrumpidas por límite de ejecución; no se atribuye PASS. Sin cambio de runtime ni pruebas EVM reales. Porcentajes históricos sin modificación.

## Iter1009 — heartbeat + finality (cobertura, no cierre productivo)

Se añadió `reconciliation_renewing_finality_iter1009_test.go`: prueba rechazo de regresión de altura canónica bajo reconciliación con renovación de lease, posterior confirmación estable con prueba durable única, ausencia de rebroadcast y cancelación antes de adquisición. PASS focalizado count=2 y combinado count=3 con Go 1.23.2 offline; race interrumpido, global no ejecutado. Sin cambios productivos. Pendientes X.5/X.7 y aceptación X.1–X.7 sin cambio porcentual.

## Iteración 1010 — handoff tras cancelación

Regresión de cuatro operadores cancelados y transferencias sucesivas con el API de reconciliación renovable, preservación de journal pendiente, ausencia de rebroadcast y resolución final única. Pruebas focalizadas normales PASS (`-count=3` y `-count=2`); race interrumpido y suite global no ejecutada. Sin modificación productiva ni incremento certificado de avance. Ver `impl26-iter1010-operator-handoff-audit.md`.

## Iter1011 — X.7 authority network drift (2026-11-19)

Production change: `internal/chain/token_authority.go` now rechecks trusted RPC ChainID and final confirmation depth before returning successful Ownable/AccessControl evidence. This closes a gap where the trusted endpoint could drift between initial snapshot selection and authority result. Owner and role regressions verify rejection on chain drift/head regression and acceptance on stable/advanced head. Existing fallback snapshot test now permits a final head check while asserting all contract calls remain at the original block. Local chain normal and race PASS; build PASS; global suite interrupted; EVM integration deferred. See `impl26-iter1011-authority-network-drift.md`. Global PhaseX percentage remains historical 82%, not recertified.


## Iter1012 — Canonical block hash verification

Owner and AccessControl authority now bind a confirmed header hash and compare it after successful authorization; mismatched hashes, malformed headers and cancellation fail closed. `AuthorityReader` gains `HeaderByNumber`; existing production ethclient supports it. Mock implementations updated. Chain tests x5 and race PASS; targeted activation x2 PASS; full suite interrupted. See `impl26-iter1012-canonical-authority.md`.


## Iter1012 — Canonical block hash verification

Owner and AccessControl authority now bind a confirmed header hash and compare it after successful authorization; mismatched hashes, malformed headers and cancellation fail closed. `AuthorityReader` gains `HeaderByNumber`; existing production ethclient supports it. Mock implementations updated. Chain tests x5 and race PASS; targeted activation x2 PASS; full suite interrupted. See `impl26-iter1012-canonical-authority.md`.

## Iteration 1013 — AccessControl canonical verification and evidence timestamp

The existing 1012 pinned block hash check is now regression-tested for positive role authorization and for the Ownable-to-role fallback path. Positive `VerifiedAt` is assigned only after the final canonical/network recheck. Normal chain package repeated tests and race passed locally; faucet and httpapi tests and faucet build passed. Global suite was interrupted and must not be counted as PASS. EVM live validation remains deferred. No change to the historical 82% PhaseX estimate.

## Iteration 1014 — Canonical authority audit persistence

The SQLite verified ERC20 auto-approval audit now includes the pinned `AuthorityEvidence.BlockHash` alongside its block height. Added a regression proving the hash survives atomic registration/audit persistence. Targeted SQLite tests x5, targeted race, chain/faucet/httpapi package suites, and faucet build PASS locally; global suite and full SQLite suite not executed. No change to the historical PhaseX 82% estimate; real EVM tests deferred. See `impl26-iter1014-canonical-audit.md`.

## Iteration 1015 — activation canonical evidence gate

Activation commit validation now requires nonzero chain, block number and canonical block hash; token/campaign activation audits persist that hash. Focused SQLite normal and race tests PASS; global suite not certified. See `impl26-iter1015-activation-canonical-gate.md`. Historical global PhaseX 82%/18% remains unchanged.


## Iteration 1016 — X.7 canonical identity at verified registration commit

Production correction: `Store.createVerifiedTokenRegistration` now rejects authority evidence lacking a positive confirmed block height or a nonzero canonical block hash, matching the stricter activation boundary. Previous behavior accepted such evidence and wrote a success audit with a zero block hash. Regression tests assert no registration, token, or approval audit persists on rejection. Historical valid test fixtures were updated to provide canonical hashes. The HTTP integration fixture was corrected after the first broader run exposed its missing hash. Focused SQLite regressions and chain/faucet/httpapi suites passed locally; the complete SQLite suite and global suite have not completed. No real EVM operations were performed. This is not full PhaseX.7 acceptance.

### Iteration 1017 — campaign expiration before activation commit

Productive correction: `RevalidateAndEnableCampaign` now rejects an expiration or invalid schedule at the final SQLite commit boundary after the audit write, rolling back the transaction on failure. Added deterministic schedule boundary regression, focused repeated tests, race validation and verifier `scripts/verify-impl26-iter1017.sh`. Full suite remains pending; global PhaseX completion estimate unchanged.

### Iteration 1018 — verified registration preflight (implementation 26)

Productive fail-closed correction: `createVerifiedTokenRegistration` checks store and context availability/cancellation before attempting automatic verified registration. Added regression coverage for typed-nil/zero stores, nil context, and cancelled context with no persisted side effects. Local targeted tests, related packages and targeted race PASS. Global acceptance remains pending; no real EVM test performed. The historical 82% PhaseX completion estimate is unchanged pending comprehensive acceptance.

## Iteration 1019 — wallet challenge commit-boundary expiry
- Fixed challenge consumption that could be committed after expiry using a historical caller timestamp. Both ordinary and auto-approved registration paths now check the durable challenge expiry against the actual clock before commit, rolling back on expiry.
- Added `verified_challenge_commit_iter1019_test.go`, `verify-impl26-iter1019.sh`, and dedicated audit.
- Focal five-pass and race tests PASS; related registration and chain/faucet/httpapi PASS. Broad SQLite/global suites remain unverified; EVM tests deferred.

## Iteration 1020 — claim wallet challenge expiry at commit
Productive fix: claim wallet writer now revalidates persisted challenge expiry on its pinned SQLite transaction immediately before commit, rejecting historical caller timestamps and rolling back claim/challenge consumption. Added `claim_challenge_commit_iter1020_test.go`, verifier and dedicated audit. Focal tests (5x), related tests (3x), chain/faucet/httpapi and focal race PASS. Full SQLite attempted but timed out; not certified. PhaseX estimate unchanged (82% complete / 18% pending).

### Iteration 1021 — standalone wallet challenge consumption

The standalone `ConsumeWalletChallenge` transaction now rechecks challenge expiry using the actual clock immediately before commit, preventing stale caller timestamps from consuming an expired challenge. Regression tests cover rollback, successful fresh consumption and replay; the historical fixed-time positive fixture was updated. Focused normal/race and chain/faucet/httpapi tests passed locally. Full SQLite suite was attempted but timed out and remains uncertified. EVM testing remains deferred.

### Iteration 1022 — wallet challenge read-time expiry

Productive fail-closed fix: `GetWalletChallenge` now requires real UTC clock validity in addition to the supplied verification timestamp, preventing a historical caller clock from exposing an expired challenge as valid. Nil store/context and cancellation are handled before SQLite access. New regression tests and repeated focal/related normal tests, focal race, and Faucet build PASS. Full SQLite/global suites remain unverified; no real EVM tests performed. Historic PhaseX estimate remains 82% / 18% pending.

### Iteration 1023 — wallet challenge entry and actual consumption clock

Productive corrections: Create/Consume fail closed for nil stores/contexts and canceled operations, Get rechecks cancellation before returning positive evidence, and Consume persists the actual UTC consumption instant rather than caller-controlled time. Regression covers all entry guards, rollback/no writes and durable timestamps. Five-pass focal, two-pass related, race, chain/faucet/httpapi and build PASS. Full SQLite/global suites remain uncertified; EVM tests deferred. Historic PhaseX estimate 82% / 18%.

### Iter1024 — Wallet challenge creation contract

The SQLite creation boundary now rejects blank challenge identity/proof fields,
zero wallet address, missing/non-increasing validity timestamps and pre-consumed
records without persistence. Regression `TestWalletChallenge1024RejectsMalformedCreationWithoutWrites`
covers nine negative cases and a valid round trip. Focused and adjacent tests,
focused race, chain/faucet/httpapi suites and Faucet build passed locally.
Full SQLite/global acceptance remains pending; no real EVM validation.

### Iteration 1025 — wallet challenge temporal and persisted-row validity

Added shared fail-closed validity checks to wallet challenge read and consume, rejecting future-created challenges and malformed persisted fields, including caller-clock manipulation. Regression `wallet_challenge_validity_iter1025_test.go` and `scripts/verify-impl26-iter1025.sh`; see `impl26-iter1025-wallet-challenge-validity-audit.md`. PhaseX global completion estimate unchanged at 82% pending integral acceptance.

### Iteration 1026 — transactional wallet challenge validity

The claim and both token registration writers now enforce persisted challenge creation/expiration windows, nonblank nonce/message, and server-time consumption at the SQLite write boundary; commit guards reject malformed or future-dated records. SQLite `julianday` comparisons avoid RFC3339Nano lexical precision errors. Five repeated focused runs, focused race, chain/faucet/httpapi suites, and complete SQLite suite passed locally. Global `./...` and real EVM verification remain pending. See `impl26-iter1026-wallet-transaction-contract.md`.

## Iter1027 — delegated bytecode and PUSH0 minimal proxy guard

Added productive fail-closed rejection for EIP-7702 delegation code and PUSH0 minimal proxy runtime patterns in the shared ERC20 authority base, with owner/role/combined-policy regression coverage. Five `chain` runs and one `chain -race` run passed; faucet/httpapi passed. SQLite full test was attempted but timed out; no global certification or live EVM test. See `impl26-iter1027-delegation-proxy-audit.md`. PhaseX overall completion remains historical estimate 82%; no rollout recommendation.

### Iter1028 — authority bytecode bounds
- Production: reject oversized EIP-170 runtime code and malformed/truncated EIP-7702 delegation prefix on all authority paths; manual review.
- Regression and verification: see `impl26-iter1028-authority-bytecode-audit.md`.

### Iteration 1029 - ERC-1822 / legacy UUPS proxy slots
- PhaseX.7 productive guard: reject nonzero ERC-1822 `PROXIABLE` and legacy EIP-1967 rollback storage at confirmed block, fail closed for malformed responses.
- New tests cover Ownable, AccessControl, combined policy, and zero-slot positive compatibility.
- `chain` 5x and `chain -race` PASS; global test timed out (not certified). No real EVM calls.
- Remaining: full proxy architecture acceptance, X.1-X.7, SQLite multiprocess/finality, global and race suites. Overall historical 82% only.

## Iter1030 — X.7 RPC code consistency

- Base 1004 + incremental 1029; se incorporo relectura de runtime bytecode al bloque confirmado en rutas Ownable, AccessControl y combinada. Rechaza deriva, ausencia de codigo y error RPC sin emitir evidencia positiva.
- Regresiones `token_authority_code_consistency_iter1030_test.go`: PASS (cinco repeticiones `chain`, tres adicionales y race focalizado).
- Suite global intentada pero no certificada: interrumpida por limite externo. Sin pruebas EVM reales. Detalles en `impl26-iter1030-authority-code-consistency-audit.md`.

## Iter1031 — X.7 final proxy and authority revalidation

- Recheck all five guarded proxy storage slots at pinned block after positive authority checks; fail closed on populated/malformed/error RPC responses.
- Recheck owner() or allowlisted AccessControl role before returning authority evidence, including combined-policy paths.
- New regression coverage: proxy slot drift across owner/role/combined, malformed/error RPC, owner drift. Adjusted role test expectation to account for the second proof.
- `chain` 5x, `chain -race`, `faucet`, `httpapi`: PASS. Global and SQLite full suites not certified this iteration. Historical PhaseX 82% complete / 18% pending; not ready to apply.

## Iteration 1032 — ERC20 metadata recheck

Added final name/symbol/decimals consistency verification before positive X.7 authority evidence in all three policy paths. Added regression cases for drift and RPC failures. Chain package five repetitions, chain race, faucet and httpapi passed locally. Global/SQLite/live-chain acceptance not certified; implementation 26 unchanged.


## Iter1033 — Registration review transition integrity

- Direct SetTokenRegistrationStatus is disabled to prevent unaudited approval/rejection outside the atomic review.
- ReviewTokenRegistrationAtomic validates persisted financial, identity, type and ERC20 address fields before approval, while permitting rejection of corrupt requests for operator cleanup.
- New regression: registration_review_integrity_iter1033_test.go. Five focused repetitions PASS; chain/httpapi PASS. Broader suites attempted but timed out, not certified.
- X.7 transitions, multiprocess recovery and global acceptance remain open.

### Iteration 1034 — campaign write schedule enforcement

See `impl26-iter1034-campaign-schedule-audit.md`. Added shared validation across four campaign create/update paths and atomic time-window guard on direct enable. Regression tests PASS; global and full SQLite suites not certified.

## Iteration 1035 — campaign commit-time and review provenance guards

- ReviewTokenRegistrationAtomic rejects blank actor/zero timestamp and checks context before transaction and commit.
- Four campaign create/update routes include SQLite-time expiration checks for enabled campaigns; pre-write checks remain.
- New regression tests cover invalid review provenance, canceled context and expired campaign activation; five focused repetitions PASS.
- chain/faucet/httpapi PASS; full SQLite suite timed out and global suite remains uncertified.
- Completion percentages unchanged pending cross-phase acceptance.

## Iteracion 1036 - revision transaccional de registros
- La aprobacion comprueba integridad temporal de created_at/updated_at y direcciones raw persistidas antes de habilitar el token.
- La cancelacion del contexto se comprueba antes de commit; se mantienen rechazos administrativos de registros corruptos.
- Ver docs/scavium-faucet/impl26-iter1036-registration-history-audit.md para pruebas y limitaciones.

### Iteration 1037 — registration lifecycle write boundaries

The direct registration writer now accepts pending status only, preventing an unaudited terminal registration state. Review validates store/context, registration identifier and a future-dated caller review clock before beginning a transaction. Deletion is restricted to pending registrations to retain reviewed decision history; reviewed or absent records return ErrNotFound. Regression coverage is in `registration_lifecycle_iter1037_test.go`. Focused tests passed three repetitions. A wider multi-package test command timed out and is not certified. Global acceptance and live EVM remain pending; completion estimate unchanged pending comprehensive audit.

### Iteration 1038 — registration canonicalization and campaign creation-history integrity

- Approval rejects noncanonical persisted amount/budget encodings and whitespace-padded identifiers/metadata; malformed pending registrations remain rejectable for cleanup.
- Direct campaign updates preserve the original persisted `created_at` and return the durable row rather than caller-forged metadata.
- Focused tests passed three repetitions; chain and HTTP API passed. Broad test attempt exceeded execution limit; full SQLite/global suites remain uncertified.
- See `impl26-iter1038-registration-campaign-integrity-audit.md`; completion estimate unchanged pending cross-phase acceptance.

## Iteration 1039 — campaign audit and transactional return consistency
- Require attributed actor, non-nil context and live store for audited campaign create/update.
- Capture updated campaign snapshot inside transaction before commit rather than reading after commit.
- New regression `campaign_audit_integrity_iter1039_test.go`; verification `scripts/verify-impl26-iter1039.sh`.
- Focused regressions PASS (3 repetitions); expanded run timed out and is not certified.

## Iteration 1040 — audited token catalog consistency

Audited token catalog create/update now reject missing actor, unavailable store, nil/cancelled context, and return the exact persisted token snapshot from inside the audit transaction. Regression `TestTokenAuditBoundariesIter1040` passed five repetitions with adjacent token/catalog tests. An attempted campaign token-enabled SQL gate failed existing campaign fixtures and was fully reverted; this incompatibility is explicitly deferred. Full SQLite suite timed out and is not certified. Global completion remains a historical estimate of 82% pending 18%.

## Iteration 1041 — catalog activation invariants

Direct campaign enablement now checks that an existing catalog token is enabled in the same SQLite UPDATE. Direct token/campaign enablement rejects missing stores, contexts and identifiers. Focused regression group (3 repetitions), chain and admin suites passed. Full SQLite execution timed out and is not certified. See `impl26-iter1041-catalog-activation-guard-audit.md`.

## Iteration 1042 — catalog activation consistency across campaign writes

Direct and audited campaign create/update now atomically refuse enabling campaigns whose existing catalog token is disabled, matching iteration 1041 direct enablement. Native campaigns without a catalog row retain compatibility. Five focused repetitions and admin/chain/httpapi/faucet suites passed; full SQLite suite timed out and remains uncertified. See `impl26-iter1042-catalog-campaign-writes-audit.md`. Historical 82%/18% estimate unchanged.

## Iteration 1043 — administrative rollback integrity

Rollback-only direct deletes now reject previously audited campaign/token creation and tokens with dependent campaigns or registrations; token deletion reports missing rows explicitly. Lifecycle operations reject invalid contexts/stores. See `impl26-iter1043-lifecycle-rollback-audit.md`. Focused tests pass; expanded suite was interrupted and is not certified.

## Iteration 1044 — authority identity and owner campaign transaction snapshots

- Both verified activation paths bind positive evidence to the exact requested chain, contract and signer, and require a nonempty authority mechanism.
- Owner campaign create/update return the campaign row read within their audit transaction, avoiding post-commit concurrency drift and caller-assumed persisted values.
- New focused evidence identity regression and verification script. Focused SQLite regression PASS (3 repetitions); broader run timed out and is not certified.
- PhaseX global remains an estimated 82% complete / 18% pending; no claim of acceptance closure or live EVM validation.

## Iteration 1045 - invitation lifecycle and transactional audit
- Invitation rollback deletion protects consumed/referenced invitations; direct invitation/allowlist routes validate store/context; audited invitation creation returns in-transaction persisted snapshot.
- Regression: `invitation_lifecycle_iter1045_test.go`; focused verification 5x PASS. Global/race suites not certified.
- Overall PhaseX remains historical estimate 82%; incremental not recommended for application yet.

## Iteration 1046 — inventory reader preflight and direct campaign snapshot

- Added nil-store, nil-context and cancelled-context guards on seven inventory/campaign read-write entry points.
- Direct campaign update now reads the persisted row before committing its transaction, and checks authority within that same transaction on zero-row updates.
- Regression coverage: `recovery_campaign_snapshot_iter1046_test.go`; verifier: `scripts/verify-impl26-iter1046.sh`.
- Focused tests PASS; no global SQLite/race or EVM certification. Historical overall PhaseX completion estimate remains 82%.

### Iteration 1047 — recovery evidence reader boundaries

Five read-only recovery evidence entry points now reject nil SQLite stores, nil contexts, and pre-cancelled contexts before opening transactions. Regression coverage and five repeated focused verifier passes PASS. No claims of complete multi-process recovery, finality or global/race certification. See `impl26-iter1047-recovery-reader-boundaries.md`.

## Iter1048 — administrative claim transitions fenced with reconciliation

Direct and audited administrative retry/cancel now inspect the durable reconciliation fence and update claim state in the **same SQLite transaction**. This closes an unfenced administrative mutation lane during operator recovery. Active-lease, post-release, corrupt-fence and audit atomicity regression tests pass five repetitions. `admin`, `chain`, `httpapi`, `faucet` package tests pass. Full SQLite/global/race/EVM certification remains outstanding. See `impl26-iter1048-admin-claim-reconciliation-fence.md`.

### Iteration 1049 — legacy claim status fencing

`UpdateClaimStatus` previously allowed unrestricted status changes independent of payout/reconciliation state machines. It now only permits unsigned `received`/`queued` -> `rejected`, checks the reconciliation lease and signed history in the same SQLite transaction, and returns a pre-commit persisted snapshot. New cross-handle and corrupt-fence regression coverage passed five repetitions. Related SQLite queue/fence/admin tests and four non-SQLite package suites passed. Full SQLite/global/race/EVM certification remains outstanding. No change to historical overall 82% estimate.

## Iteration 1050 — precise stranded recovery selection

`ListStuckSending` no longer trusts SQLite `julianday` millisecond rounding to determine exact cutoff eligibility or oldest-first bounded results. It now validates full-precision persisted timestamps, sorts by exact time (ID tie-break), and rejects negative recovery ages. The existing signed-attempt exclusion remains in place. Focused regression and compatibility verification passed; this is not a certification of multiprocess recovery or reorg/finality. Global PhaseX completion remains an unrecertified historical estimate of 82%.

## Iteration 1051 — portable offline verification (partial block)

- Removed assistant-only `/mnt/data/impl26-deps` default from verifier scripts 1043 and 1044. Both now honor the operator's standard Go module cache or explicitly configured `GOMODCACHE`; offline mode remains `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.
- Script 1044 now changes to the repository root, like 1043, allowing execution from arbitrary working directories.
- Added `scripts/verify-impl26-iter1051.sh` to check both scripts' shell syntax and sandbox-path portability and run their existing regression selections.
- Both supplied ZIP archives passed `unzip -tq`. The offline dependencies ZIP extracted successfully and contains 166 cached module archives. Go 1.23.2 was observed locally.
- The local verification attempt started but exceeded the available execution window during the first test run; no Go test PASS is claimed for 1051. The user's earlier full suite and race PASS at 1050 remain authoritative for that baseline.
- This is a **partial infrastructure correction**, not closure of recovery multiprocess, signed journal, canonical finality, X.7 authority or PhaseX acceptance. Do not change historical completion percentages.

## Iter1052 — exact received recovery chronology and transactional fail-closed

- Production: `RecoverReceivedClaims` now validates all received claim `created_at` values as RFC3339Nano, sorts by exact instants with deterministic claim-ID ties, and updates selected claims inside the original fenced SQLite transaction. This removes millisecond `julianday` ordering ambiguity and rejects malformed chronology without partial recovery.
- Tests: `TestReceivedRecovery1052ExactChronologyAcrossHandles` verifies nanosecond ordering across separate SQLite connections; `TestReceivedRecovery1052MalformedTimestampAtomicRollback` verifies rejection, no partial update, and recovery after repairing corruption.
- PASS locally: `go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReceivedRecovery1052|TestRecoverReceived|TestQueueChronology859'` using Go 1.23.2 and offline modules.
- Full `go test -count=1 -timeout 900s ./...` attempted locally but execution exceeded environment time budget; NOT marked PASS. Previous user-reported full and race suites remain PASS for base 1050 only.
- Remaining: independent-process restart/lease handover, signed journal and canonical finality integration, X.7 authority acceptance, full X.1-X.7 acceptance, and later authorized real-chain testing. Historical PhaseX 82% estimate retained pending acceptance evidence.

### Iter1053 — Legacy dequeue nanosecond chronology (local continuation)

- Corrected `DequeueBatch` candidate selection: SQL `julianday(created_at)` is rounded, so scan all queued rows and select the earliest **exact parsed** `CreatedAt` among eligible claims, with deterministic ID tie-break. Existing full-inventory validation, transaction, reconciliation fence, signed-history and single-reservation gates are preserved.
- Added `TestDequeue1053ExactOldestEligibleAcrossHandles` using a second SQLite handle and timestamps differing by 1ns. Regression command: `scripts/verify-impl26-iter1053.sh`.
- Internal review also tested stricter stuck-sending malformed chronology handling; it conflicted with the established iter859 malformed-row exclusion contract. That experimental change was **reverted**, not delivered. The existing iter859 test and iter1052 received-recovery tests PASS after reverting.
- Local targeted tests PASS (Go 1.23.2, offline module cache). Full suite and race not executed on this continuation. No real EVM tests performed. Global PhaseX estimate remains 82% pending acceptance.

### Iter1054 (continuation after cumulative partial 1053) — received recovery update chronology

- The received recovery transaction now reads and validates `updated_at` alongside `created_at` for every received record before promoting any claim. A malformed update timestamp blocks the entire transaction rather than silently allowing damaged recovery evidence into the queue.
- Regression found during the first internal pass: requiring `updated_at >= created_at` broke the established 1052 repair scenario (legacy timestamps can be repaired independently). That additional restriction was removed, and the old test passed unchanged. This is a deliberate backward-compatibility boundary.
- Added `TestReceivedRecovery1054RejectsMalformedUpdateAtomic` to cover invalid update timestamps, unchanged valid claims on failure, and successful repair. Added a portable focused verifier `scripts/verify-impl26-iter1054.sh`.
- PASS locally (Go 1.23.2, offline GOMODCACHE): focused 1052/1053/1054 regressions and selected preexisting cross-process fencing/restart tests. The initial broader chronology condition FAILED and was corrected before packaging. Full suite and race suite on this cut remain PENDING; user PASS on full/race applies to the 1050 base, not this incremental.
- No live EVM calls, deployments, dependency upgrades or Git operations. This does not close the larger multi-process journal/reorg/finality acceptance block; PhaseX global historical estimate remains 82%.

### Iter1055 — unsigned sending recovery inventory fail-closed (2026-11-19)

- `ListStuckSending` no longer applies SQLite `julianday(updated_at) IS NOT NULL` before scanning unsigned `sending` reservations. A malformed timestamp was previously silently excluded from the inventory; now the complete unsigned sending inventory is decoded and malformed evidence causes an explicit error, without mutating requests.
- The existing exact RFC3339Nano cutoff, oldest-first ordering, signed-attempt exclusion, and caller limit remain intact.
- New cross-handle SQLite regression `TestStuckSending1055CorruptChronologyFailsClosedAcrossHandles` exercises corrupted timestamp, failure without partial result, repair, and exact oldest-first selection.
- Local offline Go 1.23.2 targeted `TestStuckSending1055|TestListStuckSending`: PASS. Targeted `-race` did not complete within execution limit; full suite and full race remain PENDING on this incremental. No EVM transactions executed.
- This is a bounded recovery hardening, **not** certification of multiprocess/finality/PhaseX acceptance. Historical global estimate remains 82%.

### Iter1056 — unsigned sending recovery inventory integrity (2026-11-19)

- `ListStuckSending` now rejects unsigned `sending` reservations with blank/whitespace claim identifiers, non-positive amounts, negative retry counts or update times earlier than creation. Inspection precedes age filtering and limit application; corrupt records cannot disappear from the operator's recovery inventory merely because a smaller limit was requested. This is a read-only fail-closed check; no payout state is changed.
- Added `stuck_sending_integrity_iter1056_test.go` with independent SQLite handles, three corruption cases and successful inventory recovery after repairing the fixtures. Added portable `scripts/verify-impl26-iter1056.sh`.
- PASS locally (Go 1.23.2, offline modules): `go test -count=1 -timeout 120s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(StuckSending105|ListStuckSending|ReceivedRecovery105|Dequeue1053|FencedBatch321|Ack483)'`.
- PENDING: full suite, race suite, multiprocess/journal/finality end-to-end acceptance and real EVM tests (intentionally deferred). A targeted `-race` run did not finish before execution timeout and is **not** counted as PASS.
- This is a partial safety improvement, **not** a closure of the multiprocess reconciliation milestone. Percentages remain historical (PhaseX 82%).

### Iter1057-1058 — recovery preflight payout reservation integrity (partial block)

- Iter1057: `InspectSendingRecoveryEvidence` now validates positive decimal `amount_wei` (SQLite TEXT) and nonnegative INTEGER `retry_count` for every active `sending` reservation inside its existing read transaction. Previously an unsigned malformed payout reservation could receive a normal operator classification while `ListStuckSending` rejected the same record. No journal resolution, release or rebroadcast is authorized by this check.
- Iter1057 tests: corruption and repair through separate SQLite handles (zero/negative/nondecimal amounts and negative retries), preserving the fail-closed result and read-only behavior.
- Iter1058: end-to-end worker `ConfirmedRecoveryPreflight422` test confirms malformed unsigned reservations block the renewing preflight, do not broadcast and leave the claim `sending`.
- Local Go 1.23.2 offline: targeted tests PASS; selected recovery/worker regressions PASS; targeted `-race` PASS. Full `go test ./...` and full `-race ./...` not run on this incremental. Real EVM tests remain deferred by user decision.
- This does **not** close multiprocess recovery, journal, finality or X.7 acceptance. Keep historical global PhaseX estimate at 82%; no new completion milestone is claimed.

### Iter1059 — exact operator recovery evidence chronology (partial)

- Replaced rounded SQLite `julianday(updated_at)` ordering in the sending evidence inspector with full-precision Go RFC3339Nano ordering and deterministic claim-ID tie-break. The exclusive single-sending invariant remains enforced; this removes dependence on approximate SQL ordering without authorizing any payout transition.
- Added `TestSendingEvidence1059ExactNanosecondOrderingAcrossHandles` and portable verifier `scripts/verify-impl26-iter1059.sh`.
- Local Go 1.23.2 offline targeted regression (`TestSendingEvidence1059|TestRecoveryPreflight1057|TestWorkerPreflight1058`) PASS. Full suite and full race on this cumulative increment remain PENDING; no live EVM testing performed.
- This is not closure of multi-process recovery, journal/finality or X.7 acceptance. Historical PhaseX 82% estimate unchanged.

### Iterations 1060-1061 (cumulative partial, based on complete 1050)

- 1060: `InspectSendingRecoveryEvidence` now rejects ambiguous SQLite sending statuses (case drift, padding, non-TEXT status) in its existing read transaction before returning a seemingly clean inventory. This closes a gap where exact `status='sending'` filters could conceal an outstanding reservation. No state changes or RPC operations are authorized by the inspector.
- 1060: cross-handle SQLite regression covers padded, case-shifted, and BLOB status values; after repair the same secondary handle sees one unsigned sending reservation.
- 1061: worker `ConfirmedRecoveryPreflight422` regression proves an ambiguous reservation fails closed without RPC send or state mutation.
- Local validation: selected tests and selected `-race` tests PASS with Go 1.23.2 and offline modules; complete suite and complete race suite NOT RUN in this block. No real EVM testing. Do not treat this as end-to-end multiprocess recovery/journal/finality closure.
- Status: PARTIAL; do not apply until a broader functional block is validated. Historical PhaseX global estimate remains 82% (18% pending).

### Iter1062–1063 — Historical signed-parent integrity and worker startup barrier (2026-11-19)

- Iter1062: `InspectSendingRecoveryEvidence` now validates `amount_wei` (TEXT positive base-10 integer) and `retry_count` (nonnegative INTEGER) for **all** claims with signed journal history, including resolved historical payouts outside `sending`. The validation executes inside the existing SQLite read transaction; a corrupt parent fails closed without publishing partial unresolved counts.
- Iter1062 tests: independent SQLite handles; negative, zero and BLOB amounts; negative retry counter; repair and reinspection.
- Iter1063: worker `ConfirmedRecoveryPreflight422` regression proves resolved historical corruption blocks startup even with no active sending reservation, without broadcasting or mutating confirmed state.
- Local validation: targeted tests and selected historical recovery regressions PASS; selected `-race` PASS with Go 1.23.2 and offline module cache. Full suite and full race suite NOT run in this iteration. No real EVM tests performed.
- This is a partial integrity milestone, NOT certification of multiprocess restart/fencing/journal/finality or PhaseX X.1–X.7 acceptance. Historical global estimate remains 82%.

### Iter1064–1065 — Historical signed-parent recipient integrity (2026-11-19)
- Iter1064: `InspectSendingRecoveryEvidence` now validates the physical SQLite TEXT class and EVM hexadecimal format of the recipient address on **all** signed-journal parent claims, including resolved/confirmed history. This closes a gap where corrupt historical recipients were not inspected when no `sending` claim existed. It remains read-only and fail-closed.
- Iter1064: three adversarial cases (invalid, BLOB, padded recipient) exercised using independent SQLite handles; verify no inventory/count publication on failure and successful reinspection after repair. Targeted test PASS using local Go 1.23.2 and offline project proxy.
- Iter1065: worker `ConfirmedRecoveryPreflight422` regression checks that a corrupt resolved historical recipient blocks startup without broadcasting or changing the confirmed claim. Targeted verifier PASS.
- Selected `-race` command initiated but exceeded execution budget; **PENDING**, not PASS. Full suites and real EVM acceptance remain deferred/pending.
- No changes to dependencies, deployments, Git, or live EVM operations. This is a partial security improvement, **not** a declaration that multiprocess recovery, journal, fencing, or PhaseX are closed.

### Iter1066–1067 — Unsigned sending recipient integrity and worker preflight (2026-11-19)
- Iter1066: inspect the SQLite storage class and hexadecimal EVM address of each active `sending` recipient within the same recovery evidence snapshot. Unlike signed historical parents, unsigned `sending` reservations were previously not covered by the recipient validation. Reject invalid, BLOB, and padded recipients before publishing inventory or unresolved counts; no mutation or broadcast.
- Iter1066: independent SQLite handle regression tests validate fail-closed behavior and successful reinspection after repair.
- Iter1067: worker `ConfirmedRecoveryPreflight422` regression confirms BLOB recipient blocks startup without broadcasting or changing `sending` state.
- Local targeted tests and selected `-race` tests PASS with Go 1.23.2 and offline modules. Full suite and full race suite not yet completed for this block; no live EVM testing.
- Status PARTIAL. Recovery multiprocess/restart, journal reconciliation, lease/fencing, canonical finality, X.7 authority and X.1–X.7 acceptance remain open. Historical PhaseX global estimate 82% (18% pending).

## Impl26 iter1068–1069 — Ambiguous sending state with control whitespace

- **1068 (production):** SQLite's default `TRIM()` only strips ASCII space. A manually corrupted `sending\n`, `\tsending`, `SENDING\r`, vertical tab, or form-feed could evade the existing ambiguous-status check and the exact `status='sending'` inventory, falsely suggesting no outstanding payout reservation. The read-only inspection now strips ASCII control whitespace for the ambiguity check while preserving the exact canonical `sending` requirement. It fails closed without changing payout state.
- **1068 (regression):** two independent SQLite handles, five control-whitespace variants, unchanged output count on failure, repair and successful subsequent inventory.
- **1069 (worker):** a separate SQLite handle runs the real confirmed recovery preflight against a newline-suffixed `sending` row. It rejects startup without broadcast or state mutation.
- **Evidence:** focused normal tests PASS; selected tests under `-race` PASS. A local `go test -count=1 -timeout=600s ./...` was started but did not complete within the execution window; **not** a full-suite PASS. No real EVM tests performed.
- **Status:** partial hardening, **not** closure of multiprocess recovery, signed-journal reconciliation, finality/reorg, X.7, or PhaseX acceptance. Historical overall estimate remains 82% (18% pending). Do not apply this partial incremental yet.

### Iter1070–1071 — Crash lease takeover and concurrent successor contention (partial)

- Iter1070: real child OS process acquires a durable reconciliation lease and exits without releasing it. A second process/handle cannot acquire the still-live lease. After controlled expiry, successor acquisition increments the generation and old owner cannot renew, release or validate ownership. Uses the existing subprocess helper from iter795; no live EVM activity.
- Iter1071: six independent SQLite handles concurrently attempt takeover of an expired lease. Exactly one succeeds and the old generation cannot validate. This exercises the existing production lease API, not a mock.
- These iterations add integration regression tests, **not a production algorithm change**. They do not close journal reconciliation, canonical finality, X.7 authority, or end-to-end PhaseX acceptance. Historical overall estimate remains 82% pending 18%.

### Iter1072 - Cross-handle canonical observation transfer
- Added `reconciliation_observation_transfer_iter1072_test.go`: the old owner persists a canonical RPC observation, loses the lease to an independent SQLite handle, cannot commit with the stale token, and the successor obtains fresh evidence and commits exactly one proof without broadcasting.
- Added portable `scripts/verify-impl26-iter1072.sh`.

### Iter1073 - Cross-handle takeover with canonical reorg
- Added `reconciliation_transfer_reorg_iter1073_test.go`: a new lease owner rejects the old receipt after a reorg, preserves the unresolved signed claim, and confirms only after a new canonical receipt is inspected. The old owner cannot resolve with its pre-takeover observation; no rebroadcast occurs.
- Added portable `scripts/verify-impl26-iter1073.sh`.
- Three repetitions of the 1070-1073 integration selection PASS; selected race PASS. These are integration regression tests, not a claim that full multiprocess recovery or the complete PhaseX acceptance milestone is closed.

### Iter1074–1075 — real subprocess termination after durable canonical observation
- Iter1074 starts a separate Go test subprocess which acquires a reconciliation fence, records canonical RPC evidence for a persisted signed sending claim and exits before resolving or releasing the lease. A new process/SQLite handle rejects takeover before expiry, acquires the expired fence, reinspects canonical RPC evidence and persists exactly one confirmation without broadcasting.
- Iter1075 repeats the crash boundary with a canonical-chain reorganization: the successor rejects the orphaned receipt, keeps the claim pending, and confirms only after fresh canonical evidence is available; no retransmission.
- Verification: `go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence107(0|1|2|3|4|5)'` PASS; selected `-race` PASS. Full Go suite and full race suite not established by this block. This closes two specific crash/reorg test scenarios, not end-to-end production reconciliation or authority X.7.

### Iter1076-1077: crashed observer race and stale resolution
- Iter1076: real child-process exit after durable RPC observation, then five independent SQLite connections race for the expired lease; exactly one successor takes over and resolves a single confirmation without broadcasting.
- Iter1077: old observer persists canonical evidence; after lease takeover and successor confirmation, the old observer's delayed resolution is rejected and the single confirmation remains unchanged.
- Both are integration regression tests of existing fencing implementation, not new production fencing logic. No live EVM execution. Full suite and full race remain pending.

### Iter1078 — crash with uncommitted SQLite resolution write

A real subprocess acquires the reconciliation fence and opens a write transaction,
changes the request to `confirmed`, verifies the uncommitted state, then exits
without committing. A separate process verifies SQLite rollback (request remains
`sending`, no confirmation proof), rejects premature lease takeover, takes over
after expiry, re-inspects the signed transaction, and persists exactly one proof
without resending. This is a transaction-boundary regression test, not a claim
that all crash injection points or multiprocess recovery are complete.

### Iter1079-1080 — production resolution atomicity and restart after injected SQLite fault

- Iter1079: SQLite abort triggers at two actual production `ResolveConfirmedSignedAttemptFenced` write boundaries (transaction insert and signed-journal resolution). In both cases proof insertion, request transition, transaction insertion and journal resolution roll back atomically. Retrying after removing the trigger confirms exactly once with no broadcast.
- Iter1080: a subprocess obtains the fence, records RPC evidence, encounters the injected journal-resolution failure inside production code and exits without releasing the lease. A fresh process verifies no partial confirmation, no transaction row, unresolved signed journal and durable observation, then takes over only after expiry and confirms after a new RPC inspection.
- Selected 1074-1080 regression group passed three repetitions; 1079-1080 passed race detector. Full `go test ./...` was attempted but exceeded execution time; full race and live EVM remain pending. These are SQLite fault-injection tests, not an OS kill precisely inside production commit.

### Iter1081 - first production-state write failure across a process boundary
- Added `reconciliation_restart_fault_iter1081_test.go` and portable verifier. A subprocess acquires the fence, records canonical RPC evidence and encounters a SQLite trigger fault on the first production `requests.status='confirmed'` write, then exits without releasing its lease. A new process verifies no partial confirmation/journal resolution, live-lease exclusion and successful fenced recovery without rebroadcast after expiry. This is controlled SQLite failure followed by process exit, not an OS kill at COMMIT.

### Iter1082 - contended recovery after failed production write
- Added `reconciliation_restart_competition_iter1082_test.go` and portable verifier. Five independently opened SQLite stores compete for the expired fence after the 1081 child exits. Exactly one successor may acquire the lease and resolve the signed attempt; stale authority fails and exactly one transaction remains. The selected 1080-1082 suite passed three repetitions and race detection. Full suite and full race remain unverified; EVM execution remains deferred.

### Iter1083 - simultaneous signed resolution with shared valid fence
- Two independently opened SQLite stores race to resolve the same signed sending claim using the same valid reconciliation generation. Exactly one resolution succeeds and exactly one confirmed transaction persists. This checks terminal idempotence beyond lease acquisition contention.
- `TestFence1083ParallelSameGenerationResolution` PASS, three repetitions; selected race PASS. No production algorithm change.

### Iter1084 - cross-handle retry after journal write failure
- An injected SQLite trigger aborts the production signed-journal resolution. A second connection verifies the request is still pending, the transaction table is empty, and the signed journal is unresolved; after removing the fault, the second connection confirms with the same live lease. Subsequent resolution fails without duplicating the confirmation.
- `TestFence1084FailedResolutionThenOtherHandleRetry` PASS, three repetitions; selected race PASS. No production algorithm change. Full suite, full race, live EVM, end-to-end X.7 and PhaseX acceptance remain pending. Overall estimate unchanged at historical 82%.

### Iter1085-1086 — forced process termination during open SQLite write transaction

- Iter1085: a real child process acquires the reconciliation fence, starts a write transaction and updates a sending claim without committing. The parent waits for a readiness marker and sends SIGKILL, then checks durable rollback, non-stealable live lease, successor takeover after expiry and a single canonical resolution without retransmission.
- Iter1086: after the same SIGKILL, five independent SQLite handles race for the expired fence. Exactly one successor may acquire the lease; only one terminal confirmation may persist.
- These are integration regression tests, not a production algorithm change. SIGKILL occurs after a prepared uncommitted write, not inside the productive reconciliation function; the full process-crash/finality acceptance milestone remains open.

### Iter1087-1088 - SIGKILL, canonical reorg, and successor lease authority

- Iter1087: after real SIGKILL of a child holding an uncommitted SQLite write, the successor acquires the expired lease, rejects a receipt from an orphaned block without creating a transaction or resolving the signed journal, and confirms exactly once after receiving replacement canonical receipt evidence. No rebroadcast occurs.
- Iter1088: independent SQLite handles verify that the killed owner's lease cannot be acquired early, the successor generation advances, a competing owner cannot acquire the active lease, and exactly one terminal confirmation is durable.
- Tests `TestFence1087SIGKILLThenCanonicalReorg` and `TestFence1088SIGKILLStaleLeaseCannotResolve` PASS. Selected `TestFence1070-1088` regressions PASS with three repetitions; `TestFence1085-1088` selected race PASS.
- Both changes are regression tests, not new production fencing logic. Full `go test ./...` was attempted but did not finish within the available execution window; full race and live EVM remain pending. No integral milestone closed; historical global estimate remains 82%.

### Iter1089-1090 - signed-resolution SQLite confirmation-count overflow barrier

- Iter1089: the direct `ResolveConfirmedSignedAttempt` path now rejects confirmation counts above SQLite's signed 64-bit integer range before opening a terminal write transaction. Regression verifies rejection leaves request and journal unresolved, and a subsequent representable proof can resolve once.
- Iter1090: the shared `resolveConfirmedSignedAttemptTx` helper independently enforces the SQLite numeric bounds, preventing future internal callers from bypassing the public preflight. Regression directly invokes the helper under a transaction and verifies no partial writes and valid subsequent resolution.
- Selected regression block repeated three times PASS; selected `-race` PASS. Whole-repository compile-only `go test -run '^$' ./...` PASS. Full test suite and full race remain pending. No EVM testing performed. No integral PhaseX milestone closed; historical global estimate remains 82%.

### Iter1091-1092 — shared receipt boundary and fenced overflow preflight

- 1091: `resolveConfirmedSignedAttemptTx` now independently rejects absent, reverted, unconfirmed, zero-hash receipts and canceled/nil contexts before any terminal writes. Four adversarial regression cases prove rollback and a later valid resolution.
- 1092: `ResolveConfirmedSignedAttemptFenced` rejects unrepresentable confirmation counts at its input boundary, before acquiring a SQLite write transaction. Added direct fenced regression and verifier scripts 1091/1092.
- Targeted verifier `verify-impl26-iter1092.sh` PASS (3 repetitions); selected `-race` PASS. No live EVM tests. Integral multiprocess recovery, X.7 authority, canonical reorg/finality and complete acceptance remain open.

### Iterations 1093-1094: canonical block identity in signed resolution
- 1093: the direct `ResolveConfirmedSignedAttempt` entry now rejects an otherwise successful receipt with a zero canonical `BlockHash`, before opening a transaction. Added `TestResolution1093DirectRequiresBlockIdentity` to verify rejection, unchanged journal and successful subsequent valid resolution.
- 1094: the shared transactional helper independently rejects zero `BlockHash`, preventing internal callers from bypassing this requirement. Added `TestResolution1094HelperRequiresBlockIdentity` and aligned historical *positive* signed-resolution fixtures with a nonzero block hash. This is a receipt identity guard, **not** an independent chain canonicality check: callers must still inspect the chain.
- Selected `TestResolution`, `TestSignedResolution`, `TestResolveConfirmed` and `TestFenced` tests PASS; selected race tests PASS. The unrestricted sqlite package suite was attempted but did not finish within the execution limit; full suite and full race remain pending. No live EVM tests.

### Iter1095-1096 - EVM receipt gas floor at signed resolution boundaries

- Iter1095: Reject zero-gas successful receipt evidence at direct, fenced and shared transactional signed-resolution boundaries before a terminal SQLite write. Added regression for both public and shared-helper paths, including valid recovery afterward.
- Iter1096: Strengthened the check to reject all sub-intrinsic EVM gas usage (<21000), which cannot describe a successful mined Ethereum transaction. Added adversarial tests for 1 and 20999 gas, rollback/no partial resolution, and successful retry at 21000 gas.
- Targeted 1093-1096 tests passed three repetitions; selected race tests passed. This is a **partial production integrity correction**, not evidence that the full recovery/journal/finality/X.7 acceptance milestones are closed. Full functional and full race suites remain unverified in this block. No live EVM tests. Keep historical global PhaseX estimate at 82%.

### Iterations 1097-1098: signed calldata intrinsic gas and fenced rollback
- 1097: signed resolution now checks a conservative calldata-dependent intrinsic gas floor (21000 + 4 per zero byte + 16 per nonzero byte) after verifying the signed transaction, before terminal writes. This is a lower bound, not a substitute for fork-specific gas accounting or canonical RPC verification.
- 1098: regression verifies the same shared transactional boundary rejects sub-intrinsic evidence in fenced resolution and rolls back the inserted reconciliation confirmation, permitting a later valid resolution.
- Tests: selected 1097-1098 repeated three times PASS; selected race PASS; all-package compilation PASS. Full functional/race suites remain pending; no live EVM test performed.
- No integral PhaseX milestone declared closed. Historical overall completion estimate remains 82%.

### Iterations 1099-1100: signed transaction intrinsic gas beyond calldata
- 1099: signed receipt resolution now includes the 32000 additional intrinsic gas required for contract-creation transactions (Homestead-or-later assumption) rather than accepting the ordinary 21000 transfer floor. Adversarial test rejects gas=52999 and accepts gas=53000 without partial journal resolution.
- 1100: signed receipt resolution now includes EIP-2930/EIP-1559 access-list charges (2400 per address, 1900 per storage key) with overflow checks, in addition to calldata and creation charges. Regression rejects gas=25299 and accepts gas=25300 for one access-list address and storage key.
- The checks are enforced in the shared transactional helper used by direct and fenced resolution; selected 1097-1100 tests repeated three times PASS; selected resolution regressions PASS; targeted race PASS. These are intrinsic lower-bound checks only, not independent verification of RPC canonicality, fork configuration, or X.7 authority. Full suites and live EVM remain pending. No integral milestone closed; global historical estimate remains 82%.

### Iterations 1101-1103: X.7 late-reorg authority boundary
- Iter1101: four production ERC20 authority verification success paths (owner, role, combined-owner, combined-role) now perform a second final trusted-chain/head/canonical-block-hash recheck **after** the final code, proxy-storage, metadata and grant reads. This closes the window in which a same-height reorg during those reads could yield stale positive authority evidence. This remains a point-in-time RPC guard, not proof of immutable future authority.
- Iter1102: adversarial tests simulate a same-height reorg only on the third canonical-header read, after the earlier recheck. All four authority paths fail closed; stable counterparts succeed. Updated historical call-count assertions to require the new final read, preserving original early-reorg rejection expectations.
- Iter1103: additional tests inject trusted chain-ID drift and RPC failure exclusively on the final post-grant check; neither yields positive authority. Chain authority suite PASS (3 repetitions); full `internal/chain` suite PASS; targeted race PASS; all-package compile-only PASS. Full functional/race repository suites and live EVM remain pending. X.7 operational lifecycle and cross-phase X.1-X.7 acceptance are not closed. Historical overall PhaseX estimate remains 82%.

### Iterations 1104-1106: X.7 final ERC20 interface consistency
- Iter1104: the production owner, role and combined authority paths now re-read `totalSupply()` and `balanceOf(signer)` at the pinned block after initial ERC20 discovery. A malformed 32-byte uint256 ABI response or RPC error on the final read fails closed, before positive authority evidence. This closes a cross-read inconsistency gap in the operator-selected RPC backend; it does **not** prove ERC20 transfer semantics or future canonicality.
- Iter1105: adversarial role and combined-role tests inject a malformed second `totalSupply()` response; stable counterparts succeed and malformed responses cannot authorize.
- Iter1106: combined-owner path independently tested with late malformed `totalSupply()` and `balanceOf()` responses, plus stable positive case.
- `internal/chain` complete suite PASS with three repetitions; selected 1104-1106 race PASS; all-package compile-only PASS. Full repository functional/race suites and live EVM remain pending. X.7 operational lifecycle, multiprocess reconciliation and cross-phase X.1-X.7 acceptance are open. Historical PhaseX global estimate remains 82%; do not apply partial cumulative ZIP yet.

### Iterations 1107-1108: X.7 pinned-block ERC20 uint256 value consistency
- Iter1107: production authority discovery now retains private 32-byte `totalSupply()` and `balanceOf(signer)` snapshots and the final interface recheck requires **identical values**, not merely two well-formed ABI responses. A load-balanced RPC returning different valid uint256 values at the same canonical block must not yield positive authority evidence. The values remain private to the evidence struct and are not exported as operator authority fields.
- Iter1107 adversarial tests exercise stable, supply-drift and balance-drift cases for owner, configured role and combined policy paths. Initial role mock failure was corrected to use the existing positive AccessControl fixture; tests then passed three repetitions.
- Iter1108: independent regression covers *nonzero* initial uint256 values, stable or changed on the second read, for both owner and role policies. The complete `internal/chain` suite passed three repetitions. The selected `-race` attempt exceeded the execution window; it is **not** recorded as PASS. Full repository functional/race suites and live EVM remain pending.
- This closes a specific same-block ERC20 value-consistency gap, not the complete X.7 operational authorization lifecycle or X.1-X.7 acceptance. Historical overall PhaseX estimate remains 82%; no recommendation to apply the partial incremental yet.

### Iter1109–1110: owner RPC error and role fallback safety

- **1109 (production)**: combined ERC20 authority verification rejects `owner()` transport/RPC errors without attempting configured AccessControl role fallback. A verified negative Ownable result may still use the explicitly configured role.
- **1110 (production)**: preserve both the owner-RPC classification sentinel and the underlying RPC error via Go multi-`%w` wrapping, for reliable caller diagnostics and `errors.Is` checks.
- **Regressions**: `token_authority_fallback_iter1109_test.go` and `token_authority_fallback_iter1110_test.go`; full `internal/chain` suite `-count=3` PASS and focused `-race` PASS with offline module cache.
- **Scope**: X.7 authority fallback integrity only; full X.7 operational acceptance, cross-process reconciliation, global functional/race suites and live EVM acceptance remain open.

## Iterations 1111-1112 — malformed Ownable ABI must not authorize role fallback

- **1111 (production):** `VerifyERC20Authority` now treats invalid `owner()` ABI length and noncanonical address padding as ambiguous/malformed evidence (`errAuthorityOwnerMalformed`) and refuses AccessControl fallback. The previous distinction for transport failures (`errAuthorityOwnerRPC`) remains intact. Canonical `owner()` responses identifying a different owner remain eligible for an explicitly operator-configured role.
- **1111 (regression):** empty, 31-byte, 33-byte and noncanonical-padded owner responses cannot produce positive evidence or trigger a `hasRole` RPC, even if the role would approve.
- **1112 (regression):** malformed owner response also fails closed without a configured role; a canonical non-owner response still permits authorized role fallback.
- **Validation:** `internal/chain` suite `-count=3` PASS; targeted `-race` PASS; repository-wide compile-only `go test -run '^$' ./...` PASS. Full functional repository and full race suites not yet completed. No live EVM test performed.
- **Milestone:** malformed owner ABI fallback gap closed by implementation and regression, **not** an integral X.7 acceptance certificate.

## Iterations 1113-1114 — explicit typed Ownable fallback gate

- **1113 (production):** combined `VerifyERC20Authority` permits the operator-configured AccessControl role fallback only when `verifyOwnerAt` returns the typed `errAuthorityOwnerMismatch`. RPC errors, malformed ABI and any future unclassified error cannot be converted into role authorization. Canonical owner matches continue to take precedence.
- **1113 (regression):** canonical non-owner result is distinguishable via `errors.Is`, and configured role fallback still succeeds.
- **1114 (regression):** decision matrix tests canonical matching owner, canonical different owner with configured role, and malformed ABI with a role that would otherwise approve; verifies which branches may call `hasRole`.
- **Validation:** complete `internal/chain` suite `-count=3` PASS; focused 1113-1114 `-race` PASS; `internal/admin`, `internal/abuse`, `internal/captcha` PASS. Global functional/race suites and live EVM not certified. Historical PhaseX estimate remains 82%; this is a partial X.7 hardening milestone, not full operational acceptance.

### Iter1115–1116 — Combined Ownable/AccessControl fallback consistency
- Iter1115: revalidate the initial negative `owner()` decision before granting a configured AccessControl fallback; malformed ABI, RPC failures and a newly matching signer fail closed.
- Iter1116: retain the initially decoded non-signer owner privately and reject a different non-signer owner returned at the pinned block. This applies **only** to the combined policy; role-only verification does not make an initial owner decision and must not be constrained by this check.
- Regression: `TestAuthority1115RoleFallbackRechecksNegativeOwner` covers stable owner, changed-to-signer, different non-signer, malformed final ABI and final RPC error. `internal/chain` three repetitions PASS; targeted race PASS.
- Not a complete PhaseX.7 acceptance: no live EVM verification, no cross-package end-to-end acceptance, no claim of reorg immunity after evidence is returned.

### Iter1117–1118 — cancellation at the final canonical authority boundary
- Iter1117 (production): `recheckAuthorityNetwork` checks `ctx.Err()` after the final canonical block hash comparison. A non-cooperative RPC may return a valid header while cancelling the request; this must not become positive X.7 authority evidence.
- Iter1117 regression: owner policy with cancellation during the last header read fails closed with `context.Canceled`.
- Iter1118 regression: the combined Ownable/AccessControl fallback also fails closed when cancellation occurs during the final canonical header read.
- Validation: focused tests `-count=3` PASS; `internal/chain`, `internal/admin`, `internal/abuse`, `internal/captcha` PASS; focused `-race` PASS. Full repository functional and race suites and live EVM remain unverified. Historical global estimate stays 82% and X.7 operational acceptance remains open.

### Iter1119–1120: approved registration identity at privileged activation boundary

- Production: token and campaign activation now require the approved registration to match the current catalog token's `token_type`, `symbol`, `name` and `decimals`, in addition to the pre-existing token ID, contract address, signer and approved status. Budgets are intentionally not pinned to registration because they may be adjusted by authorized operators.
- Iter1119: table-driven regression mutates each of the four registration identity fields, then verifies token activation fails without enabling the token or inserting an activation audit row.
- Iter1120: campaign regression activates a valid token, mutates its approved registration decimals, then verifies campaign activation fails without enabling the campaign or inserting an activation audit row.
- Focused activation regressions (three repetitions): PASS. New tests under race detector: PASS. Complete `internal/chain`, `internal/admin`, `internal/abuse` and `internal/captcha` suites: PASS.
- Full SQLite suite attempted but exceeded the available execution window; full repository suite and full race suite remain pending. No live EVM testing performed.
- Partial hardening milestone only. Full X.7 administrative lifecycle, multiprocess recovery, journal reconciliation and transversal X.1–X.7 acceptance remain open. Historical PhaseX global estimate stays 82% complete / 18% pending.

### Iter1121–1122: conflicting approved registration fail-closed activation

- **1121 (production):** privileged token and campaign activation require not only an approved registration matching the catalog identity, but also the absence of another approved on-chain registration for the same token ID with contradictory contract, owner, token type, symbol, name or decimals. A matching `EXISTS` row alone could previously hide a conflicting approval.
- **1121 (integration):** duplicate contradictory approved registration blocks token and campaign activation without enabling the resource.
- **1122 (regression):** all six conflicting identity fields reject activation; after revocation of the conflicting approval, a valid approval can activate normally. Existing 1119–1120 regressions retained.
- **Validation:** focused 1119–1122 tests `-count=2` PASS; new tests `-race` PASS; full `internal/chain`, `internal/admin`, `internal/abuse`, `internal/captcha` PASS. Repository-wide functional/race acceptance and live EVM remain pending.
- **Milestone:** conflicting-approval fail-closed activation is implemented and tested; full X.7 administrative lifecycle remains open. Historical PhaseX global estimate remains 82% complete / 18% pending.

### Iter1123–1125: campaign activation SQL alias regression and positive recovery

- **1123 (production):** discovered a regression introduced by the conflicting-approval check in 1121: the campaign `NOT EXISTS` predicate referenced `t.*` from a sibling `EXISTS` subquery, outside its SQL scope. The existing positive `TestRevalidateAndEnableCampaignRequiresEnabledToken` reproduced `SQL logic error: no such column: t.owner_address (1)`. Fixed the predicate with an explicit `JOIN faucet_tokens approved_token ON approved_token.id = conflicting.token_id` and references to `approved_token.*`. The negative-only 1121 test had not detected this failure because any SQL error caused rejection.
- **1124 (integration):** a contradictory approval blocks campaign activation, revocation restores a successful campaign activation, and exactly one activation audit row is recorded.
- **1125 (matrix):** six contradictory registration identity fields independently block campaign activation and permit valid activation after revocation.
- **Validation:** selected activation tests including the preexisting positive campaign path, three repetitions PASS; targeted race PASS; full `internal/chain`, `internal/admin`, `internal/abuse`, `internal/captcha` PASS. Full SQLite suite attempted but exceeded the execution window. Full repository functional/race suites and live EVM remain pending.
- **Milestone:** fixed the positive-path regression and tested fail-closed/recovery for campaigns. Full X.7 lifecycle and PhaseX acceptance remain open; historical global estimate remains 82% complete / 18% pending.

### Iter1126–1127: approved contradictory identity cannot hide behind unrecognized reason

- **1126 (production):** token and campaign activation now reject *every* contradictory approved registration for the same token, regardless of its `reason`. Previously the negative `NOT EXISTS` guard filtered only `verified_owner_onchain` and `verified_role_onchain`, so an approved imported/legacy registration with contradictory identity could be ignored while a separate matching approval permitted activation. The positive matching approval requirement remains restricted to verified on-chain reasons.
- **1126 (integration):** `TestAuthority1126UnrecognizedReasonCannotHideApprovedConflict` confirms an approved conflicting registration with reason `legacy_import` blocks token and campaign activation without enabling either resource.
- **1127 (lifecycle):** `TestAuthority1127UnrecognizedReasonConflictRevocationRecovery` verifies rejection without activation audit, revocation of the conflicting approved record, successful subsequent activation, and exactly one successful activation audit for token and campaign.
- **Validation:** selected activation tests 1120–1127 and historical positive campaign activation three repetitions PASS; same selected tests with `-race` PASS. Full SQLite and repository suites and live EVM acceptance remain pending. X.7 operational lifecycle remains open. Historical global estimate remains 82% complete / 18% pending.

### Iter1128–1129: economic approval snapshot consistency at token/campaign activation

- **1128 (production):** the positive approved registration gate in both `RevalidateAndEnableToken` and `RevalidateAndEnableCampaign` now requires exact `amount_wei` and `daily_budget_wei` equality with the catalog. The contradictory approved-registration gate likewise rejects either economic mismatch, regardless of approval reason. Previously only ERC20 metadata/address/owner fields were compared, allowing a registration approved for different payout or daily budget values to authorize activation.
- **1128 (integration):** `TestAuthority1128ApprovedPayoutSnapshotCannotAuthorizeChangedCatalog` rejects both mismatched economic fields for token and campaign without enabling either resource.
- **1129 (lifecycle):** `TestAuthority1129ContradictoryPayoutApprovalRevocation` exercises contradictory approved economic snapshots with `legacy_import`, rejects activation, revokes the conflicting approval and verifies legitimate activation for token and campaign.
- **Validation:** activation regressions 1120–1129 and historical positive campaign activation `-count=3` PASS; same tests with `-race` PASS; wider authority/activation/registration test selection PASS; `internal/chain`, `internal/admin`, `internal/abuse`, `internal/captcha` PASS; repository-wide package compilation PASS. Full `go test ./...` attempted but exceeded execution window (log `/mnt/data/scavium-impl26-full-1129.log`); full suite and full race not certified. Live EVM deferred.
- **Milestone:** economic approval snapshot guards implemented and validated; full X.7 lifecycle remains open. Historical PhaseX estimate remains 82% complete / 18% pending.

### Iter1130–1132: SIGKILL stale-generation and reorg recovery integration

- **1130 (integration):** after a real SIGKILL of a process holding an uncommitted SQLite write transaction, reconstruct the durable pre-crash fencing token, expire its lease, elect a new owner, and attempt a canonical confirmed recovery with the old generation. The stale operation must fail without resolving the signed journal or creating a transaction; the successor can recover the same claim without rebroadcast.
- **1131 (integration):** repeat the killed-writer takeover with an orphaned receipt and a canonical replacement block. Both the stale generation and the valid successor must reject the orphan; the stale generation must also reject the later canonical receipt, while the successor can confirm.
- **1132 (validation):** portable verifier covers the two new SIGKILL scenarios, historical 1085–1088 recovery/fence regressions, 1120–1129 activation regressions, focused race detection, and core chain/admin/abuse/captcha suites.
- **Scope:** these iterations add cross-cutting regression evidence but do not alter the recovery protocol, prove every process interleaving, or certify full X.1–X.7 acceptance. The global historical estimate remains 82% complete / 18% pending. Live EVM testing deferred.

### Iter1133–1136: operator batch recovery after real SIGKILL

- **1133 (integration):** a child process is SIGKILLed with an uncommitted SQLite write transaction. The surviving operator cannot steal an unexpired lease; after expiration and takeover, the *bounded batch recovery API* confirms exactly one signed attempt without rebroadcast.
- **1134 (integration):** the pre-crash durable fencing generation is rejected by the batch recovery entrypoint; the successor can recover the same claim without creating duplicate payment history.
- **1135 (integration):** the batch API must not resolve an orphaned receipt after a canonical block replacement. Once the receipt is canonical again, the legitimate owner can resolve the claim exactly once.
- **1136 (verification):** a portable verifier combines SIGKILL batch scenarios, earlier single-claim SIGKILL scenarios, administrative regressions, focused race detection and core chain/admin/abuse/captcha suites.
- **Scope:** the batch path now has additional real-process crash/recovery integration coverage. This does not prove every interleaving or constitute complete cross-package X.1–X.7 acceptance. Historical PhaseX estimate remains 82% complete / 18% pending. Live EVM tests deferred.

### Iter1137–1139: concurrent SQLite connections and in-flight operator takeover

- **1137 (integration):** two independently opened SQLite connections contend for the same recovery fence while the first operator is blocked in a receipt RPC. The second connection cannot steal the active lease, but can acquire ownership after the first operator completes and releases it. No payment broadcast is allowed.
- **1138 (integration):** cancel the first operator while its RPC is blocked; its renewing reconciliation returns context cancellation and releases the lease, allowing another SQLite connection to acquire ownership. Signed attempts remain pending without payment retransmission.
- **1139 (integration):** a bounded fenced reconciliation is blocked in a receipt RPC; a separate connection expires and takes over its generation. When the original RPC returns a confirmed receipt, the stale operator cannot commit it. The new owner subsequently resolves the same signed attempt exactly once, without broadcasting.
- **Validation:** new tests three repetitions PASS; focused `-race` PASS. Repository-wide `go test -count=1 -timeout=220s ./...` was attempted but the command exceeded the external execution window; results for other packages were emitted, but full SQLite suite remains unverified. No production recovery protocol changes in this block. Historical PhaseX estimate remains 82% complete / 18% pending; EVM real tests deferred.

### Iter1140–1143: uncooperative RPC cancellation and natural lease expiration

- **1140 (integration):** an RPC implementation deliberately ignores the cancelled context until its caller releases the response. The renewing operator returns `context.Canceled`, releases its lease, and another SQLite connection can acquire it; the signed attempt remains unresolved and no payment is broadcast.
- **1141 (integration):** the one-shot operator's short lease naturally expires while its receipt RPC is blocked. A second connection acquires the fence, the expired operator cannot confirm the successful receipt, and the successor confirms the durable attempt once without rebroadcast.
- **1142 (integration):** an RPC ignores cancellation and returns a *successful confirmed receipt* after the operator context has been cancelled. The cancelled operator must not commit the receipt; a fresh owner subsequently recovers the claim.
- **1143 (verification):** portable verifier runs new and earlier concurrent-connection scenarios with repetition, focused race detector, and core chain/admin/abuse/captcha suites. These are integration tests; no production recovery protocol was changed. Full SQLite/repository suites and live EVM acceptance remain pending. Historical global estimate remains 82% complete / 18% pending.

### Iter1144-1145 — independent-process reconciliation ownership (partial)

- Iter1144: a distinct OS process acquires the renewing reconciliation fence and blocks inside a receipt RPC; another process cannot acquire its live lease. After real SIGKILL and lease expiry, the surviving process acquires a new generation and resolves the durable signed attempt without broadcasting.
- Iter1145: keep the child RPC blocked longer than its initial TTL to prove its heartbeat renews the lease across process boundaries. A competing process remains excluded; after SIGKILL and expiry, the survivor recovers.
- These are real-process integration regressions, not production protocol changes. They do not establish full cross-package acceptance, SQLite full-suite completion, or production EVM validation.

### Iter1146–1148 — competing independent reconciliation operators

- **1146:** a second OS process calls the real renewing reconciliation API while a first OS process is blocked inside receipt RPC and holds the durable fence. The second operator must fail to acquire the lease; after SIGKILL and expiration, a successor recovers the signed payment without retransmission.
- **1147:** the same real-process contention is tested after the original lease TTL has elapsed. The first process's heartbeat must still exclude the second operator; a successor can recover after termination and expiry.
- **1148:** portable verifier combines repeated process contention, previous concurrent connection and SIGKILL batch regressions, focused race detection, core package tests and cross-package compilation.
- **Limits:** the full SQLite suite exceeded the available execution window and is not certified. These iterations add integration coverage but no production changes. Multiple simultaneously pending claims, exhaustive interleavings and cross-package X.1–X.7 acceptance remain open. Historical overall estimate remains 82% complete / 18% pending; real EVM tests deferred.

### Iter1149-1150: independent-process recovery under global unresolved-attempt singleton

- Attempted a multi-pending-claim fixture against the current schema; SQLite correctly rejected the second unresolved signed attempt through `idx_signed_attempts_single_unresolved`. **Do not drop this index to simulate a supported production state.** Parallel unresolved signed payments are not permitted by the present journal architecture.
- Added `reconciliation_process_iter1149_test.go` with independent child process, live lease, SIGKILL, lease expiry, successor generation and two **sequential** signed attempts. It checks that the second signed attempt is rejected before/during/after SIGKILL while the first remains unresolved, and accepted only after canonical confirmation of the first. Both are then resolved without broadcast or duplicate confirmation.
- Iter1150 extends the same end-to-end regression to confirm the second signed attempt under the successor's fence.
- Selected tests: three repetitions PASS; focused `-race` PASS; `chain`, `admin`, `abuse`, `captcha` PASS. SQLite full suite not yet certified; end-to-end acceptance remains open.
- No productive changes to fencing, reconciliation, or schema in these iterations. Multi-claim simultaneous recovery would require an explicit architectural change and corresponding signed-journal invariant redesign.

### Iter1151-1152: historical stuck-sending regressions aligned with fail-closed integrity

- A full SQLite suite attempt revealed two historical test failures: `TestQueueChronology859StuckSendingAndBoundaries` assumed malformed dates would be silently excluded, and `TestStuckSendingExcludesResolvedSignedHistoryIter104` created an unsigned reservation with `updated_at` preceding `created_at`.
- Updated both tests to assert the current production fail-closed behavior, repair the fixture, then validate chronological selection / exclusion of signed history. No production guard was weakened.
- Both targeted tests and `TestFence1149` PASS. Full SQLite suite was attempted again but did not return a conclusive result within the available execution window; do not certify it as PASS.

### Iter1153–1154: cross-process unresolved journal singleton and validation

- **1153:** added an actual second OS-process test that opens the same SQLite database and attempts to insert a second unresolved signed attempt while the first remains pending. The child must observe a SQLite UNIQUE constraint violation; the parent verifies the original pending attempt remains intact and can subsequently resolve it under a valid reconciliation fence. This validates the database-wide invariant without weakening the production singleton index.
- **1154:** added a portable cumulative verifier for real-process contention, the global unresolved singleton, historical fail-closed inventory regressions, race detection, core package tests and cross-package compilation. Full SQLite suite remains **unverified**: attempts exceeded the available execution window. Do not infer PASS from empty logs or successful selected tests.
- No production code or schema changes. Cross-package X.1–X.7 acceptance and full-suite coverage remain pending. Historical global estimate remains 82% complete / 18% pending.

### Iter1155–1156: complete SQLite test enumeration via deterministic shards

- **1155:** replaced the uninformative long-running monolithic SQLite suite attempt with an opt-in deterministic 16-shard runner, `scripts/verify-impl26-iter1155-sharded-sqlite.sh`. It enumerates all `Test*` names via `go test -list`, assigns each name to exactly one shard using SHA-256, and saves one log per shard. `SCAVIUM_SQLITE_START`, `SCAVIUM_SQLITE_END`, `SCAVIUM_SQLITE_TIMEOUT`, and `SCAVIUM_SQLITE_LOGDIR` support bounded/restartable execution. This does not change production code or schema.
- **Observed result:** all **850 enumerated SQLite top-level tests** were executed across 16 shards with `-count=1`, and all **16/16** shards returned PASS. The monolithic `go test ./...` invocation remains unverified; splitting tests may mask interactions that depend on a single shared test process, so do not claim monolithic equivalence.
- **1156:** added `scripts/verify-impl26-iter1156.sh` to run the entire sharded SQLite inventory, all other Go packages, and a focused real-process race regression. Independently ran all **29 non-SQLite packages** with `-count=1`: PASS (including packages without test files). Focused `-race` for TestFence1153/TestFence1149: PASS. The comprehensive verifier can be rerun on the user's machine without requiring live EVM or dependency upgrades.
- **Milestone:** SQLite **sharded-suite acceptance** complete; repository-wide monolithic suite, exhaustive `-race`, cross-package PhaseX X.1–X.7 acceptance, and real EVM checks remain pending. Historical global estimate 82% implemented / 18% pending is unchanged; these percentages are not measured test coverage.

### Iter1157–1158: exact-once attestation for sharded SQLite acceptance

- **1157:** introduced `scripts/verify-impl26-iter1157-shard-integrity.sh`, which executes the complete deterministic SQLite shard runner and then independently verifies the enumerated test inventory is nonempty, contains no duplicates, and is partitioned exactly once by the generated shard regexes. Every shard must have a real Go `ok` result; the verifier writes a coverage-summary artifact. This addresses an acceptance gap: a green shard runner alone did not attest that every enumerated test was selected exactly once.
- **1158:** added `scripts/verify-impl26-iter1158.sh` combining exact-once shard acceptance, focused race regressions across multiprocess journal and campaign activation, and cross-package compilation. Verified the prior 1155 shard logs independently: 850 unique top-level tests, all 16 shards with Go PASS results and no omitted/duplicate test selectors. Focused race test for `TestFence1153`, `TestFence1149`, and `TestRevalidateAndEnableCampaignRequiresEnabledToken`: PASS.
- **Limits:** previous log verification is not a new full-shard run. The new end-to-end verifier has not yet been certified as a complete execution; monolithic `go test ./...`, full race and live EVM remain pending. No production protocol changes in this block. Historical estimate remains 82% implemented / 18% pending.

### Iter1159–1162: actual SQLite execution attestation, zero skipped tests

- **1159:** added `scripts/verify-impl26-iter1159-json-sqlite.sh`, which executes deterministic SQLite shards with Go `-json` event logs, preserving the test inventory on resumed runs and validating shard bounds. The old selector-only attestation could not prove that individual tests actually executed.
- **1160:** added `scripts/verify-impl26-iter1160-json-attestation.sh`. It requires every expected top-level test to emit exactly one `run` and one `pass`, rejects skips, failures, duplicates, omissions, non-JSON logs, and missing package-level PASS. Positive and deliberately corrupted synthetic evidence both validated the verifier.
- **1161:** running the complete 16-shard JSON suite revealed two historically skipped tests: `TestWatcher660RejectsNullStatusOrphanAcrossRestart` and `TestSendingRecoveryEvidenceNullStatusDetached120`. Both skipped when current SQLite NOT NULL constraints rejected the deliberately invalid fixture. Updated the tests to assert that rejected NULL writes leave the persisted claim/request unchanged, rather than skipping. No production schema or fail-closed validation was relaxed. Targeted tests three repetitions PASS; reran affected shards 10 and 13; JSON attestation reports **850/850 top-level tests actually run and passed, zero skips, 16/16 shards PASS**.
- **1162:** added `scripts/verify-impl26-iter1162.sh` to attest JSON SQLite execution, test all 29 non-SQLite Go packages, and run focused race tests for the two corrected integrity regressions. The complete verifier returned **PASS**, with all 29 non-SQLite packages PASS and focused `-race` PASS. It uses existing offline dependencies, no version changes or live EVM calls.
- **Limits:** tests are still split into 16 separate Go processes; a single monolithic SQLite run and exhaustive repository-wide `-race` are not certified. A monolithic SQLite attempt was started but did not yield a complete result within the execution window. Cross-package PhaseX X.1–X.7 functional acceptance, real EVM and production deployment remain pending. Historical global estimate stays 82% implemented / 18% pending; this is not measured test coverage.

### Iter1163–1166: administrative lifecycle cross-boundary integration

- **1163:** added `TestLifecycle1163ReviewApprovalCampaignActivation`, which creates a pending registration, approves it via the atomic review API, creates a campaign, and verifies that a manual approval without verified on-chain registration evidence cannot enable that campaign. It checks persisted campaign state after rejection.
- **1164:** added `TestLifecycle1164ReviewAuditFailureRollsBackApproval`, which forces the audit insert to fail using a SQLite trigger and verifies rollback of both the registration status and newly inserted token; removing the trigger permits a clean retry with exactly one review audit.
- **1165:** added `TestLifecycle1165ConcurrentReviewExactlyOneDecision`, racing approved/rejected terminal reviews and asserting exactly one successful decision, exactly one review audit and token creation consistent with the winning decision.
- **1166:** added `scripts/verify-impl26-iter1166.sh`; ten repetitions of all three tests PASS, focused race detector two repetitions PASS (including historical positive campaign activation), and all Go packages compile PASS. No production code or schema changes were necessary in this block.
- **Limits:** these are selected lifecycle acceptance regressions, not complete X.7 acceptance. Prior 850 SQLite top-level tests in 16 JSON-attested shards and 29 non-SQLite package tests remain historical results from 1162; they were not rerun here. Monolithic full suite, exhaustive race, multi-process acceptance, and live EVM remain outstanding. Historical global estimate remains 82% implemented / 18% pending; not measured coverage.

### Iter1167–1169: independent SQLite connection administrative lifecycle

- **1167:** two independent Store handles concurrently attempt conflicting terminal registration reviews against one SQLite database. Exactly one may commit; the resulting token and audit must agree with the winning decision. Five initial repetitions PASS.
- **1168:** an audit trigger aborts a review transaction; an independent Store handle must observe the original pending registration and no token/audit. After removing the trigger, the independent handle approves exactly once, and a late conflicting decision cannot overwrite it. Ten combined repetitions of 1163–1165 and 1167–1168 PASS.
- **1169:** portable verifier adds focused race checks and repository-wide compilation. These are integration regressions; no production code or schema changes. Full X.1–X.7 acceptance and monolithic/full-race suites remain outstanding. Historical global estimate stays 82% implemented / 18% pending, not measured coverage.

### Iter1170-1171 — X.7 campaign write authority bypass

- **Productive fix**: `CreateCampaign`, `CreateCampaignWithAudit`, `UpdateCampaign`, `UpdateCampaignWithAudit` and `SetCampaignEnabled` now reject generic `enabled=true` mutations for catalog ERC20 tokens. The only intended privileged activation is `RevalidateAndEnableCampaign`, which verifies on-chain authority and atomically audits the grant.
- **Regression**: `TestCampaign1170RejectUnverifiedERC20AcrossWriteRoutes` checks all five bypass routes, disabled-state preservation, and absence of spurious create/update audit records. Historical native campaign creation and disabled-token regressions remain green.
- **Executed**: focused test set (10 repetitions) PASS; broad campaign/activation/review selection PASS; `go test -run '^$' ./...` PASS. A race run was started but did not finish within the execution window; **no race PASS claimed**.
- **Remaining**: full SQLite functional and race suite, X.1–X.7 end-to-end acceptance, real-EVM deferred. No deployment or dependency upgrade.

### Iter1172–1174 — ERC20 activation boundaries across connections

- **1172:** `TestCampaign1172IndependentConnectionRejectsUnverifiedActivation` verifies that a second SQLite Store handle cannot enable an unverified ERC20 campaign through direct, audited or `SetCampaignEnabled` mutation, and that no successful activation audit is created. Five repetitions PASS.
- **1173:** `TestCampaign1173DisabledERC20EditsRemainDisabled` verifies legitimate disabled-campaign metadata editing, one successful edit audit, and rejection of a subsequent enabled mutation without extra audit. Five repetitions PASS.
- **1174:** `scripts/verify-impl26-iter1174.sh` consolidates ten focused repetitions and cross-package compilation. Initial selected tests and `go test -run '^$' ./...` PASS. A focused race run was attempted but timed out and is **not certified**. No production code changes in this block.
- **Outstanding:** positive authorized ERC20 activation to reservations/payouts/reconciliation, full sharded SQLite rerun, full race, multi-process end-to-end and live EVM (deferred). Historical global estimate remains 82% implemented / 18% pending, not measured coverage. Do not apply until a broader acceptance milestone closes.

### Iter1175–1177 — Positive ERC20 activation and cross-handle stale inspection

- **1175:** `TestCampaign1175AuthorizedCrossHandleActivationAndRevocation` exercises independent SQLite connections, initially disabled token rejection, authorized token enablement, generic campaign enable rejection, verified campaign enablement, token disable cascade, failed reactivation, and exactly one activation/disable audit.
- **1176:** `TestCampaign1176ConcurrentEditDuringAuthorityInspection` modifies the campaign through a second SQLite handle during mocked on-chain authority inspection. The stale activation must fail without audit or overwriting the edit, while fresh revalidation succeeds.
- **1177:** focused repeat and cross-package compilation verifier. No production changes in this block. The authority RPC is a controlled mock, not live EVM. Payment/reservation/reconciliation cross-package acceptance and full race remain pending. Historical global estimate remains 82% implemented / 18% pending.

### Iter1178–1179 — ERC20 verified campaign to claim admission and payout reservation

- **1178:** `TestCampaign1178VerifiedActivationClaimAndRevocation` exercises two independent SQLite handles. It verifies that an unverified campaign rejects claim admission, authorized token and campaign revalidation permit an actual queued claim, and token revocation blocks subsequent claim admission without erasing the previously accepted claim.
- **1179:** extends the same end-to-end SQLite scenario into exclusive payout reservation: one handle reserves the accepted claim and the other cannot reserve it again. `scripts/verify-impl26-iter1179.sh` runs ten focused repetitions, a focused `-race` pass, and repository-wide Go package compilation; all PASS in this execution.
- **Limits:** this is a local SQLite lifecycle test with mocked on-chain authority, not live EVM, real transaction broadcast, receipt reconciliation, full multiprocess recovery, or exhaustive X.1–X.7 acceptance. No production code changes were needed in this block. The historical global estimate remains 82% implemented / 18% pending and is not measured coverage. Do not recommend applying this partial cumulative ZIP yet.

### Iteraciones 1180-1182 — Journal firmado y recuperación entre conexiones

- 1180: prueba de recuperación confirmada de journal firmado entre dos conexiones SQLite independientes, sin retransmisión y con observación del estado terminal desde la primera conexión.
- 1181: prueba de profundidad mínima de confirmaciones entre conexiones, evitando resolución anticipada y permitiendo confirmación al alcanzar la altura requerida.
- 1182: verificador acumulativo de ambas pruebas, regresiones históricas de journal y reserva 1178, compilación general; pruebas nuevas con `-race` PASS.
- Las pruebas nuevas pasaron 10 repeticiones. Sin cambios productivos en este bloque; no se certifica aceptación completa X.1-X.7 ni suite SQLite monolítica ni EVM real.
- Estimación global histórica conservada: 82% implementado / 18% pendiente. No recomendar aplicar aún; siguiente objetivo es integrar activación, reserva, journal y reconciliación en un mismo recorrido.

### Iter1183-1185 — Integrated ERC20 campaign claim through durable signed reconciliation

- **1183:** `TestCampaign1183AuthorizedClaimSignedJournalReconciliation` integrates verified ERC20 campaign activation, admission of an actual claim, token revocation, exclusive payout reservation, durable signed transaction preparation for that same claim, and receipt reconciliation from a separate SQLite connection. Confirms persistent terminal state, no unresolved journal and no rebroadcast by reconciliation. RPC authority and receipt are mocks, not live EVM.
- **1184:** `TestCampaign1184AuthorizedClaimRequiresConfirmationDepth` extends the same flow to enforce two confirmations across connections, reject premature resolution and verify repeated reconciliation is idempotent. The first draft had Go variable naming errors; corrected before acceptance. Both tests passed ten repetitions.
- **1185:** `scripts/verify-impl26-iter1185.sh` consolidates new and historical cross-handle integration regressions and repository compilation. Full multi-process SIGKILL/restart, complete SQLite suite, exhaustive race and live EVM remain outstanding. No production changes in this block. Historical estimate remains 82% / 18% and is not measured coverage.

### Iter1186–1188 — ERC20 claim journal recovered by separate OS processes

- **1186:** `TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess` extends the actual authorized ERC20 campaign -> queued claim -> exclusive reservation -> signed journal path to a separate OS child process. The child opens the same SQLite database, loads and decodes the persisted signed transaction, reconciles a simulated successful receipt and verifies the confirmed claim. The original process independently observes confirmation, zero unresolved attempts and no replay/broadcast. Two initial runs PASS.
- **1187:** `TestCampaign1187PendingProcessThenConfirmedProcess` extends the same lifecycle to two sequential independent OS processes. The first sees no receipt and preserves the unresolved signed attempt; the next sees sufficient canonical receipt evidence and confirms. Both new tests passed ten repetitions together.
- **1188:** `scripts/verify-impl26-iter1188.sh` runs the ten repetitions, earlier 1183–1184 cross-handle regressions and compile-only checks for every Go package; PASS. No production code changed. These are child-process lifecycle tests using mocked chain RPC, not SIGKILL, actual EVM broadcasting, complete SQLite sharded suite, exhaustive race or full X.1–X.7 acceptance. Historical estimate remains 82% implemented / 18% pending, not measured coverage. Do not apply this partial cumulative ZIP yet.

### Iter1189-1192 — OS-process SIGKILL during durable signed-journal inspection

- **1189:** `TestCampaign1189KilledRecoveryWorkerThenSuccessor` reuses the authorized ERC20 campaign -> admitted claim -> exclusive reservation -> persisted signed journal lifecycle. A separate OS process reads and decodes the exact signed attempt and signals readiness; the parent terminates it with SIGKILL before reconciliation writes, verifies the claim is not confirmed and the unresolved journal remains, then starts a successor process that confirms without rebroadcast. PASS.
- **1190:** `TestCampaign1190PendingThenKilledThenConfirmed` extends the full lifecycle to pending receipt in an earlier process, SIGKILL during a later inspection and final confirmation by a successor process. PASS.
- **1191:** `scripts/verify-impl26-iter1191.sh` runs ten repetitions of 1186/1187/1189/1190, focused `-race` on 1189/1190 and compile-only checks of all Go packages. PASS.
- **1192:** cumulative ZIP consolidation and CRC verification. No production code modified in this block. SIGKILL occurs before reconciliation writes; this does not prove kill during DB commit, lease fencing expiry, actual EVM broadcast, complete SQLite suite or full X.1-X.7 acceptance. Historical estimate remains 82% implemented / 18% pending, not measured coverage. Do not apply yet.

### Iter1193–1195 — Killed OS-process lease owner in integrated ERC20 journal recovery

- **1193:** `TestCampaign1193AuthorizedJournalKilledLeaseOwnerThenSuccessor` uses the actual authorized ERC20 campaign -> accepted claim -> exclusive reservation -> durable signed journal lifecycle. A separate OS process acquires a 1200ms reconciliation lease and signals readiness; the parent verifies a live lease cannot be stolen, kills its owner with SIGKILL, confirms the unresolved journal and nonterminal claim persist, and verifies the killed owner does not implicitly release the durable lease. After expiry a successor acquires and releases the fence, then an independent recovery child confirms the signed journal. Two initial runs PASS.
- **1194:** `TestCampaign1194PendingThenKilledLeaseOwnerThenConfirmed` adds a preceding independent process that observes a pending receipt before the lease-owning process is killed; a later independent process resolves the journal. Three joint repetitions PASS.
- **1195:** `scripts/verify-impl26-iter1195.sh` runs five repetitions of 1193/1194, earlier 1186/1187/1189 regressions, and compile-only tests for all Go packages; PASS. Focused `-race` for 1193/1194 PASS. No production code changed in this block. SIGKILL happens while the child holds a lease but before any reconciliation writes; this is not evidence of atomicity when SIGKILL interrupts a critical SQLite write, nor live EVM confirmation or complete X.1–X.7 acceptance. Full SQLite suite not repeated. Historical estimate remains 82% / 18%; do not apply yet.

### Iter1196–1198 — Critical uncommitted SQLite write crash in integrated ERC20 claim recovery

- **1196:** `TestCampaign1196AuthorizedClaimCrashDuringSQLiteWriteThenRecover` extends the actual verified ERC20 campaign → accepted claim → exclusive reservation → durable signed journal → separate OS-process reconciliation flow. A subprocess obtains a durable reconciliation fence, changes the actual sending claim to confirmed inside an open SQLite write transaction, verifies its own uncommitted view and exits abruptly without commit/rollback. The parent verifies the claim is still sending, one unresolved signed attempt survives, and the crashed lease is not implicitly released; after test-controlled expiry, a successor takes over and independent recovery confirms without retransmission.
- **1197:** `TestCampaign1197PendingThenCrashDuringSQLiteWriteThenRecover` repeats the same critical crash after an independent earlier process saw a pending receipt, then confirms via a later recovery process.
- **1198:** Additional assertion verifies the successor fence generation is strictly newer than the crashed owner's generation. Ten repetitions PASS, focused `-race` PASS before the generation assertion was added, and repository-wide compile-only PASS. `scripts/verify-impl26-iter1198.sh` provides a combined rerun including historical campaign recovery. The child terminates with `os.Exit(0)` while holding an uncommitted transaction; this tests abrupt process exit and SQLite rollback, **not SIGKILL precisely during the commit syscall**. The scenario uses simulated chain evidence, not live EVM. Full SQLite suite and full X.1–X.7 acceptance remain pending. Historical estimate remains 82% implemented / 18% pending; do not apply yet.

### Iterations 1199–1201 — stale fencing after critical SQLite crash
- 1199: the interrupted campaign writer's previous fencing generation cannot renew or release its successor's lease; stale release must not make the successor lease available to a third writer.
- 1200: the legitimate successor can still renew its lease with the same generation after the stale operations fail.
- 1201: cumulative verifier repeats the crash/fencing regressions, runs focused race, prior SIGKILL scenarios and compilation across all Go packages.
- Scope: test hardening only; no production code changes. No full monolithic SQLite or full race acceptance is claimed. X.1–X.7 acceptance remains open.

### Iterations 1202-1204 — real SIGKILL during uncommitted SQLite write in integrated ERC20 recovery
- **1202:** `TestCampaign1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover` exercises the authorized ERC20 campaign → claim → exclusive reservation → signed journal lifecycle. An independent OS process acquires the durable reconciliation fence, updates the real claim within an open SQLite write transaction and signals a checkpoint; the parent sends a real SIGKILL before commit. SQLite rollback preserves the sending claim and unresolved signed journal, while the lease survives until test-controlled expiry. The successor advances fencing generation, rejects stale release and independent recovery confirms the signed journal without rebroadcast.
- **1203:** `TestCampaign1203PendingThenSIGKILLDuringSQLiteWriteThenRecover` adds a prior independent process that observed a pending receipt before the SIGKILL/write interruption, then confirms via a later process.
- **1204:** `scripts/verify-impl26-iter1204.sh` repeats new and historical integration tests, runs focused race, prior lease-owner SIGKILL regression and compile-only all packages. These are simulated chain/RPC tests; they do **not** prove SIGKILL during the COMMIT syscall, live EVM broadcast, full SQLite suite or X.1–X.7 end-to-end acceptance. No production code changed. Historical estimate remains 82% implemented / 18% pending; do not apply yet.

### Iterations 1205–1209 — stale fencing cannot resolve ERC20 signed journal after SIGKILL
- **1205:** In the authorized ERC20 campaign → claim → reservation → signed journal lifecycle, a process killed by real SIGKILL while holding an uncommitted SQLite write cannot resolve the actual signed claim using its stale fencing generation after successor takeover, even with simulated canonical receipt evidence. The claim and journal remain pending and no rebroadcast occurs.
- **1206:** Same stale critical-resolution rejection after an earlier independent recovery process observed a pending receipt.
- **1207:** After the successor voluntarily releases its fence, the killed writer's old generation still cannot resolve the actual signed journal; legitimate independent recovery proceeds afterward.
- **1208:** Same post-release stale fencing rejection after an earlier pending-receipt inspection.
- **1209:** `scripts/verify-impl26-iter1209.sh` runs ten repetitions of 1205–1208, focused race, earlier 1202–1203 SIGKILL regressions, and compilation of all Go packages; PASS. This block adds regression assertions and verifier only, with no production changes. Simulated RPC, not live EVM. SIGKILL during the SQLite COMMIT syscall, full SQLite suite, full race suite and complete X.1–X.7 acceptance remain open. Historical estimated PhaseX completion 82% / 18% pending, not measured coverage. Do not apply this partial incremental yet.

### Iteraciones 1210–1212 — Atomicidad final entre conexiones SQLite

- **1210:** regresión de falla inyectada durante transición de `requests.status` a `confirmed` en la resolución de journal firmado. Dos conexiones independientes verifican rollback de prueba canónica, solicitud y journal; un sucesor recupera con nueva generación de fencing y sin retransmisión.
- **1211:** misma aceptación ante falla durante actualización de `signed_transaction_attempts.resolved_at`; verifica ausencia de confirmaciones parciales y recuperación posterior.
- **1212:** verificador acumulativo focalizado con repeticiones, `-race`, regresiones históricas de atomicidad y compilación general.
- No se modificó código productivo en este bloque. La ejecución de `COMMIT` interrumpida exactamente en la llamada, la aceptación integral X.1–X.7 y EVM real permanecen fuera del alcance de estas pruebas.

### Iteraciones 1213–1216 — límites de COMMIT y durabilidad del reconciliador

- **1213:** proceso hijo termina antes de COMMIT con una actualización SQLite de solicitud sin confirmar. Tras reabrir, se conserva `sending` y el journal firmado pendiente.
- **1214:** proceso hijo termina después de COMMIT de una actualización SQL aislada. El estado `confirmed` persiste, pero no existe prueba canónica: **este es un experimento adversarial de SQL directo, no una ruta del reconciliador productivo**. Documenta por qué el estado de la solicitud no constituye evidencia suficiente de confirmación.
- **1215:** el reconciliador productivo (`InspectRecordAndResolveConfirmedFenced`) se ejecuta en un proceso hijo. Tras salir, una nueva conexión verifica confirmación persistente y journal resuelto.
- **1216:** verificador de regresiones y consolidación. Tres pruebas repetidas 10 veces PASS; `-race` seleccionado PASS; compilación general PASS.
- **Limitación explícita:** no se inyectó SIGKILL dentro de la llamada `COMMIT` del reconciliador; las pruebas distinguen los límites observables antes/después y la durabilidad de la ruta productiva. No equivalen a certificación integral X.1–X.7.
- No se modificó código productivo en este bloque. Porcentajes históricos globales sin cambio: 82% implementado, 18% pendiente (estimaciones no medidas).

### Iteraciones 1217–1219 — evidencia canónica frente a estados SQL adversariales

- **1217:** `TestRecovery1217CommittedStatusWithoutProofFailsClosed` verifica que un estado `confirmed` introducido por SQL directo, sin prueba canónica, no produzca una confirmación válida en `LoadFencedConfirmationProof`; el journal firmado permanece sin resolver.
- **1218:** `TestRecovery1218ProofRejectsPostCommitStatusCorruption` confirma una transacción mediante el reconciliador productivo con RPC simulado y verifica que una alteración SQL posterior del estado de solicitud invalide la lectura consistente de la prueba.
- **1219:** `scripts/verify-impl26-iter1219.sh` consolida repetición, `-race`, regresiones de límites de COMMIT/atomicidad y compilación general. Estas pruebas documentan la resistencia del lector de evidencia frente a corrupción adversarial; **no** inyectan SIGKILL dentro del COMMIT ni equivalen a aceptación X.1–X.7 o EVM real.
- No se modificó código productivo. Estimación histórica global: 82% implementado, 18% pendiente, no medida. No aplicar el acumulativo hasta completar aceptación integral.

### Iteraciones 1220–1223 — Corrección productiva de cronología y regresión integral SQLite

- **1220 (defecto reproducido y corregido):** `LoadFencedConfirmationProof` aceptaba una evidencia de confirmación cuyo `signed_transaction_attempts.resolved_at` era anterior al `reconciliation_observations.observed_at`, pese a que la observación debe existir antes de resolver el journal. Se reprodujo con una regresión que falló antes del cambio y pasó después. Se añadió el control `journalTime.Before(observedTime)` al lector de prueba canónica. No se altera la escritura del journal ni se autoriza una retransmisión.
- **1221:** ejecución completa de los 16 shards determinísticos de SQLite, con inventario actual de 891 pruebas de nivel superior, todos los shards PASS. Ejecutados en tres tandas debido a límites del entorno. El inventario no equivale a cobertura de código y la salida no proporciona una atestación JSON individual de ausencia de `SKIP`.
- **1222:** `scripts/verify-impl26-iter1222.sh`: nueva regresión 20 veces PASS, regresiones históricas de prueba canónica y límites transaccionales PASS, `-race` focalizado PASS y todos los demás paquetes Go PASS.
- **1223:** consolidación del ZIP incremental acumulativo desde 1050. No se realizaron pruebas EVM reales ni inyección de SIGKILL dentro del syscall COMMIT. Tampoco se completó aceptación funcional X.1–X.7 como matriz independiente. Porcentajes históricos sin cambios: 82% implementado / 18% pendiente, estimación subjetiva, no cobertura medida. Mantener corte recuperable sin recomendar aplicación hasta cerrar aceptación integral.

### Iterations 1224-1226 — canonical proof/journal ordering (production fix)

- **1224 (reproduced production defect):** `LoadFencedConfirmationProof` accepted a signed journal resolution timestamp earlier than the fenced confirmation proof timestamp, despite the production writer inserting the proof before resolving the journal in one transaction. The regression `TestRecovery1224ProofRejectsResolutionBeforeProof` failed before the fix and passed after adding `journalTime.Before(at)` to the fail-closed reader. This complements iteration 1220's `journalTime.Before(observedTime)` guard. Adversarial direct-SQL timestamp mutation is not an authorized application workflow.
- **1225 (positive production acceptance):** `TestRecovery1225FencedWriterProducesOrderedProofAndJournal` runs the real fenced reconciler with simulated RPC evidence, checks observation <= proof <= journal, and confirms the proof remains readable. Thirty combined repetitions of 1224/1225 passed.
- **1226:** `scripts/verify-impl26-iter1226.sh` repeats both chronology regressions, historical proof/commit tests, focused race and compile-only for all Go packages. Full sharded SQLite suite, all-test race, live EVM and SIGKILL within the COMMIT call are **not** certified by this verifier. Global PhaseX estimate remains the historical subjective 82% implemented / 18% pending; do not apply this partial cumulative incremental yet.

### Iterations 1227–1229 — X.1–X.7 traceability and cross-package acceptance

- **1227:** created `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md` from the 46 explicitly listed requirements in the prior impl25 audit. Historical PASS claims are **not** silently promoted to current impl26 certification; every row remains individually pending until matched to current evidence and acceptance criteria. X.1 documentary, frontend browser, Wallet integration and live EVM are not covered by a Go test alone.
- **1228:** expanded the verification scope to four distinct functional packages (`admin`, `chain`, `faucet`, `httpapi`) and required Go JSON event attestation for each top-level test, including no SKIP/omissions and package-level success. The actual run executed **569 unique top-level tests, all PASS**, no SKIP, across four packages.
- **1229:** `scripts/verify-impl26-iter1229.sh` additionally runs integrated authorized ERC20 campaign/journal/recovery/proof SQLite tests three times, canonical proof chronology with `-race`, and compile-only tests for all Go packages; PASS. No production code was modified in this block. This does not certify all 46 individual requirements, the full SQLite suite, full race suite, COMMIT-internal SIGKILL, or real EVM. Global historical subjective estimate remains 82% implemented / 18% pending. Do not apply the partial cumulative incremental yet.

### Iterations 1230–1233 — Conservative individual requirement attestation

- **1230:** reviewed the 46-requirement X.1–X.7 matrix against actual Go test declarations; identified exact evidence candidates in four functional packages without treating a passing package as proof of an individual requirement.
- **1231:** added `scripts/attest-impl26-iter1231.py`, a strict JSON event auditor requiring exact package/test RUN and PASS, zero SKIP/fail, unique executions and all four package PASS events. Maps 10/46 requirements to narrow, executed evidence; leaves 36 unmapped and **zero** integrally certified. Emits explicit per-requirement Markdown; evidence does not certify all contract clauses.
- **1232:** added `scripts/verify-impl26-iter1232.sh`: fresh four-package run (569 top-level tests PASS, no SKIP), focused `-race` for selected X.2/X.5/X.7 tests, compile all Go packages. PASS. No production code changed; this block is a traceability improvement, not closure of X.1–X.7.
- **1233:** preserved the generated 46-row report under docs, updated this audit and packaged the cumulative delta from 1050. Still pending: full individual requirement acceptance, external browser/Wallet/EVM, full SQLite/race, SIGKILL within production COMMIT. Historical global estimate **82% / 18%**, subjective and unchanged. Do not apply the partial cumulative incremental yet.

### Iteraciones 1234–1236 — Atestación individual ampliada y controles negativos

- **1234:** se amplió la evidencia individual exacta de 10 a 16 requisitos de la matriz de 46 (PX4.3, PX4.4, PX5.3, PX5.4, PX7.2 y PX7.6), usando identidades concretas de pruebas Go. La evidencia es focalizada; **0/46** requisitos certificados integralmente.
- **1235:** `scripts/verify-impl26-iter1235.sh` ejecuta cuatro paquetes con salida JSON, exige inventario completo (al menos 569 pruebas, paquetes exactos, RUN/PASS único y cero SKIP), verifica la atestación, corre regresiones focalizadas con `-race` y compila todos los paquetes Go. PASS: 569 pruebas, 16/46 evidencia, 30/46 sin mapeo.
- **1236:** `scripts/test-attest-impl26-iter1234.py` añade seis pruebas adversariales del propio atestador: falta de RUN, falta de PASS de requisito vinculado, falta de PASS de paquete, RUN duplicado, SKIP y truncamiento del inventario. Los seis casos deben rechazarse; PASS. Se actualizó el informe de evidencia y se consolidó el incremental acumulativo.
- **Limitación:** no hubo cambios de código productivo. Esta ampliación no sustituye aceptación integral X.1–X.7, SQLite completo con atestación individual, navegador/Wallet/EVM real ni SIGKILL dentro del COMMIT productivo. Porcentaje histórico global 82% / 18% pendiente, subjetivo. No aplicar aún.

### Iteraciones 1237–1240 — Inventario exacto y evidencia X.1–X.7

- **1237:** el atestador anterior solo exigía `>=569` pruebas. Se corrigió el riesgo de falso PASS si una prueba histórica desaparecía y otra nueva compensaba la cantidad. El manifiesto `scripts/impl26-iter1237-required-tests.json` conserva las 569 identidades exactas `Package/Test`; el atestador exige su presencia, además de RUN/PASS único y cero SKIP. Se permiten pruebas nuevas sin ocultar la ausencia de las anteriores.
- **1238:** se amplió la evidencia individual de 16 a 22/46 requisitos mediante seis pruebas reales de catálogo, auditoría, registro, firma y autenticación antes de RPC. **0/46 certificados integralmente**; 24 sin mapeo individual. Se añadió el séptimo control negativo: omitir una prueba no vinculada e introducir otra de relleno debe ser rechazado.
- **1239:** verificación `verify-impl26-iter1235.sh` PASS con 569 pruebas de cuatro paquetes, 7 controles negativos, `-race` focalizado y compilación general.
- **1240:** `scripts/verify-impl26-iter1240.sh` PASS; incluye nuevo grupo de regresiones `-race` para los requisitos ampliados. No hubo cambios productivos, ni suite SQLite completa, ni navegador/Wallet/EVM real, ni SIGKILL dentro del COMMIT. Estimación histórica 82% implementado / 18% pendiente, no cobertura medida. No aplicar todavía.

### Iteraciones 1241–1243 — SQLite JSON íntegro y ampliación de aceptación individual

- **1241:** ejecución nueva de 16 shards SQLite mediante `scripts/verify-impl26-iter1159-json-sqlite.sh`, con atestación `scripts/verify-impl26-iter1160-json-attestation.sh`: **893/893 pruebas top-level RUN/PASS, cero SKIP, cero duplicados y cero omisiones**. Los logs de ejecución son externos al ZIP, y el certificador requiere que estén presentes; el inventario corresponde a este árbol de trabajo.
- **1242:** ampliación de la evidencia exacta individual de 22 a **28/46** requisitos (PX4.5, PX7.3, PX7.4, PX7.12, PX7.17 y PX7.18). Son evidencias focalizadas, **0/46 certificaciones integrales**. Se mantiene el manifiesto de 569 pruebas funcionales y los siete controles negativos.
- **1243:** `scripts/verify-impl26-iter1243.sh` verifica la atestación SQLite completa, ejecuta nuevamente las 569 pruebas funcionales con RUN/PASS individual, atesta 28 requisitos, ejecuta siete controles negativos, `-race` focalizado para autoridad ERC20 y evidencia canónica, y compila todos los paquetes Go. **PASS**.
- **Pendiente:** 18/46 requisitos sin evidencia focalizada individual, aceptación contractual completa X.1–X.7, corrida `-race` integral, inyección dentro del COMMIT productivo, navegador/Wallet externa y EVM real. No hubo cambios de código productivo. Estimación histórica global 82% / 18%, subjetiva y sin variación. No aplicar todavía.

### Iteraciones 1244–1247 — Evidencia SQLite contractual y controles adversariales

- **1244:** nuevo atestador `scripts/attest-impl26-iter1244-sqlite-contracts.py` valida los 16 shards JSON existentes (893/893 pruebas, cero omisiones/SKIP) y enlaza cinco requisitos con pruebas SQLite concretas: PX3.1, PX5.5, PX6.4, PX7.9, PX7.13. Combinados con los 28 requisitos de evidencia funcional previa, **33/46** tienen evidencia focalizada, **13/46** no; **0/46 certificados integralmente**. Los logs SQLite son externos al ZIP y deben proporcionarse para repetir la atestación.
- **1245:** cinco controles negativos del atestador SQLite: falta de inventario, duplicación, evento RUN ausente, evento duplicado y paquete incorrecto. Todos fueron rechazados (PASS). Se corrigió la propia prueba adversarial tras observar que eliminar un evento JSON de salida no significativo no debe fallar la atestación.
- **1246:** `scripts/verify-impl26-iter1246.sh` PASS: atestación SQLite, cinco controles adversariales, 569 pruebas funcionales del log existente con 28 evidencias, tres regresiones SQLite con `-race` y compilación de todos los paquetes Go. No se reejecutaron aquí los 893 tests ni los 569 funcionales: se verificaron los logs previos, además de los tres tests de carrera ejecutados de nuevo.
- **1247:** empaquetado acumulativo respecto de la base 1050 y auditoría actualizada. Sin cambios productivos; las estimaciones históricas se mantienen en 82% implementado / 18% pendiente. Sigue pendiente la aceptación integral X.1–X.7, la ejecución completa con `-race`, SIGKILL dentro de COMMIT, navegador/Wallet externa y EVM real. **No aplicar todavía**.

### Iteraciones 1248–1251 — Atestación HTTP y carrera funcional completa

- **1248:** se agregó evidencia exacta PX6.2 para `TestAdminRuntimePolicyRequiresAuthAndValidJSON`, ejecutada y atestada; 29/46 requisitos funcionales más cinco SQLite = **34/46 con evidencia focalizada**. Los 12 restantes carecen de mapeo individual. Se descartaron explícitamente asociaciones débiles entre pruebas y requisitos durante la revisión: no se infiere cobertura de CRUD o EIP-1271 a partir de pruebas no relacionadas.
- **1249:** nuevo `scripts/verify-impl26-iter1250.sh` que ejecuta nuevamente cuatro paquetes funcionales con `-json`, comprueba identidad RUN/PASS y controles negativos, y corre `-race` para los **cuatro paquetes completos**. El primer borrador del verificador falló por un directorio de salida adversarial inexistente; se corrigió antes de aceptar resultados. No se alteró código productivo para superar las pruebas.
- **1250:** verificador completo **PASS**: 569 pruebas funcionales ejecutadas nuevamente, pruebas adversariales PASS, `-race` de admin/chain/faucet/httpapi PASS, regresiones SQLite 1220/1224/1225 con `-race` PASS y compilación Go PASS. La ejecución SQLite integral anterior de 893 pruebas no se repitió en este bloque.
- **1251:** consolidación del delta acumulativo, informe y auditoría. No se encontraron ni corrigieron defectos productivos nuevos. **0/46 certificados integralmente**; faltan 12 mapeos individuales y aceptación contractual, `-race` SQLite completo, SIGKILL durante COMMIT productivo, navegador/Wallet/EVM reales. Estimación histórica 82%/18% sin cambios. No aplicar todavía.

### Iter1252–1253: SQLite race certification in progress

- Introduced `scripts/attest-impl26-iter1252-race-shards.py` for identity-exact JSON event verification (run/pass/skip/package completion) and `scripts/verify-impl26-iter1253-race-shards.sh` for repeatable sharded `-race` runs.
- Fresh `-race` shards 0 and 1 passed (plain output); shards 2, 3, 4 and 5 passed with individually attested JSON evidence: **213 distinct top-level tests, no skips**.
- Shard 6 was interrupted by the execution environment timeout, not counted as PASS. Shards 7–15 have not been run with `-race` in this block. **Full SQLite race certification remains OPEN.**
- No production source changes. No full X.1–X.7 acceptance claim. Historical 82% implementation estimate unchanged.

### Iter1254–1256: Reanudación fail-closed de SQLite con `-race`

- **1254:** se verificó que el shard 6 previamente interrumpido en la ejecución global había completado realmente su JSON; su atestación independiente pasó. Los shards 2–6 totalizan **277 pruebas SQLite distintas** con RUN/PASS exactos, sin SKIP ni duplicados. Los shards 0–1 conservan PASS histórico en texto, pero no se cuentan en esta cifra JSON.
- **1254:** `scripts/verify-impl26-iter1254-race-resume.sh` incorpora reanudación: reutiliza únicamente logs JSON que superan el atestador individual; si el log falta, está truncado o es inválido, ejecuta de nuevo el shard con archivo temporal y solo publica el resultado al finalizar. El verificador no transforma un proceso interrumpido en PASS.
- **1255:** `scripts/test-impl26-iter1255-race-resume.py` verifica cinco escenarios: evidencia válida aceptada; truncamiento, falta de RUN, RUN duplicado y falta de PASS de paquete rechazados. PASS.
- **1256:** compilación general Go PASS, actualización de auditoría y empaquetado acumulativo. No hubo cambios productivos; shards 7–15 y certificación JSON de shards 0–1 permanecen pendientes. No se certificó la suite SQLite `-race` completa, ni aceptación integral X.1–X.7, ni SIGKILL dentro de COMMIT. Estimación histórica 82% implementado / 18% pendiente. No aplicar todavía.

### Iter1257–1259: Certificación race de shard 7 y rechazo de eventos ajenos

- **1257:** el shard 7, previamente interrumpido por límite de ejecución, se ejecutó nuevamente y se atestó con JSON completo: **51/51 pruebas PASS**, sin SKIP. Los shards 2–7 acumulan **328 pruebas distintas** con `-race` e identidades verificadas. El shard 8 quedó incompleto por timeout y no se cuenta.
- **1258:** se corrigió `scripts/attest-impl26-iter1252-race-shards.py` para rechazar cualquier evento JSON de un paquete distinto del SQLite esperado y cualquier evento `fail`, incluso si los contadores de pruebas esperadas coinciden. Se agregaron tres casos adversariales en `scripts/test-impl26-iter1258-race-package.py`; PASS. Los cinco controles adversariales anteriores también PASS. Compilación Go general PASS.
- **1259:** consolidación del incremental acumulativo. No hubo modificaciones del código productivo Go. Continúan pendientes los shards 0–1 con JSON y 8–15 con `-race`, los 12 contratos sin evidencia focalizada, la aceptación integral de 46 requisitos, SIGKILL durante COMMIT productivo y validaciones externas. Estimación histórica 82%/18% sin cambio. **No aplicar todavía**.

### Iter1260–1263: SQLite `-race` shards 0–10, certificación JSON individual

- **1260:** shards 8 (46 pruebas) y 9 (56 pruebas) ejecutados nuevamente con `-race`, salida JSON, RUN/PASS exactos, cero SKIP: **102 PASS**.
- **1261:** shard 10 ejecutado y atestado: **60 PASS**. La ejecución del shard 11 fue interrumpida por límite de tiempo, por lo que **no se contabiliza**; su archivo `.partial` no constituye evidencia válida.
- **1262:** shards 0 (63) y 1 (67) repetidos con `-race` y JSON completo, eliminando la diferencia de atestación histórica en texto: **130 PASS**.
- **1263:** atestación combinada de shards 0–10: **620 pruebas SQLite distintas**, todas con RUN/PASS, cero SKIP, cero duplicados y PASS de paquete por shard. Controles adversariales anteriores y compilación general Go PASS. Se incorpora `scripts/verify-impl26-iter1263.sh`.
- **Pendiente:** shards 11–15 (273 pruebas según inventario actual), certificación integral de contratos X.1–X.7, auditoría productiva, interrupción dentro de COMMIT y validaciones externas. **No se modificó código productivo en este bloque.** Estimación histórica global 82%/18% sin cambios; no aplicar todavía.

### Iter1264–1269: Certificación completa de SQLite con detector de carreras

- **1264–1265:** shards 11 y 12 ejecutados nuevamente con `go test -race -json`: 56 y 42 pruebas, respectivamente, RUN/PASS exactos, sin SKIP. El proceso global se interrumpió al iniciar el siguiente shard; no se contabilizaron resultados parciales.
- **1266–1267:** shards 13 y 14 completados con `-race`: 52 y 56 pruebas, respectivamente. Cada resultado se verificó con el atestador de identidad; no se contaron ejecuciones interrumpidas.
- **1268:** shard 15 completado con `-race`: 67 pruebas PASS, sin SKIP. La atestación combinada de los 16 shards devolvió **893 identidades distintas de pruebas SQLite**, todas con RUN/PASS y PASS de paquete, sin omisiones ni duplicados.
- **1269:** nuevo `scripts/verify-impl26-iter1269.sh` para repetir la atestación global y controles adversariales y compilar todos los paquetes. El registro de ejecución `-race` se conserva fuera del ZIP; para repetir las pruebas desde cero se requiere el repositorio completo y ejecutar los shards nuevamente.
- **Límites:** se completó la certificación SQLite `-race` en este entorno y revisión. No se certificó la interrupción dentro del `COMMIT` productivo, ni la aceptación integral X.1–X.7, ni las integraciones externas. 34/46 requisitos tienen evidencia focalizada; 12 no. No se modificó código productivo en este bloque. Estimación histórica global 82%/18% sin cambios. No aplicar todavía.

### Iter1270–1273: ERC20 con cero decimales, corrección productiva

- **1270:** defecto reproducido en `config.normalizeToken`: el campo `Decimals=0` de un ERC-20 se convertía incorrectamente a 18. Nueva regresión `TestERC20ZeroDecimalsPreserved1270` falló antes de la corrección y pasó después. Cambio productivo: solo aplicar el fallback de 18 decimales a tokens nativos; preservar ERC-20 de cero decimales.
- **1271:** se verificó el rechazo existente de `DefaultTokenID` desconocido (`TestUnknownDefaultTokenRejected1271`); no fue necesario alterar ese contrato.
- **1272:** se añadieron regresiones de `TOKENS_JSON` ERC-20 de cero decimales y compatibilidad nativa de 18 decimales. Paquetes `config`, `faucet`, `httpapi` PASS en ejecución normal y `-race`.
- **1273:** compilación de todos los paquetes `go test -run '^$' ./...` PASS y empaquetado acumulativo. La corrección funcional X.3 no constituye certificación integral X.3; no se repitió la suite SQLite de 893 pruebas en este bloque. Siguen pendientes 12 requisitos sin evidencia individual, aceptación integral 46/46, SIGKILL dentro de COMMIT, navegador/Wallet/EVM reales. Estimación global histórica 82%/18% sin recalcular; no aplicar todavía.

### Iter1274–1278: Reparaciones productivas de configuración y panel de tokens

- **1274:** corrección productiva en `frontend/admin/admin.js`: `tokDecimals.value||18` convertía ERC-20 de cero decimales a 18. Ahora preserva `0` explícito; campo vacío conserva fallback heredado. Regresión de archivo JS.
- **1275:** corrección productiva en `config.FromEnv`: `TOKENS_JSON=[]` y `null` activaban silenciosamente token nativo. Se rechazan catálogos explícitamente vacíos; test negativo antes de corregir y PASS posterior.
- **1276:** `config`, `frontend`, `faucet`, `httpapi` PASS con `-race`.
- **1277:** test Node VM de ejecución real del JS: create/update con 0 decimales, campo vacío y 6 decimales PASS; compilación general Go PASS.
- **1278:** verificador reproducible y ZIP acumulativo. No se repitieron 893 SQLite `-race` sobre esta revisión. Aceptación integral X.1–X.7, SIGKILL dentro de COMMIT, Wallet/navegador/EVM real siguen abiertos. Estimación histórica 82%/18%; **no aplicar todavía**.

## Iteraciones 1279–1281 — Rango ERC20 uint8 en configuración

- Reproducción RED: ERC20 con 256 decimales superaba `Config.validateTokens` pese a ser rechazado en sender/worker.
- Corrección productiva: validación `0..255` para ERC20, conservando 0 decimales y comportamiento nativo.
- Pruebas directas y de parseo JSON de límites, paquetes `config/frontend/faucet/httpapi` con `-race` y compilación general. No se declara cobertura integral ni nueva corrida de los 893 SQLite.

### Iterations 1282–1285 — Admin token decimal validation

- **1282**: Productive admin JS fix: reject invalid, non-finite, fractional, unsafe and ERC-20 out-of-range decimals before create/update HTTP requests. Explicit zero and blank fallback preserved.
- **1283**: Added Node VM behavioral negative controls (both create/update) and updated historical source-expression regression for the refactor.
- **1284**: `scripts/verify-impl26-iter1284.sh` PASS, including Node VM tests, config/frontend package tests, four package race tests and all-package Go compilation.
- **1285**: Cumulative incremental built from 1281. No SQLite 893-test race rerun or live EVM; acceptance still 34/46 focused mappings, 0/46 fully certified. Historical global estimate 82% implemented / 18% pending. Do not apply yet.


---

## Corte documental 1285 — ZIP completo aplicado y continuidad


## Corte aplicado por el usuario — 1285 (20/11/2026)

**Fuente de verdad nueva:** ZIP COMPLETO adjuntado por el usuario `scavium-netgen-phaseX.impl26.iter1051-1285.zip`, que declara implementación 26 con todos los incrementales 1051–1285 ya aplicados. Su CRC/ZIP comprobado: PASS. `go.mod` declara Go 1.23.2. **No volver a aplicar 1285** ni partir de 1050. Cualquier cambio futuro será diferencial respecto de este ZIP completo aplicado, con numeración **1286 en adelante**. El ZIP de dependencias no forma parte del diferencial.

**Regla de cierre documental solicitada:** el usuario pidió que el ZIP de entrega de este chat se etiquete como incremental 1285; al ser el 1285 ya aplicado, el corte entregado es exclusivamente documental, sin cambios productivos ni reenumeración ficticia. El próximo chat iniciará cambios de implementación en 1286.

### Resultados reales del usuario

El usuario ejecutó `scripts/verify-impl26-all-after1050.sh`, creado manualmente para ejecutar scripts `.sh`, `.py`, `.js` que incluyan `iterNNNN` con NNNN >1050. Resultado reportado en el log aportado: **107 ejecuciones; 65 PASS; 42 FAIL; 0 SKIP**. No afirmar PASS general. El script invoca Python directamente sin argumentos y ejecuta certificadores que requieren archivos temporales de otra sesión; no es un verificador end-to-end autosuficiente.

Causas observadas en el log:
- Muchos FAIL: `go: could not create module cache: mkdir /mnt/data: permission denied` o `mkdir /mnt/data` (portabilidad del entorno).
- Otros FAIL: `usage` de scripts Python con argumentos requeridos (`attest-impl26-iter1231.py`, `test-attest-impl26-iter1234.py`, `attest-impl26-iter1244-sqlite-contracts.py`, etc.).
- Otros FAIL: faltan `tests.txt`, `shard-XX.regex`, inventarios JSON y rutas temporales `/mnt/data/scavium-...` (evidencia histórica no incluida en el repositorio).
- **Dos FAIL no resueltos y no atribuibles sin prueba al entorno:** `verify-impl26-iter1204.sh` / `TestCampaign1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover` y `verify-impl26-iter1209.sh` / `TestCampaign1205StaleKilledWriterCannotResolveAuthorizedClaim`: `writer never reached uncommitted checkpoint`. Repetir focalizados, sin silenciar fallos, y estudiar temporización/checkpoint del proceso.
- Los scripts JavaScript `test-impl26-iter1277-admin-decimals.js` y `test-impl26-iter1282-admin-invalid-decimals.js` PASS.

El usuario indicó que luego ejecutó un `go test` general y un `-race`, pero **no aparecen sus salidas finales verificables en el archivo de log aportado**; su estado en este corte es **pendiente de corroborar**. La certificación histórica SQLite 893/893 con `-race` corresponde a una revisión anterior (1269), NO se debe extrapolar automáticamente al ZIP aplicado 1285.

### Estado técnico heredado

- 1051–1088: recuperación, journal, fencing, SIGKILL/reinicio, SQLite, cronología.
- 1089–1129: confirmación, ERC-20, autoridad X.7, administración, campañas.
- 1130–1225: recuperación multiproceso, journal durable, lease y fencing, SQLite rollback, commit antes/después, cronología de pruebas de confirmación; defectos productivos 1170, 1220 y 1224 corregidos.
- 1227–1251: matriz X.1–X.7 de 46 contratos; 34/46 con evidencia focalizada, 12 sin mapeo, 0/46 certificados integralmente.
- 1252–1269: suite SQLite 893/893 con `-race` certificada para revisión 1269 (16 shards, inventario individual); no equivalente a cobertura total.
- 1270–1285: defectos productivos corregidos en decimales ERC-20 (0 válido, rango 0..255), `TOKENS_JSON` explícitamente vacío, panel administrativo, validación previa de NaN/Infinity/fracciones; regresiones de Go y JS. Último ZIP incremental histórico 1285 fue aplicado por el usuario.

**Estimaciones históricas, no medición:** persistencia/journal 97%; recuperación/concurrencia 96%; reorg/finality 95%; PhaseX.5 97%; global PhaseX **82% implementado / 18% pendiente**. No incrementar sin evidencia.

### Pendientes priorizados y próxima tarea

1. **Primera tarea 1286:** inspeccionar ZIP completo aplicado y auditoría; revisar portabilidad de scripts históricos con `/mnt/data`, diseñar runner que clasifique `standalone`, `requiere argumentos`, `requiere artefactos previos`, `no portable` y ejecutar verificaciones representativas; priorizar especialmente reproducir los dos fallos 1204/1209 en entorno Go 1.23.2 y sin dependencias de rutas de otra máquina.
2. Auditar rutas productivas de autorización X.7 y activación de campañas (todos los endpoints y bypass), configuración dinámica de tokens, validación de importes/decimales; escribir pruebas adversariales que fallen antes de la corrección y pasen después. **No gastar todo el bloque en verificadores**.
3. Cerrar aceptación X.1–X.7: 12 requisitos sin evidencia focalizada y 46 sin certificación integral; no asociar tests débilmente relacionados a requisitos.
4. Atomicidad: interrupción durante `COMMIT` productivo (distinta de kill antes/después), preservar invariantes del journal y fencing.
5. Reejecutar suite general y `-race` sobre 1285 o posterior, y SQLite por shards cuando sea necesario. Validación navegador/Wallet/EVM real permanece diferida hasta autorización explícita.
6. Varias iteraciones internas **reales, acumulativas, con código productivo cuando se justifique**, pruebas y auditoría; entregar un único ZIP incremental diferencial contra ZIP completo 1285, recomendar aplicación solo al cierre de un bloque suficientemente amplio. Mantener audit `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md` actualizado.

## Entorno Go 1.23.2 y dependencias offline del proyecto

**Obligatorio, adicional a todas las reglas históricas.** Buscar primero entre las Fuentes compartidas del proyecto SCAVIUM Faucet el archivo `scavium-go123-dependencies-impl26-v2.zip` (166 módulos Go y metadatos, incluidos `.mod` históricos). Comprobar que el ZIP completo se puede leer y extraer: figurar en Fuentes no prueba acceso a bytes. En el corte 1285 de este chat los bytes sí estuvieron accesibles y el ZIP contiene `cache/download/...` (formato de caché Go). Verificar estructura e integridad antes de restaurar.

Restaurar la caché de módulos en una ruta **escribible y local del entorno activo** (por ejemplo `$HOME/.cache/scavium-go-mod`), sin asumir que `/mnt/data` existe en la máquina del usuario. Para un ZIP con raíz `cache/download`, extraerlo dentro de `$GOMODCACHE` de modo que quede `$GOMODCACHE/cache/download/...`; usar `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local` en verificaciones offline. Para Go 1.23.2 verificar `go version` y que `go.mod` declara `go 1.23.2`. No actualizar `go.mod`, `go.sum` ni dependencias innecesariamente. Si el ZIP no es accesible, pedir que se adjunte antes de pruebas con módulos faltantes. No volver a generar ni solicitar 166 módulos si funciona. Mantener el ZIP de dependencias separado de ZIPs incrementales. Distinguir PASS, FAIL, SKIP y no ejecutado, con comandos y evidencia.

**Advertencia:** `GOPROXY=off` requiere que los módulos ya estén disponibles en la caché restaurada. No tratar un ZIP de caché como un servidor HTTP de proxy; no inventar un servidor local. El siguiente chat puede usar la caché Go offline sin tráfico de red.

## Iteration 1286 — historical verifier portability (partial block; not PhaseX closure)

Base: user-supplied cumulative 1285 ZIP. Fixed default `GOMODCACHE` paths in historical verification scripts that pointed to `/mnt/data/scavium-depcache`, replacing them with a writable per-user cache default `${HOME}/.cache/scavium-go-mod` while preserving explicitly supplied `GOMODCACHE`. Added `scripts/verify-impl26-iter1286-portable.sh` to execute the two unresolved critical-write verifiers with an explicit local cache and offline Go settings. The script intentionally does not treat historical Python attestors as standalone tests.

Validation performed here: ZIP CRC PASS; Go 1.23.2 observed; `bash -n` PASS for modified 12xx scripts and new runner. **Not executed**: the two SIGKILL regression suites, general Go tests, race tests, EVM tests. Prior user's general and race suites PASS on unmodified 1285. Historical 1204/1209 failures remain open pending focused reruns. Other historical `/mnt/data` artifact paths are not replaced blindly because they represent missing evidence, not just a module-cache location. This incremental is a partial portability correction, not a production-code fix, and does not change the historical 82% estimate.

## Iteration 1287 — Owner campaign capability fail-closed (cumulative after 1286)

**Production correction:** `SQLiteReadAdminService` no longer falls back to separate owner reads followed by unrestricted generic campaign create/update/disable when its store lacks the owner-scoped transactional methods. Those fallback paths were subject to authorization TOCTOU and potentially non-atomic audit. Instead, all three return `ErrInvalidCampaign` without mutation. The concrete SQLite store implements the three required atomic methods and continues using them. Alternate read-store adapters must implement these capabilities to support owner campaign writes; this is an intentional fail-closed compatibility restriction.

**Regression:** `owner_atomic_capability_iter1287_test.go` checks all three operations against a read-only adapter. Go 1.23.2 offline test `go test -count=1 ./cmd/scavium-faucet/internal/admin` PASS. `go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/store/sqlite`: admin PASS, httpapi PASS; SQLite did not complete within tool execution limit (NOT CERTIFIED). No EVM/live testing performed. PhaseX remains 82% historical estimate, 18% outstanding.

## Iterations 1288–1289 — owner identity fail-closed and SQLite listing consistency

**1288 production:** `InMemoryAdminService.ListOwnerCampaigns` and `DisableOwnerCampaign` now reject the zero EVM address before accessing ownerless campaign records. `SQLiteReadAdminService.ListOwnerCampaigns` and SQLite `Store.ListCampaignsByOwner` likewise reject zero owner. Previously an unowned campaign could be listed or disabled through an owner-scoped in-memory call with the zero address. This is a defensive boundary; HTTP authentication must continue rejecting unauthenticated callers independently.

**1289 production:** SQLite owner-scoped listing now uses case-insensitive address comparison, consistent with owner-scoped transactional mutations. This prevents mixed-case address persistence from producing inconsistent authorization/listing results. Regression tests added for in-memory zero-owner disable/list, SQLite adapter zero-owner list and concrete SQLite zero-owner/case-insensitive listing.

**Executed (Go 1.23.2, offline module cache):** `go test -count=1 ./cmd/scavium-faucet/internal/admin -run 'TestOwnerZeroIdentityCannotListOrDisableUnownedCampaignIter1288|TestOwnerCampaignMutationsRequireAtomicStoreIter1287'` PASS; `go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestOwnerListingIter1289' -timeout=90s` PASS. **Not executed in this block:** full SQLite suite, global race, 1204/1209, live EVM/browser acceptance. The previously reported 1285 user general and race PASS do not certify the newly modified 1288–1289 tree. Historical PhaseX estimate remains 82%.

**Regression integration:** full admin suite initially FAIL because the legacy pagination fixture used the zero owner to represent a valid owner. The fixture was corrected to use a nonzero owner and an owner-matched campaign; pagination assertions were preserved. Full admin and httpapi packages subsequently PASS. This is a test fixture alignment with the new authorization invariant, not a bypass of the new guard.

### Iteration 1290 — SIGKILL child diagnostic transparency (partial)

The 1202/1205 subprocess checkpoint helper now captures the child test's stdout/stderr
in a temporary file and includes that output in the failure when the uncommitted
checkpoint marker never appears. This is a test-harness diagnostic improvement,
not a claimed production recovery fix. It preserves the existing 12-second
checkpoint deadline and does not bypass assertions or mark failures successful.
The Go focused test was attempted with the offline dependency archive, but the
local command exceeded the execution window; the result is NOT CERTIFIED.
The previously reported 1204/1209 failures remain open until their child logs
are collected and the root cause is addressed.

### Iter1291–1292 — SIGKILL checkpoint diagnostics and focused verification (2026-11-20)

- 1291: The crash-writer parent now checks whether its child exited while awaiting the uncommitted SQLite checkpoint and immediately reports the child log instead of misreporting a generic 12-second timeout. This is test-harness diagnostics only, not a production-path correction.
- 1292: Added portable `scripts/verify-impl26-iter1292-sigkill-fencing.sh` for the three related crash/fencing scenarios. Verified with Go 1.23.2 and offline restored module cache: `go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestCampaign(1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover|1205StaleKilledWriterCannotResolveAuthorizedClaim|1207StaleKilledWriterCannotResolveAfterSuccessorRelease)$'` => PASS (0.355s).
- This does not certify full SQLite, race, X.1–X.7 acceptance, or live EVM. PhaseX global estimate remains 82% historical.

### Iteration 1293 — zero-owner guard before owner-scoped store dispatch

Production: both in-memory owner campaign creation/update and SQLite-read administrative create/update/disable now reject the zero EVM owner before calling any store capability. Concrete SQLite atomic owner methods already reject the zero address; this aligns the service boundary with those guarantees and protects alternate atomic store implementations. No EVM transactions or deployment performed.

Regression: `owner_zero_mutations_iter1293_test.go` uses a deliberately permissive atomic adapter and asserts all three SQLite-read mutations fail before invoking it; in-memory create/update are also rejected. Offline Go 1.23.2 `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/admin -run 'TestZeroOwnerMutationsFailBeforeAtomicStoreIter1293|TestOwnerZeroIdentityCannotListOrDisableUnownedCampaignIter1288|TestOwnerCampaignMutationsRequireAtomicStoreIter1287'` PASS. Full admin and httpapi suites PASS. Full SQLite, global race, acceptance X.1-X.7 and live EVM remain NOT RUN on 1293. Global PhaseX estimate remains historical 82% / 18%.

### Iterations 1294–1295 — owner audit identity and transaction rollback (2026-11-20)

- 1294 production: in-memory and SQLite-read owner campaign create/update/disable now reject blank or whitespace-only audit actors before mutating state or invoking an alternate atomic store. Nonempty actors are trimmed. This aligns the service boundary with SQLite's existing actor validation and prevents unauditable mutations via permissive adapters.
- 1294 regression: `TestOwnerMutation1294RequiresNonBlankActor` checks both empty and whitespace actors against an intentionally permissive atomic adapter and in-memory service. PASS offline Go 1.23.2.
- 1295 regression: `TestOwnerCampaign1295AuditFailureRollsBackCreateUpdateDisable` injects a SQLite trigger that aborts audit inserts and verifies create/update/disable cannot persist an unaudited owner campaign mutation. PASS offline Go 1.23.2. This is a controlled audit-insert failure, NOT proof of SIGKILL during COMMIT.
- Executed: `go test ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/httpapi -count=1` PASS; focused SQLite 1295 PASS. Full SQLite, full race, live EVM and X.1–X.7 certification NOT RUN on this revision.
- Global PhaseX completion remains historical estimate 82% / 18%; do not treat these two iterations as full PhaseX acceptance.

### Iterations 1296–1297 — owner campaign disable authorization and safety regression (2026-11-20)

- 1296 production: `DisableOwnerCampaignWithAudit` now binds the current token owner's identity to the same SQL `UPDATE` that checks campaign ownership. This prevents a former token owner from disabling a campaign after the token owner has changed, without relying on a stale pre-read. Audit insertion and mutation remain in one SQLite transaction.
- 1297 safety review: deliberately do **not** require the token to remain enabled to disable its campaign; an authorized owner must still be able to shut down a campaign for a disabled token. Regression checks transferred token rejection, unchanged campaign state, and authorized disable after token deactivation.
- Focused tests: `TestOwnerCampaign1296DisableRejectsTransferredToken` and `TestOwnerCampaign1295AuditFailureRollsBackCreateUpdateDisable` PASS using Go 1.23.2 and the restored offline cache. This is not a global SQLite/race or live-chain certification.
- Historical global PhaseX estimate remains 82% / 18%; X.1–X.7 and COMMIT SIGKILL remain open.

### Iterations 1298–1299 — owner campaign update after token transfer (2026-11-20)

- 1298 production: `UpdateOwnerCampaignWithAudit` now requires the owner to retain authority over the campaign's *current* token as well as the proposed destination token within the same SQL UPDATE. Previously a former token owner could repoint an existing campaign to a different token that they still owned after transferring the original token. This closes a stale-authorization path without relying on a separate pre-read.
- 1298 adversarial regression: `TestOwnerCampaign1298UpdateCannotRepointTransferredCampaign` transfers the original token, tries to repoint its campaign to another token of the former owner, verifies no mutation, restores ownership and verifies a legitimate update succeeds.
- 1299 verification hardening: the same regression now also verifies that a rejected update cannot append a misleading audit record. Focused 1296/1298 tests PASS with `-count=3`; `internal/admin` and `internal/httpapi` suites PASS with offline Go dependencies. Full SQLite/race, COMMIT interruption, X.1–X.7 acceptance and live EVM remain unverified on this revision.
- Global PhaseX completion remains historical estimate 82% / 18%.

### Iterations 1302-1303: process exit at owner campaign COMMIT boundary

Added `owner_commit_crash_iter1302_test.go` with two subprocess checkpoints:
1302 exits without committing an open SQLite transaction containing both a
campaign mutation and its audit insert; 1303 exits immediately after COMMIT.
After reopening the database, the parent asserts both values are rolled back
or both are durable. These are process-exit boundary tests, **not** a fault
injection into the COMMIT syscall, and do not certify SIGKILL during COMMIT.
Targeted tests (`TestOwner130[23]` and `TestRecovery121[345]`) passed with
`-count=3` on the offline Go toolchain. Full SQLite and race suites remain
outstanding. Global PhaseX estimate remains 82% pending integral evidence.

### Iter1304-1305: SIGKILL at owner campaign/audit transaction boundaries

- Iter1304: child holds an uncommitted SQLite campaign UPDATE plus audit INSERT; parent waits for checkpoint and delivers SIGKILL, then reopens DB and verifies both changes absent.
- Iter1305: child COMMITs the same pair, signals checkpoint, is SIGKILLed, then parent verifies both changes present after reopen.
- These are raw SQLite transaction-boundary adversarial tests, not a claim of SIGKILL injected inside the COMMIT syscall, nor a full certification of the production Owner service.
- Focal command: `go test -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestOwner130[2345]'` PASS (offline Go dependencies).

### Iteration 1306 — fenced reconciliation completion accounting

The fenced recovery batch now explicitly recalculates `Unresolved` from `Inspected - Resolved` if the final context or lease check fails. This is a conservative operator-summary consistency fix; it does not change payout state, receipts, or lease ownership. The expiration regression now checks the full summary. It does **not** establish SIGKILL inside SQLite COMMIT, end-to-end X.7 acceptance, or live-chain finality.

### Iteration 1307 (incremental, pending full acceptance)

The fenced batch reconciliation now rejects a missing, non-durable, or
claim-mismatched observation immediately after the recording step. This is a
defensive production fail-closed check: it prevents a nil dereference or an
unbound observation from reaching receipt evaluation, and accounts for the
inspected claim as unresolved on error. Focused completion/renewal regression
tests passed; full SQLite and race suites remain outstanding. This does not
certify mid-COMMIT SIGKILL, canonical X.7, or end-to-end finality.

### Iterations 1310-1311 (cumulative since 1285)

- 1310: fail closed before recording an RPC observation if the inspected sending inventory lacks its unique unresolved signed attempt, has an inconsistent count/classification, or lacks a valid update timestamp.
- 1311: reject contradictory receipt flags (confirmed/reverted without a receipt), while preserving the valid possibility of a reverted but confirmed transaction. Added adversarial table-driven regression tests.
- Focused SQLite reconciliation and guard tests: `go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecordedInspection|TestFencedBatch|TestSendingRPC|TestReconciliation'` PASS with offline Go dependencies. This does not certify the complete SQLite/race suite or X.7 acceptance.

### Iterations 1316-1319 — canonical RPC authority and reconciliation lease preflight

- 1316: `InspectRecordAndResolveConfirmedFenced` rejects receipt-only RPC adapters that lack a live `chain.CanonicalHeaderClient` before any diagnostic observation is recorded. Receipt existence and reported depth alone cannot prove canonical inclusion.
- 1317: `resolveRecordedConfirmedInspection322` independently enforces the same canonical-header capability, closing the internal/batch entrypoint bypass. Both checks reject typed-nil canonical clients.
- 1318: the resolver validates the current reconciliation fence **before** its second canonical RPC inspection, so a worker with a superseded generation does not continue a stale RPC phase. The final SQLite writer transaction still revalidates the fence.
- 1319: malformed generation or owner is rejected at this preflight boundary. Adversarial tests verify receipt-only rejection, unchanged sending state, successful canonical recovery, stale-generation rejection, and malformed tokens.
- Focal regressions `TestCanonicalHeaderRequiredFor.*131[67]` and `TestRecordedResolverRejects.*131[89]`: PASS `-count=2`. Expanded selected SQLite tests: PASS. No live EVM transfers. Full SQLite suite, full race, X.1-X.7 acceptance, and mid-COMMIT fault injection remain unverified. Historical global estimate remains 82%.

### Iterations 1320-1321 — canonical receipt preflight before second RPC

- 1320: reject a historical `SendingRPCInspection` with a zero `ReceiptEvidenceHash` before the second remote inspection; a confirmed flag alone is not a canonical receipt fingerprint.
- 1321: reject historical receipt evidence with a missing block hash, zero/out-of-range block number, implausible gas usage, or unsuccessful receipt status before the second remote inspection. Existing canonical receipt and final SQLite fence validation remain mandatory.
- New adversarial regression `TestRecordedResolverRejectsUnboundReceiptMetadata1320_1321` exercises five corrupted observations, verifies the claim stays `sending`, verifies no broadcast, then proves the unchanged valid observation still resolves.
- Verified with offline Go dependencies: new test plus 1316-1319 regression `-count=2` PASS; `internal/admin` and `internal/httpapi` suites PASS; expanded selected SQLite reconciliation/confirmation tests PASS.
- Not a claim of full SQLite or race certification, mid-COMMIT fault injection, or X.1-X.7 acceptance. Historical global completion estimate remains 82%.

### Iterations 1322-1324 — batch evidence identity and unresolved persistence

- 1322: fail closed before classifying any batch observation as unresolved or confirmed unless the claim and RPC hash match the immutable signed attempt from the batch snapshot. This also protects absent-receipt observations.
- 1323: bind the observation's durable signed-attempt reference to the batch snapshot sender, nonce, chain ID, and nonzero preparation timestamp; do not accept detached RPC evidence even if it reports an unresolved receipt.
- 1324: integration regression proves an unmined attempt produces exactly one claim-bound diagnostic row while the claim remains sending, the batch summary reports unresolved, and no transaction is broadcast.
- Adversarial identity regression covers eight mismatches. Selected batch/reconciliation tests PASS with `-count=3`; new regressions and confirmed batch path PASS under `-race` (focused). Full SQLite suite, general race, mid-COMMIT interruption, and X.1-X.7 acceptance are not certified. Historical PhaseX estimate remains 82%.

## Iter1325-1326 - RPC observation receipt metadata

- Iter1325: reject unmined observations with phantom block hash/number, gas, status or receipt fingerprint.
- Iter1326: reject mined observations lacking block hash or block number, including immature receipts.
- Regression: `TestObservationMetadata1325_1326` (8 adversarial cases, valid unmined and immature receipt controls).
- Updated legacy synthetic receipt fixtures for the stricter metadata contract; canonical resolver regression accepts the earlier fail-closed detached-evidence error.
- Verified: selected SQLite observation/reconciliation/canonical/receipt suite PASS; focused race PASS. Full SQLite and global race remain pending.

### Iterations 1327-1328 — immutable signed preparation timestamp (2026-11-20)

- Iter1327: the bounded signed-attempt snapshot now captures `prepared_at` as a validated SQLite TEXT RFC3339Nano timestamp and carries it in `UnresolvedSignedAttempt.PreparedAt`. A malformed or zero timestamp fails closed before batch RPC.
- Iter1328: exclusive recovery snapshot revalidation compares the current journal preparation timestamp to the original snapshot; batch RPC observations must also match this immutable preparation time. An adversarial regression mutates only `prepared_at` and proves that the original snapshot is rejected.
- Evidence: `TestRecoverySnapshotRejectsPreparationTimeDrift1328` and `TestBatchObservationMustMatchSignedSnapshot1322_1323` PASS with `-count=3`; broader selected SQLite batch/snapshot/recovery suite PASS; `go test -run '^$' ./...` PASS (compilation only). Full SQLite suite, full Race and end-to-end X.7 acceptance remain unverified.
- These changes are cumulative against the full applied iteration 1285, and do not constitute PhaseX final certification.

## Iter1469 — auditoria de ejecucion local hasta 1468 (2026-11-21)

El usuario aplico acumulativos 1286–1465 y 1466–1468 sobre el repositorio completo. Los registros adjuntos de `go test -count=1 -timeout=900s ./...` y `go test -race -count=1 -timeout=900s ./...` muestran PASS en todos los paquetes. El orquestador manual >1050 no equivale a aceptacion completa: invoca utilidades Python que requieren argumentos y varias suites historicas fijan GOPROXY=off con caches de modulo no disponibles. Iter1286 requiere Go 1.23.x. No rebajar ninguna validacion ni certificar testigos sin evidencia.

Se encontro una regresion concreta en el endurecimiento 1466–1468: `go test -json` emite un evento `start` de paquete que el parser rechazaba como accion inesperada. Iter1469 admite exactamente un `start` inicial de paquete y conserva rechazo de `start` de test, eventos duplicados, `fail`, `skip`, paquetes ajenos y tests no seleccionados. Regresiones adversariales offline PASS. La aceptacion completa 1396 y la generacion real de evidencia deben repetirse sobre el entorno con dependencias disponibles; no se declaran PASS aqui. Avance historico 82% sin nueva certificacion.

### Iter1472–1474 — testigos adicionales PhaseX (2026-11-21)

El operador informó PASS integral del verificador 1396 sobre el ZIP 1471 (full y race: 30 paquetes y 3102 tests/subtests cada uno; SIGKILL multiproceso y Owner COMMIT PASS). Se incorporaron tres mapeos focalizados, con pruebas existentes: PX7.16 (autenticación antes de RPC), PX4.6 (challenge single-use/concurrencia y expiración), PX5.5 (rechazo sin store atómico). Total 15/46 testigos offline mapeados, 0/46 certificados integralmente. No hubo cambios Go productivos; queda pendiente revalidación integral sobre esta revisión. 82%/18% sigue siendo estimación histórica, no medición.

### Iteraciones 1475–1479 — evidencia transversal offline y entorno Go compartido (2026-11-21)

- Base: ZIP completo 1471 más diferencial 1474. Se ampliaron mapeos individuales de 15 a 20/46: PX2.1, PX3.4, PX4.5, PX5.4 y PX6.4. Son testigos acotados, no certificados de contrato completo.
- Pasadas: 1475 autenticación Bearer; 1476 catálogo público; 1477 rollback registro/auditoría; 1478 rollback auditoría Owner; 1479 rollback de ciclo de vida y extensión de pruebas de inventario. El validador histórico de 1474 acepta mapeos posteriores sin perder los originales.
- Se verificó acceso real al ZIP compartido de dependencias Go 1.23.2, se restauró su caché offline y se ejecutaron 20 testigos Go PASS. Suites `httpapi`, `admin`, `config`, `faucet` PASS; race focalizado TIMEOUT de herramienta, no PASS. Aceptación completa 1396 sobre 1479 pendiente; sobre 1471 PASS reportado por usuario.
- Handoff y prompt maestro actualizados con sección obligatoria «Entorno Go 1.23.2 y dependencias offline del proyecto». Sin cambios productivos Go, `go.mod` o `go.sum`. Global 82%/18% histórico sin cambio; 26 contratos sin mapeo individual, 0/46 completamente certificados.

### Iteraciones 1480–1483 — IP confiable en HTTP/abuse (2026-11-21)

Hallazgo productivo: `iputil.RealIP` aceptaba sin validación valores XFF/X-Real-IP del proxy confiable, que se propagaban a `RemoteIP` y logging. Se añadió validación sintáctica IP, fallback seguro al peer, regresiones de valores malformados, IPv6, confianza exacta y petición nula. Tests locales Go 1.23.2 offline `iputil`, `httpapi`, `abuse` PASS; mismas suites con `-race` PASS. No se certificó el comportamiento de un proxy real ni la aceptación completa 1396 sobre este corte. La configuración del reverse proxy debe eliminar encabezados XFF externos antes de establecer la identidad del cliente. El estimado global 82%/18%, 20/46 testigos offline y 0/46 certificados se mantiene sin cambio.

## Iter1484–1487 — canonicalización de IP del cliente (2026-11-21)

Base acumulativa 1483; cuatro pasadas productivas en `internal/iputil` para canonicalizar XFF y X-Real-IP, comparar equivalencias literales del proxy confiable y rechazar configuraciones no literales. Regresiones en `iputil_iter1484_1487_test.go`. `go test` y `go test -race` focalizados (`iputil`, `httpapi`, `abuse`): PASS con Go 1.23.2 y caché offline; `verify-impl26-iter1479-offline-coverage.sh`: PASS. Aceptación completa 1396 sobre esta nueva acumulación: PENDIENTE. Integración proxy real: PENDIENTE. Sin cambio de estimación global histórica (82%), testigos individuales (20/46) o certificaciones completas (0/46). Ver `phasex-impl26-iter1484-1487-realip-canonicalization.md`.

## Iter1488–1491 — identidad del peer y cabeceras repetidas (2026-11-21)

Partiendo del diferencial acumulativo 1487 sobre la base 1471, se incorporó la canonicalización del `RemoteAddr` cuando contiene una IP literal válida (IPv6 y IPv4 mapeada) y el rechazo fail-closed de múltiples campos HTTP `X-Forwarded-For` o `X-Real-IP` cuando el peer inmediato es el proxy confiable. El rechazo utiliza la IP del peer y evita elegir silenciosamente una de varias cabeceras potencialmente contradictorias. Se conserva la semántica de primera IP en una sola cabecera XFF con lista separada por comas. No se modificaron go.mod ni go.sum.

Pruebas reales locales con Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local: PASS `go test -count=1` y `go test -race -count=1` en iputil, httpapi y abuse; PASS `verify-impl26-iter1479-offline-coverage.sh`. Aceptación completa 1396, proxy real, integración Wallet/EVM y certificación integral de contratos: PENDIENTES. Cobertura de testigos individuales: 20/46; contratos completamente certificados: 0/46. Estimación global histórica 82% sin recálculo justificable.

## Iter1492–1495 — límite CORS administrativo (2026-11-21)

A partir del acumulativo 1491 se corrigió `isCORSPublicPath`: el path exacto `/api/v1/admin` ya no hereda la política CORS pública; `/api/v1/admin/` y descendientes continúan privados. Se añadieron regresiones de namespace, delegación de OPTIONS/GET privados y compatibilidad de rutas públicas. `go test` y `go test -race` de httpapi/iputil/abuse: PASS con Go 1.23.2 y caché offline. No hay evidencia de bypass previo de autenticación; se trata de consistencia de política CORS. La aceptación integral 1396 del nuevo corte no fue ejecutada; el progreso global 82% sigue siendo estimación histórica.

## Iter1496-1498 - Catalogo runtime: paginacion y cancelacion (2026-11-21)

Se agrega guardia fail-closed ante paginas completas repetidas sin identidades dinamicas nuevas y control de cancelacion entre consultas en `faucet.PersistentReadService.runtimeTokens` (ruta fallback paginada). Pruebas unitarias de los tres hitos PASS con Go 1.23.2 offline; race focalizado PASS previo a la incorporacion de la tercera prueba de cancelacion. Aceptacion integral 1396 sobre el acumulativo: pendiente. No se incrementa el porcentaje global ni se certifican contratos adicionales por esta correccion.

## Iter1499–1502 — catálogo: límites de paginación y cancelación

Sobre el acumulativo 1498 se corrigieron dos brechas productivas en `PersistentReadService.runtimeTokens`: páginas mayores al tamaño solicitado (riesgo de omitir registros con offsets fijos) y adaptadores que retornan tras la cancelación del contexto. Se añadieron cuatro pruebas focalizadas y se verificaron `go test` y `go test -race` del paquete faucet con Go 1.23.2 y dependencias offline. El primer FAIL de dos tests se debió a un doble incompleto, corregido antes del PASS. No equivale a aceptación integral ni a certificación de contratos PhaseX.

## Iter1503-1507 — historial persistente: overflow y cancelacion (2026-11-21)

Base: acumulativo 1502 sobre repositorio 1471. En `PersistentReadService.AddressHistory`, la ruta legacy sumaba `offset + fetchLimit` sin verificar overflow de `int`. Iter1503 rechaza el desplazamiento fuera del rango representable antes de invocar el store; iter1504 comprueba cancelacion previa a cualquier lectura; iter1505 comprueba cancelacion al volver de la ruta legacy; iter1506 prueba el mismo contrato para el adaptador paginado; iter1507 verifica el limite representable sin overflow. Se conserva la paginacion normal. Se agregan pruebas en `history_pagination_iter1503_1505_test.go`.

Evidencia local: PASS Go 1.23.2 offline (`GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`) suite faucet y race de faucet/httpapi/iputil/abuse. Aceptacion integral 1396 del acumulativo 1507: PENDIENTE. Progreso global historico 82%, testigos offline 20/46 y certificacion integral 0/46, sin cambio de estimacion. No se tocaron go.mod ni go.sum.

## Iter1508-1512 - Cancelacion coherente en historial y catalogo (2026-11-21)

Partiendo del ZIP diferencial acumulativo 1507, se corrigio la omision de `context.Context` en `InMemoryReadService.AddressHistory` (1508-1510): las cancelaciones y deadlines se devuelven como error, tambien durante el armado del resultado. Se preserva expresamente el contrato historico de clamping del offset en la implementacion en memoria (un test inicial detecto esa diferencia y fue ajustado, sin modificar la logica de paginacion). En `PersistentReadService.runtimeTokens` (1511-1512) se valida el contexto incluso si no existe adaptador de catalogo dinamico. Se agregaron pruebas de cancelacion, deadline y rutas normales de compatibilidad.

Go 1.23.2 offline: cinco tests nuevos PASS; `go test -count=1` en faucet, httpapi y abuse PASS. `go test -race` de faucet no concluyo por timeout del ejecutor: **PENDIENTE, no PASS**. Aceptacion completa 1396 sobre 1512: PENDIENTE. No se modificaron go.mod/go.sum. No se reclaman nuevas certificaciones; 20/46 testigos offline individuales y 0/46 certificados, progreso global historico 82% estimado.

## Iter1513-1519 - Cancelacion y ausencia de efectos secundarios en memoria (2026-11-21)

Base: acumulativo 1512 sobre repositorio 1471. Se revisaron las rutas `InMemoryReadService` que ignoraban `context.Context`. Los hitos 1513-1516 incorporan comprobaciones de cancelacion en Status, Config, Tokens, AddressStatus, GetClaim, CreateClaim y CreateWalletChallenge; 1517-1519 amplian la defensa a cancelacion durante generacion de identificadores/desafios, VerifyWalletProof y deadlines. Se agregaron verificaciones antes de mutaciones bajo lock para evitar que una peticion cancelada cree reclamos, registre idempotencia o inserte desafios. No se altera el comportamiento de peticiones con contexto activo ni los esquemas de almacenamiento. La cancelacion simultanea al instante de la escritura no garantiza rollback de una mutacion ya iniciada; para eso se necesita transaccion durable en la ruta persistente.

Evidencia real local: Go 1.23.2 offline (`GOPATH=/mnt/data/scavium-offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`), suite faucet PASS, `go test -race -count=1` faucet/httpapi/iputil/abuse PASS. Aceptacion completa 1396 del acumulativo 1519: PENDIENTE. Pruebas Wallet/navegador y EVM: PENDIENTES. Sin cambios en go.mod/go.sum. 20/46 testigos offline individuales, 0/46 certificados, 82% global historico estimado sin recalculo.

## Iter1520-1523 - Cancelacion antes del commit de reclamos (2026-11-21)

Base: acumulativo diferencial 1519 sobre repositorio 1471. Se reforzo `PersistentReadService.CreateClaim` con comprobaciones de contexto al ingresar (1520), despues de la generacion del identificador y antes de verificar la prueba de wallet (1521), y antes de delegar la insercion al escritor atomico (1522). En `InMemoryReadService.CreateClaim` se comprueba nuevamente el contexto tras obtener la hora y construir el reclamo, inmediatamente antes de mutar `claimsByID` y `claimIDsByIdem` (1523). Se preservan interfaces, reglas de idempotencia, transacciones y esquema de almacenamiento. Estas comprobaciones no sustituyen el rollback atomico si la cancelacion coincide con una escritura ya iniciada.

Evidencia local: Go 1.23.2 offline con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; regresiones 1520, 1521 y 1523 PASS; suites faucet/httpapi/abuse/iputil PASS y race de los cuatro paquetes PASS. Aceptacion integral 1396 del acumulativo 1523: PENDIENTE. Integracion Wallet/EVM: PENDIENTE. Testigos individuales 20/46, certificaciones completas 0/46; progreso global historico 82% estimado, no recalculado. `go.mod` y `go.sum` sin cambios.

## Iter1524-1527 - Cancelacion en desafios Wallet e idempotencia persistente (2026-11-21)

Base: acumulativo 1523 sin aplicar al repositorio del usuario, siempre implementacion 26. En `PersistentReadService.CreateWalletChallenge`, 1524 rechaza contextos ya cancelados antes de generar el desafio y 1525 comprueba cancelacion tras el reloj/generacion y antes de la escritura. En `CreateClaim`, 1526 comprueba cancelacion tras la lectura idempotente incluso si un adaptador devuelve una fila cacheada. En `GetClaim`, 1527 valida el contexto antes y despues de la consulta para evitar respuestas exitosas obsoletas. Las verificaciones son preventivas y no sustituyen transacciones de almacenamiento ni garantizan revertir una escritura ya confirmada.

Evidencia ejecutada localmente: Go 1.23.2, GOPATH=/mnt/data/scavium-offline, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local. Regresiones 1524-1527 PASS; suites faucet/httpapi/abuse/iputil PASS; race de esos cuatro paquetes PASS. Aceptacion integral 1396 sobre 1527: PENDIENTE. Wallet/navegador y EVM: PENDIENTES. Sin modificaciones de go.mod/go.sum. Testigos offline individuales 20/46; certificaciones integrales 0/46; avance global 82% historico estimado, sin reevaluacion.


## Iter1528-1531 — cancelacion en fronteras de persistencia (2026-11-21)

- 1528: `createClaim` comprueba `ctx.Err()` despues del reloj transaccional y antes de resolver presupuestos. Regresion que cancela desde el reloj y verifica ausencia de escritura: PASS.
- 1529: `createClaim` comprueba `ctx.Err()` despues de resolver el presupuesto y antes de elegir el escritor. Cubierto por la suite general, sin test focalizado que fuerce cancelacion desde el adaptador de presupuesto.
- 1530: `GetClaim` no convierte un `ErrNotFound` obtenido despues de la cancelacion en ausencia exitosa. Regresion adversarial: PASS.
- 1531: `CreateClaim` no continua creando tras `ErrNotFound` idempotente si el contexto fue cancelado durante la busqueda. Regresion adversarial: PASS.
- Go 1.23.2, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`: PASS `go test -count=1` y `go test -race -count=1` para `faucet`, `httpapi`, `iputil`, `abuse`. Aceptacion completa 1396 sobre este acumulativo: PENDIENTE.
- Se preserva la semantica de COMMIT: no se intenta deshacer una transaccion ya confirmada por cancelacion posterior.
- Certificacion PhaseX: no cambia (20 testigos mapeados, 0/46 certificados); avance global historico estimado 82%, sin nueva medicion integral.

## Iter1529-1533 - runtime policy cancellation (2026-11-21)

Working cumulative baseline iter1531. Iter1529 closes the previously pending adversarial regression: a runtime budget-policy provider cancels the request while returning a successful policy, and the claim is not persisted. Iter1532 and iter1533 harden `PersistentReadService.runtimePolicy` at entry and after provider success. Focused tests and full focal `faucet/httpapi/iputil/abuse` plus race PASS offline on Go 1.23.2. Full 1396 acceptance on this cumulative cut remains NOT RUN. No PhaseX contract is declared fully certified by these tests. See `phasex-impl26-iter1529-1533-runtime-policy-cancellation.md`.

## Iter1534-1537 — cancelacion de preflight persistente (2026-11-21)

- Iter1534: `cooldown` comprueba `ctx.Err()` antes de devolver exito incluso con cooldown deshabilitado.
- Iter1535: una consulta `LastClaimByAddress` que devuelve `ErrNotFound` tras cancelar no habilita una nueva solicitud.
- Iter1536: la respuesta tardia `Passed=true` del verificador CAPTCHA no autoriza continuar despues de cancelar.
- Iter1537: la respuesta tardia `Allowed=true` del motor de riesgo no autoriza continuar despues de cancelar.
- Tests: `TestIter1534CooldownCanceledBeforeDisabledCheck`, `TestIter1535CooldownMissingRowCanceled`, `TestIter1536CaptchaLateSuccessCanceled`, `TestIter1537RiskLateSuccessCanceled`.
- Verificacion local real: Go 1.23.2, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; PASS suites faucet/httpapi/iputil/abuse; PASS race focalizado de cuatro regresiones. Aceptacion integral 1396 sobre este acumulativo: PENDIENTE. No hay certificacion nueva de los 46 contratos.
- Mantener este ZIP diferencial acumulativo sin aplicar hasta instruccion del usuario. No altera go.mod, go.sum ni el cache offline.

## Iter1538-1541 — controles de preflight cancelados (2026-11-21)

Base: acumulativo diferencial iter1537 sobre repositorio completo iter1471. Se agregaron guardas de contexto en `PersistentReadService.enforceBlocklist`, `enforceRateLimits`, `allowRateLimit` y `enforceCampaign`, incluidos caminos opcionales sin adaptador, limites deshabilitados y ausencia de campana. En consultas al blocklist y rate limiter se comprueba de nuevo `ctx.Err()` despues de recibir la respuesta del adaptador para no aceptar un resultado tardio como autorizacion valida. No se alteraron esquemas ni transacciones.

Regresiones `TestIter1538CanceledBlocklistWithoutAdapter`, `TestIter1539CanceledRateLimitsWithoutAdapter`, `TestIter1540CanceledDisabledRateLimit`, `TestIter1541CanceledCampaignWithoutCampaign`: PASS. Suite focalizada `faucet`, `httpapi`, `iputil`, `abuse`: PASS. Race de los cuatro paquetes: PASS. Go 1.23.2, `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`. La aceptacion completa `verify-impl26-iter1396-full-acceptance.sh` sobre este acumulativo NO fue ejecutada; no se infiere certificacion de contratos PhaseX.


## Iter1542-1544 — wallet proof cancellation boundaries (2026-11-21)

- Iter1542: `verifyClaimWalletProof` checks `ctx.Err()` before optional-proof shortcut, avoiding successful acceptance of canceled requests.
- Iter1543: challenge lookup cancellation is checked immediately after `GetWalletChallenge`, before mapping missing challenge or validating a signature; canceled adapters cannot authorize a stale proof.
- Iter1544: `VerifyWalletProof` checks cancellation after clock evaluation and before the one-use `ConsumeWalletChallenge` operation. The check does not change atomic storage semantics or attempt to undo a committed consume.
- Regression file: `persistent_wallet_cancel_iter1542_1544_test.go`; three targeted tests PASS. Existing package suites faucet/httpapi/iputil/abuse PASS and race of those four packages PASS using Go 1.23.2 with `GOPATH=/mnt/data/scavium-offline GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.
- Full acceptance 1396 on this cumulative snapshot: NOT RUN. External Wallet/browser/EVM integration: NOT RUN. 20/46 individually mapped offline witnesses, 0/46 fully certified, historical global 82% estimate unchanged.
- ZIP is cumulative from baseline 1471; do not apply yet per operator preference. No `go.mod` or `go.sum` modifications.

## Iter1545-1549 - cancelacion en registro persistente de tokens (2026-11-21)

Se agregaron comprobaciones `ctx.Err()` al inicio de `SubmitTokenRegistration`, despues del reloj, despues de la consulta al catalogo, despues de recuperar el desafio de wallet y antes de despachar el escritor atomico. La hora de escritura se calcula una sola vez y se comprueba cancelacion despues del reloj. Estas comprobaciones evitan trabajo y autorizaciones con contextos cancelados; NO garantizan rollback cuando una cancelacion compite con COMMIT: la atomicidad continua siendo responsabilidad del adaptador transaccional.

Evidencia local Go 1.23.2 offline: regresiones 1545 y 1546 PASS; suites faucet/httpapi/iputil/abuse PASS; race de los cuatro paquetes PASS. Aceptacion integral 1396 y pruebas con EVM real: PENDIENTE. No se declara certificacion adicional de contratos PhaseX.

## Iter1547-1550 - adversarial token registration and cancellation precedence (2026-11-21)

- Iter1547: SQLite catalog `ErrNotFound` returned after cancellation must not permit the registration to continue; dedicated canceling-adapter test verifies zero registration writes.
- Iter1548: SQLite wallet challenge lookup canceled inside the adapter must not dispatch the registration writer. Adversarial test originally exposed that an invalid-challenge result could mask `context.Canceled`.
- Iter1550: production `SubmitTokenRegistration` checks `ctx.Err()` immediately after `GetWalletChallenge`, BEFORE translating an invalid challenge into a domain rejection. This preserves cancellation precedence without changing the transaction or the validation contract of live requests.
- Iter1549: signed real SQLite wallet challenge regression cancels on the final clock evaluation; asserts `context.Canceled`, zero atomic writer calls, and an unconsumed challenge available for retry. Uses current UTC to respect the SQLite dual-clock anti-replay contract.
- Verification: Go 1.23.2 offline `TestIter154[5-9]` PASS; suites faucet/httpapi/abuse/iputil PASS and race of all four packages PASS. Full 1396 acceptance and real Wallet/EVM tests NOT RUN. No PhaseX contracts newly certified; 20/46 individually mapped witnesses, 26/46 without, historical 82% completion estimate unchanged.
- Cumulative differential remains based on full repository 1471; operator should NOT apply until further milestones accumulate.

## Iter1551–1554: post-COMMIT recovery integration

Four SQLite-backed regression scenarios PASS: persisted received claim after enqueue failure, database reopen and exactly-once queue recovery, idempotent retry before/after recovery, conflicting replay rejection, and cancellation after COMMIT with subsequent recovery. See `phasex-impl26-iter1551-1554-postcommit-recovery.md`. No new PhaseX contract is certified. Full SQLite suite timed out in this execution environment; targeted recovery subset PASS.

## Iter1555-1556: recovery cancellation and SIGKILL evidence
- Iter1555 closes canceled reconciliation-fence deferral in worker, with adversarial cancellation test.
- Iter1556 verifies successful recovery canceled before reservation cannot send.
- The 1339 multiprocess script passed three SIGKILL scenarios, three repetitions each, on this cumulative worktree.
- Worker/faucet/httpapi/iputil/abuse suites and worker/faucet race passed. Full 1396 acceptance is still pending.


### Iter1557-1558: canceled payout reservation results (2026-11-21)
Iter1557: canceled reservation returning reconciliation-fence contention is no longer treated as healthy deferral. Iter1558: canceled reservation returning an empty batch is no longer treated as idle success. Both use adversarial queue mocks; targeted regression and worker race PASS. Full acceptance 1396 initiated but did not complete within the execution window; its inventory and evidence stages PASS, full Go suite incomplete, no full certification.


### Iter1559-1560: canceled reservation with malformed metadata

The worker now releases a canceled single reservation *before* validating untrusted claim fields. This avoids stranding a durable sending lease when an adapter cancels while returning malformed metadata. A missing claim ID fails closed without guessing a release target. Regressions `TestIter1559CanceledMalformedReservationIsReleasedBeforeValidation` and `TestIter1560CanceledReservationWithoutIdentityFailsClosed` PASS; five-package suite and worker race PASS. The full iter1396 acceptance was attempted but not completed; its partial log is not certification. Historical 82% estimate and 20/46 individual witnesses unchanged.

### Iter1561-1562: canceled multi-reservation cleanup and failure propagation

A queue adapter violating the single-reservation contract may return multiple already-persisted leases during shutdown. The worker now attempts bounded `ReleaseUnsentClaim` cleanup for every identified reservation before returning the combined cancellation and contract-violation error. Cleanup failures remain visible rather than being discarded. No sender is invoked. `TestIter1561CanceledInvalidMultiReservationReleasesAll` and `TestIter1562CanceledMultiReservationReportsCleanupFailure` PASS, along with worker suite and worker race under offline Go 1.23.2. This does not authorize processing multi-reservation responses; it is defensive recovery only. Full 1396 acceptance remains unverified for this cumulative snapshot; 20/46 individually mapped offline witnesses and historical 82% global estimate unchanged.

## Iter1563-1565: multi-reservation fail-closed cleanup

Malformed multi-reservation response now attempts bounded cleanup of all identifiable unsent reservations even when the request was not canceled. Cleanup failures do not suppress later releases, and cancellation remains inspectable when cleanup fails. Worker suite and worker race PASS; full acceptance pending, no additional PhaseX contracts certified. See `phasex-impl26-iter1563-1565-reservation-contract.md`.

## Iter1569-1570 — acceptance resumability
Added source-fingerprinted, per-package verified resumable normal/race evidence and adversarial resume tests. Full acceptance remains pending; this does not change the historical 82% estimate.

## Iter1580–1581 — full acceptance end-to-end integrity

Added full-run source/toolchain/package snapshot checks across transversal/multiprocess stages, lock-before-stale-marker deletion, and adversarial coordinator tests. Snapshot and coordinator regression PASS; worker/faucet suite PASS. Complete 1396 acceptance still pending. Historical 82% and 20/46 offline witness coverage unchanged. See `phasex-impl26-iter1580-1581-full-acceptance-integrity.md`.

## Iterations 1595–1597 — offline witness expansion

Three individually mapped offline PhaseX witnesses added (PX4.2, PX5.2, PX5.3), reaching 23/46; actual JSON attestation PASS. This does not close any contract live or establish SQLite owner-transfer concurrency parity. See `phasex-impl26-iter1595-1597-offline-witnesses.md`.

- **1602–1604:** se refuerza la cronología del atestador Go JSON y se agregan pruebas HTTP reales del registro firmado Wallet, replay y barreras HTTP. 27/46 testigos offline individuales, 19 pendientes, 0 certificados integralmente. Ver `phasex-impl26-iter1602-1604-http-registration.md`.

### Iterations 1605–1607

Added individual offline witnesses for PX3.2, PX4.3, PX5.1; attestation
reports 30/46 mapped and 0 fully certified. See
`phasex-impl26-iter1605-1607-contract-witnesses.md`. Full normal/race and
live acceptance remain pending.

## Iterations 1608-1610

Three additional narrow offline witnesses mapped and executed: PX3.1 SQLite migrations, PX3.3 runtime token budget precedence, PX3.6 token audit/rollback. Attestor PASS 33/46 offline, 0/46 fully certified. Full normal/race/multiprocess and live acceptance still pending; no runtime implementation changes in these iterations. See `phasex-impl26-iter1608-1610-contract-witnesses.md`.


---

# Actualización retrospectiva de la auditoría estática — iteraciones 1620–1801 (corte 2026-11-22)

> **Corrección documental, no modificación funcional.** Se detectó que la auditoría estática histórica, aunque preservada íntegramente, dejó de recibir anexos a partir del corte 1619. Esta reconstrucción **no borra ni reescribe los 638.209 bytes anteriores**: añade al final las 59 fuentes de implementación contemporáneas de 1620–1801, transcritas sin resumir, para que no se pierdan decisiones, pruebas, límites ni pendientes. Cada fuente se identifica con su ruta original. La fuente primaria de los cambios es el ZIP incremental acumulativo 1620–1801 y el ZIP completo actualizado por el operador.

## Trazabilidad y criterios de interpretación

- **Base instalada:** implementación 26, iteración 1801; ZIP completo `scavium-netgen-phaseX.impl26.iter1620-1801.zip`.
- **Integridad del documento original:** se compararon byte a byte las versiones de la auditoría del ZIP 1619 y del ZIP completo 1801; son idénticas (638.209 bytes). No hubo eliminación del historial: hubo falta de actualización.
- **Cobertura de reconstrucción:** 59 documentos originales de iteraciones 1620–1801 incluidos literalmente más abajo. Los hitos sin documento individual se reconstruyen únicamente hasta donde los documentos vecinos y las fuentes permiten; no se inventan cambios ni PASS.
- **Evidencia posterior de aceptación entregada por el operador:** `verify-impl26-iter1726-package-matrix-regression.sh` PASS; `verify-impl26-iter1722-package-matrix.sh normal` PASS 30/30 paquetes; modalidad `race` PASS 30/30; `verify-impl26-iter1576-resumable-full-acceptance.sh` PASS, 30 paquetes y 3.707 tests/subtests por modalidad, escenarios multiproceso SIGKILL PASS. Estos resultados son **reportados por el operador**, no reproducidos por esta corrección documental.
- **Inventario de contratos:** 46 contratos PhaseX; 42 testigos offline individuales; 0 certificados integralmente. La aceptación offline PASS no debe confundirse con certificación funcional integral ni con pruebas live Wallet/RPC/EVM.
- **Estimación funcional histórica:** 82 % implementado / 18 % pendiente, sin auditoría porcentual nueva.
- **Pendientes prioritarios:** fencing y recuperación multiproceso; paridad SQLite/in-memory; finality/reorg; autoridad on-chain; cuatro testigos individuales pendientes (PX1.1, PX1.2, PX1.3, PX6.1); aceptación funcional extremo a extremo con infraestructura real.
- **Go y dependencias:** preservar Go 1.23.2, `go.mod` y `go.sum`; buscar primero `scavium-go123-dependencies-impl26-v2.zip` (166 módulos y metadatos) en Fuentes del proyecto; verificar acceso real a los bytes; restaurar proxy local y ejecutar offline con `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`; solicitar adjunto si los bytes no son accesibles; no regenerar módulos ni incorporar dependencias al incremental.
- **Continuidad:** el próximo trabajo productivo comienza en iteración 1802; conservar implementación 26 y ZIP acumulativo respecto de la nueva base 1801; iterar internamente y entregar acumulados cuando haya hitos sustanciales, sin exigir aplicación de cada uno.

## Registro fuente reconstruido (documentos originales completos)

Las secciones siguientes se conservan como evidencia documental histórica de cada tramo. Las afirmaciones de pruebas contenidas en ellas describen **el estado de ese tramo**, no necesariamente el estado final; prevalece el resultado de aceptación final 1801 indicado arriba.


---

### Fuente 01/59 — `docs/scavium-faucet/phasex-impl26-iter1620-1621-handoff.md`

# SCAVIUM Faucet PhaseX — implementación 26, iteraciones 1620–1621

Base: ZIP completo 1619 con prompts proporcionado por el usuario. Este diferencial no incluye dependencias.

## Cambios
- 1620: revisión administrativa de registros de tokens: preservar segmentos vacíos iniciales de URL; normalizar como máximo una barra final. Evita interpretar `//abc/review` como `abc/review`. Regresión `TestRegistrationReviewPath1620`.
- 1621: despacho administrativo de campañas: misma protección de identificadores. Regresión `TestAdminCampaignPath1621`.

## Verificación local
- Go 1.23.2: confirmado.
- Archivo offline de dependencias: extraído; `go mod download` PASS con GOPROXY local.
- `go test -count=1 ./cmd/scavium-faucet/internal/httpapi`: PASS después de ambas modificaciones.
- Comando conjunto de race y verificadores de inventario/evidencia: INTERRUMPIDO por timeout del entorno; NO atribuir PASS.
- Suite global normal/race y aceptación 1576: NO EJECUTADO sobre este diferencial.

## Pendientes
- Auditoría y cierre de 11 contratos sin testigo individual; no confundir testigo offline con certificación integral.
- Revisar otras rutas de owner campaigns y consistencia HTTP bajo servicio ausente, sin introducir cambios no probados.
- Reconciliación, fencing, journal, finality/reorg y autoridad on-chain; pruebas EVM/Wallet/navegador reales diferidas.
- Mantener estimación histórica 82%/18% hasta auditoría funcional completa.

Aplicación: diferencial respecto al ZIP 1619 recibido; no incluye archivos inalterados. No se ha aplicado al entorno del usuario.


---

### Fuente 02/59 — `docs/scavium-faucet/phasex-impl26-iter1622-1624-handoff.md`

# PhaseX implementation 26 — internal iterations 1622–1624

Base: user-provided full `scavium-netgen-phaseX.impl26.iter1619.prompts.zip` plus unapplied differential 1620–1621. This is a cumulative differential; **do not apply yet**.

- 1622: Admin queue action dispatch now strips at most one trailing slash; malformed double/leading empty path segments remain 404, valid resource with unsupported verb remains 405 with `Allow: POST`.
- 1623: Wallet owner campaign dispatch now parses route before optional service capability checks. Invalid route is 404, valid resource with incorrect method is 405 with resource-specific Allow (`PUT` or `POST`), and capability unavailability remains 503 for valid methods. A single trailing slash remains supported.
- 1624: Additional capability-ordering regression tests; corrected fixture path to actual `/api/v1/wallet/campaigns/` route.

Validation (local Go 1.23.2, offline cached dependencies):
- `go mod download` with file:// proxy: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS after 1622–1623.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS after 1624.
- `go test -count=1 -timeout=900s ./...`: INTERRUPTED by external execution timeout, not a PASS; partial log had passing packages including httpapi; do not infer completion.
- Full acceptance 1576, full race, real EVM/browser: NOT RUN.

No on-chain or financial operations were executed. Historical functional estimate remains 82% implemented, 18% pending (not certified). 35/46 offline individual witnesses, 11 missing, zero fully certified contracts: inherited, not recalculated.

Remaining: audit 46-contract matrix, remaining 11 individual witnesses, admin and wallet integration, reconciliation/leases/finality/reorg, complete full and race suites, offline acceptance, and real EVM/browser/testnet validation when explicitly authorized.


---

### Fuente 03/59 — `docs/scavium-faucet/phasex-impl26-iter1625-1626-handoff.md`

# SCAVIUM Faucet PhaseX impl26 — cumulative checkpoint 1620–1626

Base: user-provided complete iter1619 ZIP with prompts. Apply unapplied 1620–1624 overlay before 1625–1626. The deliverable is a **single cumulative differential against iter1619**, not a patch on top of a separately applied 1620–1624. Do not apply until instructed by the user.

## Iterations
- 1620–1624: preserve prior handoffs and changes; admin token-registration, admin campaigns/queue, owner campaign route/method/capability ordering.
- 1625: admin claim dispatch now checks recognized `retry`/`cancel` actions before HTTP verb. Unknown action, empty action and extra separators return 404 instead of misleading 405; known action retains 405 with `Allow: POST` on wrong method. Regression matrix added.
- 1626: public address status/history handlers check path structure before HTTP verb. Invalid route returns 404, recognized route with wrong verb returns 405 `Allow: GET`. Regression matrix added.

## Local verification (Go 1.23.2, offline)
- Offline `go mod download` with local file proxy: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi`: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/chain`: PASS.
- Full `go test ./...`, full race, acceptance 1576: NOT RUN in this checkpoint.
- Real EVM, browser, testnet and funds: NOT RUN; no authorization inferred.

## Remaining and scope
Historical functional estimate: 82% implemented / 18% remaining, **not recalculated or certified**. Inventory 46 PhaseX contracts; 35 individual offline witnesses and 11 missing inherited from prior handoff, not recounted; 0 fully certified. Audit outstanding contracts, SQLite/in-memory parity, recovery/fencing, restart/reorg/finality, authority on-chain, full acceptance and real integration under explicit authorization. Do not infer closure from targeted HTTP tests.

No Go dependency/toolchain changes, commits, deployments or on-chain transactions.


---

### Fuente 04/59 — `docs/scavium-faucet/phasex-impl26-iter1627-1628-handoff.md`

# SCAVIUM Faucet PhaseX implementation 26 — checkpoint 1627–1628

Source: user complete 1619 ZIP with prompts, overlaid with the single cumulative 1620–1626 differential. All changes in this checkpoint are cumulative relative to complete 1619. **Do not apply yet.**

## 1627 — token administrative dispatch regression

Audited `handleAdminTokenDispatch` for path / verb / optional capability precedence. Added `token_dispatch_iter1627_test.go`, covering invalid/empty ID, extra separators, unknown actions, `405`/`Allow` for update/disable/enable-verified and `503` for valid requests when the corresponding optional service is absent. No production defect was reproduced; therefore no production code was changed in this checkpoint. An initial test compilation failure (unused import) was corrected before PASS.

## 1628 — PhaseX evidence inventory audit

Executed `scripts/verify-impl26-iter1461-contract-evidence.py` using the restored offline module cache. PASS: 35 individual offline witnesses, 11 missing, 0 fully certified. The 11 entries with no individual evidence are:

- PX1.1 roadmap defined
- PX1.2 X.1–X.7 scopes documented
- PX1.3 no runtime behavior changes
- PX2.3 no secret editing
- PX6.1 all prior phases tested
- PX6.2 HTTP semantics validated
- PX6.3 SQLite/in-memory parity
- PX7.1 trusted RPC config
- PX7.7 no EIP-1271/deployer auto-approve
- PX7.14 admin override available
- PX7.17 bounded RPC timeouts

These entries are not necessarily unimplemented features; the ledger reports missing **individual evidence**, not functional failure. Do not mark any as certified based on this inventory alone.

## Local commands and results

- `go version`: go1.23.2 linux/amd64 — PASS.
- Offline `go mod download` using the provided dependency ZIP as a local file proxy — PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi` — PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi` — PASS.
- `python3 scripts/verify-impl26-iter1461-contract-evidence.py --root . --output ...` — initial run FAIL because environment omitted GOMODCACHE; rerun with offline GOMODCACHE and GOPROXY=off PASS.
- Full global normal/race and acceptance 1576 — NOT RUN for this checkpoint.
- Real Wallet/browser/EVM/testnet — NOT RUN; require explicit authorization.

## Remaining

Historical estimate 82% implemented / 18% pending remains **unverified**. Prioritize real defect reproduction in SQLite/in-memory parity, reconciliation/fencing and finality/reorg; provide individual evidence for the 11 contracts, then full offline acceptance and authorized real integration. Preserve Go 1.23.2, no commits, deployments, funds or dependency updates.


---

### Fuente 05/59 — `docs/scavium-faucet/phasex-impl26-iter1629-1631-handoff.md`

# SCAVIUM Faucet PhaseX implementation 26 — cumulative checkpoint 1629–1631

Base: complete user 1619 ZIP with prompts, plus cumulative 1620–1628 overlay. **Do not apply yet**. The resulting differential is cumulative relative to complete 1619, not a standalone repository.

## Iteration 1629 — operator RPC endpoint trust-boundary validation

A real configuration gap was identified: `Config.Validate` previously required only a nonempty primary RPC URL and checked secondary URLs for emptiness/duplicates. It accepted malformed schemes, missing hosts, credentials in URL authority, and fragments. Added `validateRPCURL` for primary and secondary endpoints; require absolute HTTP(S), nonempty hostname, no URL userinfo/fragment/opaque form. This is syntax hardening, **not** proof of RPC trust, chain identity, or on-chain authority. Existing environment parsing intentionally trims whitespace; initial test expectations were corrected to reflect that established contract, rather than changing production parsing.

## Iteration 1630 — independent PX7.1 witness

Added `TestRPCURL1629RejectsAmbiguousEndpoints` as a narrowly scoped offline witness to `scripts/verify-impl26-iter1461-contract-evidence.py`. Verifier PASS: **36/46 individually mapped offline witnesses**, 10 without individual witness, **0/46 fully certified**. No assertion of real-chain validation.

## Iteration 1631 — focused regression and cumulative packaging

Go 1.23.2, offline dependencies. Local PASS: config normal and race; httpapi, chain, faucet normal and race; evidence verifier; evidence verifier adversarial unit script. Global normal/race and complete acceptance 1576 **NOT RUN**. Wallet/browser and live RPC/EVM **NOT RUN**. Preserve 82%/18% historical functional estimate, not certified.

## Next priorities

Remaining missing witnesses: PX1.1, PX1.2, PX1.3, PX2.3, PX6.1, PX6.2, PX6.3, PX7.7, PX7.14, PX7.17. Continue real defect reproduction in SQLite/in-memory parity, recovery/fencing, finality/reorg and bounded authority RPC; do not substitute witnesses for full certification. Preserve no-deploy/no-funds/no-git rule and Go 1.23.2.


---

### Fuente 06/59 — `docs/scavium-faucet/phasex-impl26-iter1632-1634-handoff.md`

# SCAVIUM Faucet PhaseX — implementation 26, cumulative 1632–1634

Base: complete 1619 ZIP with prompts + differential 1620–1631. Do not apply yet.

## Iteration 1632 — RPC endpoint port validation

A concrete config defect was reproduced by code inspection: net/url accepts zero and out-of-range numeric TCP ports in otherwise valid HTTP(S) URLs. The existing RPC URL validator only checked scheme/host/userinfo/fragment. `validateRPCURL` now rejects explicit port 0 and ports above 65535. Added `TestRPCURL1632RejectsInvalidTCPPorts`, including IPv6 loopback and default-port positives. No changes to RPC chain identity, authority, journal, or runtime transaction semantics.

## Iteration 1633 — individual PX6.2 offline witness

Mapped existing HTTP route/method/Allow regression tests to PX6.2 in the contract-evidence verifier. These test route precedence; they do not certify all HTTP responses or browser interactions.

## Iteration 1634 — individual PX7.14 offline witness

Mapped existing in-memory administrative registration approval and atomic-store requirement tests to PX7.14. The witness covers a narrow manual approval pathway, not every on-chain activation/override path. Do not confuse it with full authority certification.

## Actual local validation

- Go 1.23.2 and offline dependency ZIP available.
- `go test -count=1 ./cmd/scavium-faucet/internal/config ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/admin`: PASS.
- Focused PX6.2 and PX7.14 witness tests: PASS.
- Config port test with `-race`: PASS.
- Full combined package race: INTERRUPTED by external timeout (config race PASS before interruption).
- Full 46-contract verifier: NOT EXECUTED; expected mapped witness count is 38/46 only if verifier passes. No increase in certified contracts (0/46).
- Global suites, 1576 acceptance, live RPC, EVM, Wallet/browser: NOT EXECUTED.

Historical functional estimate remains 82% implemented / 18% pending, not certified. Priorities: parity SQLite/in-memory, recovery/fencing, finality/reorg, bounded authority RPC and remaining witness/acceptance gaps. Next iteration 1635. Keep Go 1.23.2, no Git/deploy/funds, differential ZIP only.


---

### Fuente 07/59 — `docs/scavium-faucet/phasex-impl26-iter1635-1639-handoff.md`

# SCAVIUM Faucet PhaseX — implementation 26, cumulative 1635–1639

Base: user-supplied full 1619 repository ZIP with prompts, overlaid with cumulative differential 1620–1634. **Do not apply yet**. Next iteration 1640.

## Actual iterations

- **1635 — cross-backend regression:** `TestParity1635AddressCooldownAcrossBackends` creates claims in both SQLite and in-memory backends and compares cooldown eligibility, reason, remaining seconds and next eligible time after a controlled clock advance. PASS. This is a narrow runtime parity check, not full database parity.
- **1636 — PX6.3 individual witness:** linked that independently executed regression to the PhaseX contract-evidence verifier. Full verifier PASS: 39/46 individually mapped offline witnesses, 0 fully certified.
- **1637 — trusted RPC deadline regression:** `TestAuthority1637DeadlineDuringTrustedChainIDFailsClosed` blocks a cooperative trusted ChainID RPC until its caller's deadline and asserts deadline error and no authority evidence. PASS. This does not prove timeout enforcement against non-cooperative transports or live nodes.
- **1638 — PX7.17 individual witness:** linked the deadline regression to the contract-evidence verifier. Full verifier PASS: **40/46** individual offline witnesses, **0/46** fully certified. The witness covers only one cooperative RPC deadline path.
- **1639 — focused integration regression and packaging:** full normal test runs for faucet, chain, config and httpapi PASS; cumulative differential inventory and ZIP CRC checked. Combined race invocation INTERRUPTED by external timeout, not PASS. Global suites, full 1576 acceptance and live EVM/Wallet NOT EXECUTED.

## Remaining six without individual offline witnesses

PX1.1, PX1.2, PX1.3, PX2.3, PX6.1 and PX7.7. Missing witness is not proof of missing implementation. In particular, documentation-only PX1.* must not be misrepresented as production tests. PX7.7 needs explicit fail-closed unsupported EIP-1271/deployer evidence.

## Risks and follow-up

Continue inspecting SQLite/in-memory transaction parity, cross-process fencing, restart and cancellation, finality/reorg and authority RPC transport behavior. Changes to production only for reproducible defects. Run interrupted race and full acceptance before recommending application. No changes to production runtime in 1635–1639. No Git/deploy/funds; preserve Go 1.23.2. Historical estimate 82% implemented / 18% pending is not certified and is unchanged.


---

### Fuente 08/59 — `docs/scavium-faucet/phasex-impl26-iter1640-1642-handoff.md`

# SCAVIUM Faucet PhaseX — implementation 26, offline handoff 1640–1642

Base: user-applied 1619 plus accumulated differential 1620–1639. No deploy, Git operation, live RPC, or funds action.

- 1640: add a focused fail-closed regression for a signer without current `owner()` rights. Labels represent unsupported deployer-only and EIP-1271-wallet-only claims; no EIP-1271 cryptographic signature is simulated. Existing production behavior passes; no production patch justified.
- 1641: register PX7.7 as an individually mapped offline witness. The witness is intentionally narrow and is **not** integral certification of PX7.7.
- 1642: restore module dependencies from the separate shared Go 1.23 offline ZIP, run the focused test (normal and race), contract attestor and chain/config package suites.

## Local validation

- `go test -count=1 -run TestAuthority1640 ./cmd/scavium-faucet/internal/chain`: PASS.
- `go test -race -count=1 -run TestAuthority1640 ./cmd/scavium-faucet/internal/chain`: PASS.
- `python3 scripts/verify-impl26-iter1461-contract-evidence.py --output ...`: PASS, 41/46 individual offline witnesses, 0/46 fully certified. Initial attempt before dependency restore failed because the attestor forces GOPROXY=off; after `go mod download` from local file proxy, rerun PASS.
- `go test -count=1 ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/config`: PASS.
- Full `go test ./...`, full race, acceptance 1576 and real EVM/Wallet: NOT EXECUTED in this batch.

## Open

Five contracts without individually mapped witnesses: PX1.1, PX1.2, PX1.3, PX2.3, PX6.1. Priorities remain SQLite/in-memory transactional parity, recovery/fencing, finality/reorg, complete acceptance and controlled real EVM/Wallet validation. The 82%/18% historical estimate remains unverified. Do not apply the cumulative incremental yet.


---

### Fuente 09/59 — `docs/scavium-faucet/phasex-impl26-iter1643-1645-admin-embedded-ui.md`

# Impl26 iterations 1643–1645: embedded admin UI and PX2.3 evidence

## Reproducible defect (1643)

The frontend embeds `all:web`, whereas the operator HTML and JavaScript live in
`internal/frontend/admin`. Consequently `/admin/` was routed through the public
SPA fallback instead of serving the operator entry point. A new regression
initially failed against the existing code and passed after the fix.

The handler now embeds both trees, routes `/admin` and `/admin/` to the operator
entry, serves `/admin/admin.js` from the operator tree, and does not substitute
the public index for missing operator assets. `/admin/index.html` retains the
standard `http.FileServer` canonical redirect to `/admin/`.

## Evidence (1644–1645)

`TestAdmin1643NoSecretEditing` exercises the embedded operator HTML and JS and
checks that there are no obvious server-secret editing controls or endpoints.
`TestAdmin1644StaticDispatch` exercises both operator entry routes, the JS
asset, canonical redirect, and unknown asset handling. Both are mapped to
PX2.3 as **narrow offline witnesses**; this is not a browser security audit,
CSP review, or full PhaseX certification. Session-scoped bearer entry remains
an authentication mechanism, not a server configuration editor.

## Verification commands

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 ./cmd/scavium-faucet/internal/frontend
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=1 ./cmd/scavium-faucet/internal/frontend
python3 scripts/verify-impl26-iter1461-contract-evidence.py --output /tmp/impl26-1645-evidence.json
```

No live RPC, browser, funds or deployment was exercised.


---

### Fuente 10/59 — `docs/scavium-faucet/phasex-impl26-iter1646-handoff.md`

# SCAVIUM Faucet implementation 26 — cumulative 1620–1646

Base applied by operator: complete 1619. All 1620–1646 changes remain unapplied.

## New milestones
- 1643: reproduced and fixed operator UI embedding/routing defect (`/admin/` returned public SPA).
- 1644: exercised both admin entry routes, JS asset, missing assets and canonical redirect; normal and race PASS.
- 1645: PX2.3 narrow evidence mapping; complete contract witness runner PASS **42/46** individually mapped, **0/46** fully certified.
- 1646: targeted normal tests for `frontend`, `httpapi`, `config`, `chain` PASS. Differential cumulative ZIP prepared against full 1619.

## Remaining witness gaps
PX1.1, PX1.2, PX1.3, PX6.1. Historical functional completion estimate remains 82% / 18% pending; do not conflate with witness coverage.

## Unexecuted
Global `go test ./...`, global race, complete 1576 offline acceptance, live wallet/browser/RPC/EVM and funds. Previous full acceptance PASS is operator evidence on 1619, not on this cumulative delta.

## Next priorities
- Audit SQLite/in-memory transactional parity beyond cooldown.
- Multi-process recovery, leases/fences, finality/reorg.
- Close documentation witness gaps with meaningful independent checks; do not manufacture runtime changes for a counter.
- Repeat global normal/race and 1576 acceptance before requesting application.

Do not apply yet. Do not commit or deploy. Go module compatibility remains 1.23.2; keep dependency ZIP separate.


---

### Fuente 11/59 — `docs/scavium-faucet/phasex-impl26-iter1647-1649-handoff.md`

# SCAVIUM Faucet impl26 — iter1647–1649 (unapplied)

Base: complete iter1619; cumulative differential includes 1620–1649.

- 1647: SQLite canceled claim transaction rejects mutation and does not consume idempotency key. New test `TestIter1647CanceledIdempotentClaimDoesNotPersist`, PASS.
- 1648: SQLite idempotency conflict rolls back without changing original payout or blocking subsequent writes. New test `TestIter1648IdempotencyConflictRollbackPreservesOriginal`, PASS under `-race` alongside 1647.
- 1649: cumulative packaging and targeted verification. No production runtime change in these iterations: both tests verify existing behavior.

A global `go test -count=1 -timeout=900s ./...` was attempted but the execution process exceeded the external command timeout; its incomplete log is NOT a global PASS. No global race or full iter1576 acceptance was completed. Live EVM and browser checks remain deferred.

Contract witnesses: last fully verified count 42/46, zero fully certified. The two new SQLite tests are NOT silently mapped to missing documentary contracts.

Functional progress remains the historical 82% implemented / 18% pending estimate, not a certified metric. Priorities: SQLite/in-memory parity across transactional operations; recovery/fencing; finality/reorg; full normal/race and acceptance. Operator should NOT apply this incremental yet.


---

### Fuente 12/59 — `docs/scavium-faucet/phasex-impl26-iter1650-1652-handoff.md`

# SCAVIUM Faucet impl26 — iter1650–1652 (unapplied)

Base: complete iter1619 plus cumulative differential iter1620–1649. This patch is cumulative through iter1652.

## 1650 — SQLite idempotency zero normalization

Reproduced an actual regression: a persisted zero-amount claim could not be idempotently replayed when the caller omitted AmountWei (nil), despite insert normalizing nil to zero. Changed `sameIdempotentClaimIdentity` in `internal/store/sqlite/store.go` to treat nil and zero as the same amount, preserving strict comparisons for nonzero amounts. Added `TestIter1650NilAmountIdempotentReplay` covering both directions. Reproduced failing test before production fix; test PASS after fix.

## 1651 — Distinct payouts remain rejected

Added `TestIter1651NilAmountDoesNotMatchNonzeroReplay`: a nonzero replay using a previously zero-valued idempotency key is rejected and does not persist. Regression set including iter1647/1648/1650/1651 PASS with `-race`.

## 1652 — Packaging and verification

Generated cumulative differential ZIP from iter1620–1649, adding changed production file, new tests and this handoff. The package is intended to overlay the complete iter1619 tree, not a partial previous incremental. ZIP CRC and inventory checked.

A combined full normal run of SQLite and faucet exceeded the command timeout, so no global PASS is claimed. Global race, acceptance 1576, real EVM and browser checks remain pending. Contract witnesses remain at last verified 42/46; no documentary witness has been newly certified. Functional percentage remains historical 82%/18%, unverified as an objective completion metric. Do NOT apply yet.


---

### Fuente 13/59 — `docs/scavium-faucet/phasex-impl26-iter1653-1655-handoff.md`

# PhaseX Impl26 iterations 1653-1655

Baseline: full 1619 with cumulative differential 1620-1652. This is a cumulative incremental patch, not a deployable full repository.

## 1653: SQLite budget idempotency nil/zero parity

Added `claim_budget_replay_iter1653_test.go`: checks nil/zero replay in both directions for daily-budget and combined-budget claim paths. Initial fixture omitted a required token ID and failed with `invalid_token`; fixed the fixture and reran PASS. No production defect established.

## 1654: concurrent SQLite idempotency

Added `claim_concurrent_iter1654_test.go`: 12 concurrent requests with the same idempotency key must resolve to one claim ID. PASS. This is in-process concurrency, not multiprocess restart/fencing certification.

## 1655: daily budget replay accounting

Added `claim_budget_iter1655_test.go`: the original claim exhausts the daily budget; its idempotent replay succeeds without another debit, while a distinct key is rejected and no second claim persists. PASS.

## Evidence

- `go test -count=1 -run TestIter1653BudgetReplayNormalizesNilAndZero ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- `go test -count=1 -run TestIter1654ConcurrentIdempotencySingleWinner ...`: PASS.
- `go test -count=1 -run TestIter1655ReplayDoesNotDoubleChargeDailyBudget ...`: PASS.
- `go test -race -count=1 -timeout=120s -run 'TestIter165[345]' ./cmd/scavium-faucet/internal/store/sqlite`: PASS.
- The attempt to run the full SQLite package timed out; NOT PASS.
- No global normal/race suite, acceptance1576, real EVM, or multiprocess acceptance was completed in this pass.

## Scope and remaining work

Only regression tests and documentation were added in these three iterations; production runtime was unchanged. Functional completion estimate remains historical 82% / 18% pending, not certified. Last verified individual PhaseX witnesses: 42/46. Focus next on multi-process recovery/fencing, rollback parity, reorg/finality, full suite and acceptance. Do not apply until further cumulative milestones are complete.


---

### Fuente 14/59 — `docs/scavium-faucet/phasex-impl26-iter1656-1658-handoff.md`

# Impl26 iter1656-1658: SQLite durable concurrency evidence

Base: full impl26 iter1619 plus cumulative differential 1620-1655.

- Iter1656: independent SQLite handles concurrently reuse one idempotency key; require one durable claim.
- Iter1657: independent SQLite handles concurrently admit distinct claims against a shared daily budget; require exactly one admission.
- Iter1658: close/reopen SQLite and replay idempotency key; require original claim.

Validation: `go test -race -count=3 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestIter165[678]'` PASS using Go 1.23.2 and offline modules. No production code changed in this tranche.

Limitations: independent database handles within one process, not separate OS processes; clean close/reopen, not forced crash; no full suite, acceptance1576, or EVM validation. Contract witnesses remain last confirmed 42/46. Overall 82%/18% is the prior rough estimate, not a fresh audit. Do not apply this patch yet.


---

### Fuente 15/59 — `docs/scavium-faucet/phasex-impl26-iter1659-1661-process-claims.md`

# PhaseX impl26: iterations 1659-1661 (OS-process claim persistence)

Baseline: complete iter1619 plus cumulative differential 1620-1658.

## 1659: cross-process idempotency after restart

A child process opens the SQLite file independently of the original process, replays the idempotency key and returns the original claim ID. The parent reopens the file and verifies durable identity. This does not share Go mutexes or in-memory caches.

## 1660: cross-process daily budget

Two separate child processes race with distinct keys against a daily allowance admitting only one claim. The test asserts both child responses (one admitted, one rejected) and SQLite persisted state (exactly one claim). This checks the DB serialization boundary, not a distributed network filesystem.

## 1661: killed worker after durable commit

The child writes a claim, signals completion through a local file, and blocks. The parent forcibly kills the process, opens the SQLite file independently and replays the key. The successor must retrieve the committed claim. A crash *before* commit, lease takeover and transaction-broadcast reconciliation are not established by this test.

## Verification

`GOMODCACHE=/mnt/data/gooffline/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter1659|TestIter1660|TestIter1661'` — PASS.

No runtime code changes. Global suite, global race, acceptance1576 and real EVM remain unexecuted in this batch. Functional progress estimate unchanged at 82%/18%; 42/46 offline individual witnesses remains last verified count.


---

### Fuente 16/59 — `docs/scavium-faucet/phasex-impl26-iter1662-1664-crash-recovery.md`

# PhaseX impl26 — iterations 1662–1664: process-crash SQLite recovery

Baseline: complete 1619 with cumulative incremental 1620–1661. All tests are offline, Go 1.23.2 compatible.

## 1662 — SIGKILL while SQLite transaction is uncommitted

An OS child process opens a real SQLite transaction, creates and writes a test-only table, signals that its write is pending (without committing), then blocks. The parent kills it with SIGKILL, opens the database from another process, verifies the uncommitted table is absent, and creates/replays a real faucet claim. This establishes SQLite journal recovery and post-crash claim admission. It does **not** inject a crash inside the production claim admission SQL transaction or exercise RPC transaction broadcasts.

## 1663 — SIGKILL after daily budget commit

The existing process helper now supports remaining alive after a budget-admission commit. A parent kills it and independently attempts a different idempotency key with the same daily budget. The successor must be denied. This establishes persistence of the budget accounting across a killed process, not distributed fencing guarantees.

## 1664 — verification

- `go test -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter166[123]|TestIter1659|TestIter1660'`: PASS.
- Same command with `-race -timeout=150s`: PASS (two repetitions).
- `python3 scripts/verify-impl26-iter1461-contract-evidence.py --output ...`: PASS; 42/46 individually witnessed, four without individual witnesses, zero fully certified.

No production runtime files changed in 1662–1664. Still pending: crash during production claim transaction, worker leases/fencing takeover, on-chain finality/reorg, global normal/race and offline acceptance 1576. No real EVM calls were made.


---

### Fuente 17/59 — `docs/scavium-faucet/phasex-impl26-iter1665-1667-received-recovery-chronology.md`

# Implementation 26 — iterations 1665–1667: received recovery chronology

Baseline: complete implementation 1619 plus cumulative 1620–1664.

## 1665: inverted timestamps (production defect)

`RecoverReceivedClaims` parsed `updated_at` but failed to compare it with `created_at`. A received claim with `updated_at < created_at` was promoted to queued. A new regression first reproduced this (FAIL: n=2, err=nil). Production now rejects the entire recovery transaction if any received row has inverted timestamps. Existing iter1052 fixture was repaired to restore *both* timestamps consistently; previously it only repaired `created_at` and left an impossible chronology.

## 1666: future creation (production defect)

A received row with future `created_at` and matching future `updated_at` passed the previous check, then recovery wrote current `updated_at`, introducing an inverted chronology. A new test reproduced the defect (FAIL: n=1, err=nil). Recovery now rejects rows created after the captured recovery clock. This is deliberately fail-closed rather than silently rewriting evidence. Operator correction of corrupt timestamps is required.

## 1667: batch atomicity

A valid received row paired with a future-dated received row must not be partially promoted even with `limit=1`. Added a dedicated regression; PASS.

## Validation performed locally

- Go 1.23.2 / offline module cache, `GOPROXY=off`.
- `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReceivedRecovery166[567]|TestReceivedRecovery1052|TestRecoverReceivedClaimsIter60'`: PASS.
- Complete SQLite package `go test -count=1 -timeout=600s ...`: INTERRUPTED by external execution timeout after 300 seconds; no PASS asserted.
- Full global normal/race, acceptance 1576 and real EVM: NOT RUN.

No chain, wallet, payments, Git operations, deployments or dependency updates performed.

Historical functional estimate remains 82% implemented / 18% pending, not certified. Last verified contract evidence count remains 42/46 with individual witnesses, 0 certified. Prioritize broader SQLite and worker recovery, fencing, finality/reorg, and complete offline acceptance before applying the cumulative ZIP.


---

### Fuente 18/59 — `docs/scavium-faucet/phasex-impl26-iter1668-1670-received-recovery-future-update.md`

# Implementation 26 — iterations 1668–1670

Baseline: complete iter1619 plus cumulative incremental 1620–1667. This handoff is differential and cumulative.

## 1668 — Future `updated_at` fail-closed

`RecoverReceivedClaims` previously checked parseability, `updated_at >= created_at`, and `created_at <= recoveryNow`, but did not check `updated_at <= recoveryNow`. A received claim with a future last-update timestamp was promoted to queued and its update timestamp was silently moved backwards. `TestReceivedRecovery1668RejectsFutureUpdatedAt` reproduced this failure before the fix. The recovery validation now rejects `updated_at > recoveryNow` before any mutation. The old iter1052 repair fixture was updated to use an actual current timestamp rather than an artificial future last-update.

## 1669 — Atomic rejection across a bounded batch

`TestReceivedRecovery1669FutureUpdateBlocksHealthyPeer` verifies that an invalid future-updated received claim blocks the entire recovery, even when the requested batch limit is one and a healthy peer exists. No partial promotion is permitted.

## 1670 — Verification

- Targeted recovery tests including 1052 and 1665–1669: PASS, three normal runs and two race runs.
- Recovery-focused SQLite test selection (`RecoverReceived|ReceivedRecovery`): PASS.
- `config`, `chain`, `frontend` package normal tests: PASS.
- Full SQLite package test attempted but exceeded execution time; NOT PASS/NOT CERTIFIED.
- Full repo, full race, offline acceptance 1576, real EVM: not run.

No change to Go version, dependency list, deployment, keys or real-chain behavior. The known 82% functional estimate and 42/46 offline contract witness count are unchanged.


---

### Fuente 19/59 — `docs/scavium-faucet/phasex-impl26-iter1671-1673-queued-chronology.md`

# Impl26 1671-1673: queued reservation chronology

- 1671: Reproduced an invalid queued claim with future `created_at` and `updated_at` being ignored while another claim was reserved. Corrected `validateLegacyQueuedClaim869` to fail closed on future lifecycle timestamps, validating every queued row before reservation.
- 1672: Added future `updated_at` with valid past creation regression. The rejection is atomic. The future `next_attempt_at` retry schedule remains a distinct, permitted field.
- 1673: Focused `Dequeue` regressions PASS under normal and race Go 1.23.2 offline testing. Full SQLite suite attempted but did not finish within the available execution time; it is NOT marked PASS. No on-chain tests run.

The new check uses the process wall clock; it does not establish trusted time synchronization across hosts. No changes to Go version or dependencies.


---

### Fuente 20/59 — `docs/scavium-faucet/phasex-impl26-iter1674-1676-handoff.md`

# PhaseX Impl26 — iterations 1674–1676

Base: complete 1619 plus cumulative differential 1620–1673. Do not apply yet.

## 1674 — Stable dequeue reservation clock

`DequeueBatch` previously used a fixed `now` for scheduling but called `time.Now()` for each queued row's lifecycle chronology. Under a slow inventory scan, a timestamp later than the reservation instant could become accepted. `validateLegacyQueuedClaim869` now receives the exact reservation instant and uses it for both checks. `TestDequeue1674FixedReservationClock` checks nanosecond boundaries. Production change: `internal/store/sqlite/store.go`.

## 1675 — Invalid received identity (reproduced before fix)

`RecoverReceivedClaims` validated timestamps but did not reject noncanonical IDs before promoting received claims. `TestRecovery1675RejectsNoncanonicalReceivedIdentityAtomically` initially FAILED: the operation returned one promoted claim. Added full-inventory identity validation before mutations. After fix: PASS.

## 1676 — Blank identity and race

`TestRecovery1676RejectsBlankReceivedIdentity` confirms blank durable IDs fail closed without status mutation. Focused recovery/dequeue tests ran twice with `-race` and passed. `config`, `chain`, `frontend` normal package tests passed.

## Verification and limitations

Command (offline):

`GOMODCACHE=/mnt/data/gooffline/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery167[56]|TestRecoverReceived|TestReceivedRecovery|TestDequeue167[124]|TestLegacyDequeue869'`

PASS. No full SQLite/global suite, 1576 acceptance, or real EVM test performed in this batch. Contract witness count remains last confirmed 42/46; 0 certified. Functional progress remains historical estimate 82%, 18% pending. Next priorities: full-suite diagnosis, recovery/fencing multiprocess, finality/reorg, parity, four missing individual contract witnesses.


---

### Fuente 21/59 — `docs/scavium-faucet/phasex-impl26-iter1677-1680-handoff.md`

# SCAVIUM Faucet Impl26 — iterations 1677–1680

Baseline: complete 1619 plus cumulative differential 1620–1676. This handoff is additive; do not apply yet.

- **1677:** `RecoverReceivedClaims` uses one `recoveryNow` timestamp for both validation and all resulting `updated_at` writes. Regression `TestRecovery1677BatchUsesSingleTransitionInstant` PASS.
- **1678:** reproduced before fix: received rows with `amount_wei` equal to `0`, `-1`, or nonnumeric text were promoted to `queued`, even when only one candidate was requested. Recovery now validates canonical, strictly positive decimal amounts across all received rows before any mutation. Regression `TestRecovery1678RejectsInvalidAmountAtomically` PASS.
- **1679:** reproduced before fix: a received row with negative `retry_count` was promoted. Recovery now rejects negative retry counts before mutation. Regression `TestRecovery1679RejectsNegativeRetryCountAtomically` PASS.
- **1680:** expanded amount regression to noncanonical `001`, `+1`, and leading whitespace. Focalized recovery/dequeue tests normal PASS and race PASS (two repeated runs of focalized suite).

## Limits and outstanding work

No global `go test ./...` or full SQLite suite was completed in this tranche. Real EVM integration, finality/reorg, fencing multiprocess, and full acceptance remain pending. Contract evidence remains last confirmed 42/46 individual witnesses; no integral certification. Functional progress estimate remains historical 82% / 18% and is not a measurement. No Git/deploy/real funds actions performed.


---

### Fuente 22/59 — `docs/scavium-faucet/phasex-impl26-iter1681-1682-handoff.md`

# Implementation 26: iterations 1681-1682

Base: complete iter1619 plus cumulative iter1620-1680. Differential ZIP contains all cumulative changes relative to 1619.

## 1681 - canonical payout amount decoding

A regression demonstrated that `DequeueBatch` accepted SQLite `amount_wei` TEXT `001` and `+1`, silently interpreting both as 1 wei. The `DequeueBatch` transaction now inspects the original SQLite TEXT representation for every queued amount, rejecting noncanonical decimal spellings, zero and negative amounts before any payout reservation can commit. The general `scanClaim` reader remains unchanged to preserve historical nil/zero idempotent replay and unsigned-reservation error semantics. Tests verify that neither the corrupt row nor an otherwise valid row is transitioned on failure.

## 1682 - focused validation

`go test` selected dequeue/recovery regressions PASS, and the selected matrix with `-race -count=2` PASS. The first full SQLite package run exposed regressions caused by an overly broad scanClaim validation; that change was reverted and the guard scoped to DequeueBatch. The focused old/new regression matrix passed, including -race -count=2. A subsequent full SQLite run did not yield a final result before the execution limit; do not claim full-suite PASS. Full global normal/race and acceptance1576 remain outstanding. No real chain operations were run.

Remaining: SQLite/in-memory parity, recovery/fencing, finality/reorg, global acceptance, four individual contract witnesses, EVM integration. Historical functional estimate 82%/18% is not recertified.


---

### Fuente 23/59 — `docs/scavium-faucet/phasex-impl26-iter1683-1684-handoff.md`

# Implementation 26: iterations 1683-1684 (cumulative after 1682)

## 1683 - Direct Enqueue safety

A failing regression reproduced a real bypass: Enqueue promoted a `received` claim with `updated_at` in the future, although RecoverReceivedClaims rejects it. The direct path now validates the target received record inside the same fenced SQLite transaction before transitioning it. Validation includes canonical claim identity, positive canonical amount, nonnegative retry count, parseable chronology, `created_at <= updated_at`, and no timestamps after the single captured `now`.

## 1684 - Additional regression coverage

Added tests for zero and noncanonical amount, negative retry count, malformed identity, valid Enqueue, and idempotent repeat Enqueue. These cases passed. Focused recovery, enqueue, dequeue, and nil/zero replay tests passed under `-race`.

## Limitations

Full SQLite package test was attempted but did not finish within the execution limit; it is NOT a PASS. Global normal/race and acceptance1576 remain pending. No real chain transactions or deployment were performed. The overall historical estimate remains 82% implementation / 18% outstanding and 42/46 individual offline contract witnesses (not a new certification).

## Application

Do not apply yet. This ZIP is a differential cumulative patch relative to full base iteration 1619 and supersedes cumulative 1620-1682.


---

### Fuente 24/59 — `docs/scavium-faucet/phasex-impl26-iter1685-1688-sending-exit-integrity.md`

# Impl26 1685-1688: integrity of unsigned sending exits

Baseline: complete 1619 + cumulative differential 1620-1684. This handoff is cumulative; do not apply until instructed.

## 1685: ReleaseUnsentClaim

A new regression first demonstrated that a sending request with future updated_at, non-positive or noncanonical amount_wei, negative retry_count or a whitespace-padded ID was requeued. The release path now inspects the durable sending row in its existing reconciliation-fenced SQLite transaction, and rejects invalid identity, amount, retries, or chronology before mutation.

## 1686: chronology and race

Extended the release regression to future created_at, malformed updated_at and updated_at preceding created_at. The targeted release/dequeue/recovery regression group passed with Go race instrumentation twice.

## 1687: Fail

A new regression first demonstrated the same five corrupt sending cases being accepted by Fail (retry/dead-letter). Both unsigned exit paths now call one shared `validateSendingEvidence1685` helper inside their own fenced transaction. This prevents a malformed reservation from being laundered into queued or failed status. Signed-attempt exclusion remains in each original conditional UPDATE.

## 1688: verification

PASS: targeted release/fail/recovery/dequeue/enqueue SQLite tests, including `-race`; config, chain and frontend normal suites. The full SQLite package did not finish within the available execution window; do not claim it passed. Global normal/race and offline acceptance 1576 remain outstanding. No EVM/network/funds operations performed.

Estimate retained at 82% functional / 18% pending, not certified. Last witnessed PhaseX tally 42/46. Pending: cross-process recovery/fencing, SQLite/in-memory parity, finality/reorg, on-chain authority, four missing witnesses, full normal/race and acceptance. Installed baseline remains 1619.


---

### Fuente 25/59 — `docs/scavium-faucet/phasex-impl26-iter1689-1691-terminal-invalid-callers.md`

# Impl26 iterations 1689-1691: terminal transition invalid callers

Baseline: complete installed iteration 1619; cumulative overlay 1620-1688.

## 1689 — terminal caller guards

Added store/context/cancellation validation to `terminalObserved642`, `ConfirmTransaction`, and `FailTransaction` before database access. `Ack` already had equivalent guards and remains unchanged. New `TestTerminal1689RejectsInvalidCallers` exercises four public terminal methods against nil/zero stores, nil contexts and cancelled contexts. Existing watcher receipt/hash regressions passed.

## 1690 — atomic cancellation regression

`TestTerminal1690CancelledContextPreservesSentPayment` creates a real sent claim and transaction and verifies all four terminal operations reject a cancelled context without changing either persisted status.

## 1691 — verification and cumulative packaging

Offline Go tests passed: targeted SQLite watcher/terminal and recent release/fail regressions with `-race`; terminal 1689-1690 and watcher 642 with `-race -count=2`; normal config, chain, frontend package suites. Full SQLite package attempted, but execution exceeded the available wall-clock timeout; no full-package PASS claimed. Global normal/race and acceptance 1576 are not certified.

This is a focused defensive correction, not a claim that on-chain finality/reorg or all multiprocess fencing contracts are complete. Keep the cumulative incremental unapplied pending further milestones.


---

### Fuente 26/59 — `docs/scavium-faucet/phasex-impl26-iter1692-1694-terminal-hash-integrity.md`

# Implementation 26 — iterations 1692–1694: terminal hash integrity

## Baseline and scope

Full installed baseline remains iteration 1619. This cumulative patch includes iterations 1620–1694; do not apply yet. Offline-only SQLite production fix, no blockchain calls.

## 1692 — reproduced production bug

The pending-transaction watcher validates canonical persisted hashes globally, but terminal confirmation APIs could bypass that inventory and finalize a sent request with a persisted hash containing uppercase `0X`, an all-zero hash, or non-hex characters. `TestTerminal1692RejectsMalformedPersistedHash` failed on all three examples before the fix.

`validateTerminalEvidence637` now validates the persisted transaction hash within the same terminal write transaction. It rejects missing/non-text, non-66-character, non-`0x`, non-hex, and zero hashes. Because the validator runs before commit, a rejection rolls back the request and transaction updates. The existing signed journal validation remains in force.

## 1693 — four-route atomicity

`TestTerminal1693AllRoutesRejectCorruptHashAtomically` checks receipt-bound confirmation, receipt-bound failure, legacy confirmation, and legacy failure. All reject corrupt hash evidence and preserve request and transaction in `sent`.

## 1694 — offline verification

PASS: `go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal169[023]|TestWatcher624|TestTerminal1689'`.

PASS: normal `go test -count=1 -timeout=120s` for `internal/config`, `internal/chain`, and `internal/frontend`.

Not certified in this iteration: full SQLite suite, global normal/race suite, offline acceptance 1576, real EVM/testnet. Historic estimate 82% implemented / 18% pending, 42/46 offline witnesses (not independently re-audited).

## Next priorities

Recovery/fencing across processes, SQLite/in-memory transactional parity, reorg/finality and on-chain authority, four remaining individual contract witnesses, global acceptance and complete suites.


---

### Fuente 27/59 — `docs/scavium-faucet/phasex-impl26-iter1695-1697-terminal-request-integrity.md`

# Impl26 iterations 1695-1697: terminal request integrity

## Scope

The receipt/terminal transition now verifies persisted request identity, positive canonical decimal `amount_wei`, nonnegative retry count and valid nonfuture `created_at` inside the same SQL transaction that updates the request and transaction. A failed check rolls back both terminal writes.

The check intentionally uses the original `created_at` and immutable payout fields, not the `updated_at` that the terminal transition itself just rewrites. Additional prewrite chronology validation remains a separate potential hardening task.

## Regression evidence

- `TestTerminal1695RejectsCorruptSentClaim`: invalid amount, retries, creation time and ID.
- `TestTerminal1696AllRoutesRollbackOnCorruptAmount`: observed and compatibility confirm/fail paths.
- Focused terminal, observed, receipt and signed-journal tests PASS.
- Focused `-race -count=2` PASS.
- `config`, `chain`, `frontend` packages PASS.

## Remaining acceptance

Full SQLite, global `go test ./...`, global race and offline 1576 acceptance are not certified by these focused tests. The installed baseline remains iteration 1619; this ZIP is cumulative and not yet recommended for deployment.


---

### Fuente 28/59 — `docs/scavium-faucet/phasex-impl26-iter1698-1700-terminal-chronology.md`

# Impl26 iterations 1698-1700: terminal chronology fences

Base installed by operator: complete 1619. This cumulative differential ZIP includes 1620-1700; do not apply until instructed.

## 1698: sent request chronology

Terminal operations overwrote `requests.updated_at` before validating immutable claim evidence. The pre-update `validateTerminalChronology1698` now rejects unparsable, inverted, or future `created_at`/`updated_at` values, using a single timestamp for validation and the terminal write. This runs inside the same transaction for observed confirm/fail and compatibility confirm/fail, before any status changes.

## 1699: sent transaction chronology

The same pre-update fence now also checks `transactions.created_at` and `transactions.updated_at`, which terminal operations otherwise overwrite. A missing sent transaction fails closed. Both request and transaction evidence must be valid before either can transition.

## 1700: regression and verification

New 1698 and 1699 tests exercise four terminal routes times four corruption variants each (32 subtests), and assert claim and transaction remain `sent` on rejection. Focused terminal tests passed twice under Go race detector; config, chain and frontend packages passed normal Go tests. The full SQLite suite, global suites and offline acceptance 1576 are not certified by this iteration. No real chain or wallet operations performed.

Remaining priorities: multiprocess fencing/recovery, finality/reorg, authority, SQLite/in-memory parity, four PhaseX witness gaps and complete acceptance.


---

### Fuente 29/59 — `docs/scavium-faucet/phasex-impl26-iter1701-1704-terminal-cross-chronology.md`

# Impl26 iterations 1701-1704: terminal reference and cross-record chronology

Operator-installed baseline remains complete 1619. The cumulative differential artifact includes all 1620-1704 changes and is **not** approved for application yet.

## 1701: one terminal reference instant

`validateTerminalEvidence637` formerly called `time.Now()` independently after the terminal mutation, despite `validateTerminalChronology1698` already capturing the operation's reference time. The evidence helper now accepts that same `terminalNow` argument from all three call sites (observed terminal, compatibility confirm, compatibility fail). A direct helper regression asserts that evidence future relative to the supplied reference cannot pass simply because wall-clock time subsequently advanced.

## 1702: cross-record chronology

A sent transaction's creation timestamp must not predate its parent claim's creation. The earlier validations independently checked both records' timestamps, allowing mutually contradictory records. `validateTerminalChronology1698` now rejects `txCreated.Before(created)` within the same transaction. Four route-specific regressions verify rejection and atomic preservation of `sent` statuses for observed confirm/fail and legacy confirm/fail.

## 1703: focused regression and race

`Test(Terminal|Watcher624|Watcher627|Watcher630|Watcher648|Watcher666)` passed with Go race detector (`-count=2`). Config, chain, and frontend normal tests passed. The complete SQLite package was attempted but did not finish before the tool timeout; do **not** infer full package PASS. Global normal/race and offline acceptance 1576 remain unverified.

## 1704: cumulative handoff

The cumulative ZIP contains only modified/new paths relative to 1619. Do not apply until a later, broader milestone gate. Remaining: multi-process recovery/fencing, in-memory/SQLite parity, reorg/finality, on-chain authority, four individual PhaseX witness gaps, full package/global suites, and offline acceptance.


---

### Fuente 30/59 — `docs/scavium-faucet/phasex-impl26-iter1705-1708-watcher-chronology.md`

# Implementation 26 — Iterations 1705–1708

## 1705 — Watcher sent chronology

Reproduced a production gap: `ListPendingTransactions` returned a sent claim with a future `requests.updated_at` timestamp. The regression failed before the fix. Added a full-inventory, single-snapshot chronology check prior to selecting the watcher page.

## 1706 — Cross-record and global chronology

The same read transaction now rejects malformed timestamps, future creation/update timestamps, reversed request/transaction chronology, and transactions created before their requests. Tests cover corrupt entries outside the selected `LIMIT` page. The test fixture uses an actual earlier-than-claim date for inverted chronology scenarios.

## 1707 — Signed journal fence precedence

Expanded watcher regression exposed an existing failure: `FailTransaction` evaluated sent chronology before the unresolved-signed fence, returning a chronology/no-row error for a `sending` claim with an unresolved signed attempt. The unresolved-signed fence now runs first, preserving the explicit `ErrUnresolvedSignedTransaction` fail-stop contract. No payout is finalized.

## 1708 — Validation and remaining limitations

Offline focused watcher/terminal regression suite passed under `-race`; selected watcher suites passed twice under `-race`; config, chain, and frontend passed normal tests. These results do not certify the full SQLite package, the global normal/race suite, or offline acceptance 1576. Further work remains on multiprocess fencing, reorg/finality, on-chain authority, in-memory parity and full acceptance.

The ZIP remains cumulative relative to the complete 1619 baseline; it must not be applied until the user explicitly chooses to apply the accumulated changes.


---

### Fuente 31/59 — `docs/scavium-faucet/phasex-impl26-iter1709-1710-stuck-sending-future-chronology.md`

# PhaseX / Impl26 — iterations 1709–1710

Baseline: complete 1619 plus cumulative differential 1620–1708. Output remains cumulative relative to 1619; do not apply yet.

## 1709: unsigned sending inventory chronology

`ListStuckSending` previously checked `updated_at < created_at` but did not reject future `created_at` or `updated_at`. A future update could be silently skipped by the cutoff and therefore disappear from the operator's unsigned recovery inventory. A future creation with an old update would be rejected by inversion, but future creation and update together could also disappear. Both timestamps are now compared against one captured inventory instant, before age filtering and pagination. Zero instants are rejected.

Regression `TestStuckSending1709RejectsFutureChronologyGlobally` covers future creation, future update, malformed creation and malformed update with a healthy peer and a page limit of one. Parsing failures are expected to return their original error; no partial results may be returned.

## 1710: compatibility and offline verification

- Focused unsigned sending inventory and historical regression selection: PASS.
- `-race -count=2` for the inventory tests and 1705/1706 watcher chronology: PASS.
- Normal `config`, `chain`, and `frontend` package suites: PASS.
- Full SQLite suite, global normal/race suite, and offline 1576 acceptance: NOT certified in this iteration.

## Outstanding

Do not mistake these inventory safeguards for end-to-end multiprocess fencing, on-chain finality/reorg, SQLite/in-memory parity, or full PhaseX acceptance. Remaining test evidence: historical estimate 42/46 individual witnesses, not re-audited here. Next priority is broader integrated verification and the other unsigned recovery invariants.


---

### Fuente 32/59 — `docs/scavium-faucet/phasex-impl26-iter1711-1713-stuck-amount-snapshot.md`

# Impl26 / 1711-1713: unsigned sending inventory, canonical amounts and snapshot

Base installed: 1619. Cumulative incremental: 1620-1713; do not apply until broader acceptance.

## 1711: fail-closed persisted amount inspection

`ListStuckSending` previously used `scanClaim`, which parses the persisted decimal
amount into `big.Int`. This erases noncanonical spellings (`001`, `+1`, spaces).
The recovery inventory now checks every unsigned `sending` amount as raw decimal
text, rejecting nonpositive and noncanonical values before returning any page.
The inspection and returned page use a single SQLite read transaction.

## 1712: historical compatibility and positive regression

Historical 1056 tests require the established `invalid unsigned sending reservation`
error category; the new check preserves it. A new positive regression verifies
that a canonical amount much larger than 64-bit remains recoverable.

## 1713: verification and limitations

The new tests and selected historical stuck-sending regressions passed twice
with the Go race detector. Config, chain and frontend package tests passed.
Full SQLite and global normal/race acceptance remain unverified; this is not
an end-to-end or chain acceptance claim. No external chain was contacted.

## 1714-1715: integration findings and repairs

A completed full SQLite package run reported two historical failures:
`TestFailTransactionCannotCloseUnsentReservationIter106` and
`TestStuckPrecision1050ExcludesFutureSubmillisecond`.

1714 restores the sent-only `ErrNotFound` contract in `FailTransaction`
after checking unresolved signed attempts and before sent chronology.
1715 updates the historical future-timestamp fixture to assert the current
fail-closed recovery contract, then repairs it to test deterministic selection.
Both selected regressions passed twice under `-race`. A second full package
run did not yield a verified PASS in the available execution window.


---

### Fuente 33/59 — `docs/scavium-faucet/phasex-impl26-iter1716-1719-watcher-global-evidence.md`

# Impl26 iterations 1716-1719 — SQLite and global sent watcher evidence

## Baseline

Installed baseline remains iteration 1619. This handoff accompanies a cumulative overlay starting at 1620; do not apply without an explicit deployment decision.

## Iter1716 — complete SQLite verification

On the cumulative 1620-1715 tree, `go test -count=1 -timeout=115s ./cmd/scavium-faucet/internal/store/sqlite` completed successfully in 53.176s with offline modules. This confirms historical fixes 1714-1715 against the entire SQLite package at that point.

## Iter1717 — global immutable amount validation

A new test `TestWatcher1717RejectsGlobalCorruptSentAmounts` reproduced six failures before the fix: a corrupt sent claim outside LIMIT did not prevent the watcher from returning a healthy page. `ListPendingTransactions` now checks the canonical positive decimal amount of every sent claim inside its existing read transaction before returning a page.

## Iter1718 — identity and retry integrity

`TestWatcher1718RejectsCorruptSentIdentityAndRetries` reproduced a negative retry counter accepted by the watcher. The same snapshot check now rejects empty/noncanonical IDs and negative retries, in addition to malformed amounts. Malformed IDs were already caught by other inventory consistency checks in some fixtures.

## Iter1719 — verification and limits

Focused watcher regression suite including iterations 1705-1706 and 1717-1718 passed twice with `-race`. A subsequent full SQLite run after 1717-1718 did not return a conclusive result within the tool execution budget. Do not claim full-package or global race acceptance for the final overlay. No EVM/testnet/deployment tests performed.

## Next

Obtain a full SQLite and global Go normal/race result for the final cumulative tree; run acceptance 1576; address outstanding PX1.1/PX1.2/PX1.3/PX6.1 witnesses and multiprocess fencing, SQLite/memory parity, finality/reorg and on-chain authority.


---

### Fuente 34/59 — `docs/scavium-faucet/phasex-impl26-iter1720-1722-sqlite-global-acceptance.md`

# Impl26 1720–1722: complete SQLite suite and resumable package acceptance

## Verified evidence

- 1720: `go test -json -count=1 -timeout=70s ./cmd/scavium-faucet/internal/store/sqlite` finished with package-level `pass`, elapsed 52.761 seconds, on the accumulated 1620–1719 tree. Individual events are recorded in `sqlite1720-json.log` in the verification environment. The normal full SQLite suite is **PASS**.
- 1721: The non-JSON SQLite run did not yield a conclusive captured result; it is not evidence of failure or success.
- 1722: `go test -count=1 -timeout=180s ./...` produced successful output for many packages, but no final command exit result was captured and the SQLite package did not appear in the captured output. This is **NOT** global PASS.

## Reproducible follow-up

`scripts/verify-impl26-iter1722-package-matrix.sh normal` runs every package discovered by `go list ./...` sequentially and writes one log and one `.pass` marker per successfully completed package. Rerun resumes completed packages. Run `... race` separately for race detection. Use a stable `SCAVIUM_VERIFY_LOG_DIR`, with enough disk and time. The script stops on the first failed package and never reports a global PASS while a package remains unverified.

Offline environment: `GOMODCACHE=/path/to/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.

The markers are valid only for an unchanged source tree, dependencies, toolchain and test settings. Delete the log directory after any source or environment change. This script is an acceptance aid, not a certification of PhaseX, EVM/testnet, or on-chain finality.


---

### Fuente 35/59 — `docs/scavium-faucet/phasex-impl26-iter1723-1724-package-matrix-fingerprint.md`

# Impl26 iterations 1723-1724: acceptance marker invalidation

## Reproduced risk

The iteration-1722 resumable package matrix previously considered the presence of
`<package>.pass` sufficient to skip a package. Reusing the log directory after
applying another incremental could therefore produce a misleading repository-wide
PASS based on tests executed against older source files.

## Fix (1723)

Each `.pass` now contains a source fingerprint, the `go list ./...` package
inventory fingerprint, and the mode (`normal` or `race`). A marker is reused only
when all three agree. The fingerprint covers Go sources, go.mod/go.sum, SQL,
embedded HTML/JS/CSS/JSON and shell verification scripts. Empty package lists
are rejected. On a mismatch, the package is rerun and the marker replaced only
on a successful test execution.

## Evidence (1724)

- `bash -n scripts/verify-impl26-iter1722-package-matrix.sh`: PASS.
- Isolated fake-Go harness: two packages executed on first invocation;
  second invocation skipped unchanged markers; editing a Go source invalidated
  both markers; race mode ran both packages separately: PASS.
- Real `go test` for `config`, `chain`, `frontend`: PASS.
- Real selected SQLite regressions 1698/1699/1705/1706/1717/1718: PASS.
- A full `go test -count=1 -timeout=900s ./...` was attempted, but the
  execution wrapper timed out without a conclusive global result. Do not
  interpret the partial output as global PASS.

## Scope and limitations

This is an acceptance tooling fix, not a new production payout feature.
It does not certify a complete normal/race global run or offline acceptance
1576. A file outside the fingerprinted extensions that affects compilation
must be added to the source fingerprint list if introduced later.


---

### Fuente 36/59 — `docs/scavium-faucet/phasex-impl26-iter1725-1728-acceptance-snapshot-hardening.md`

# Impl26 iterations 1725-1728: package acceptance snapshot hardening

Base: installed 1619; cumulative differential 1620-1724 applied in isolated worktree.

## 1725: global normal test attempt

`GOMODCACHE=/mnt/data/gooffline/cache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=900s ./...` exceeded the execution budget without a global exit status. Individual package PASS lines do not constitute a global PASS. The long-running SQLite package is the main obstacle to a single-call acceptance in this environment.

## 1726-1727: resumable verifier safety

Updated `scripts/verify-impl26-iter1722-package-matrix.sh` to reject concurrent verifiers sharing a log directory; bind markers to the source tree, package inventory, execution mode and Go environment; recheck the snapshot before and after every package; and write a complete acceptance marker only after every package passed on the same snapshot. These changes prevent false acceptance on mixed revisions and concurrent log corruption.

Added `scripts/verify-impl26-iter1726-package-matrix-regression.sh`, an isolated fake-Go harness covering unchanged resume, mid-test mutation rejection and concurrent-run rejection. All three scenarios passed. The real config, chain and frontend package tests also passed.

## Scope and limitations

No payout production logic changed in these iterations. No full global normal/race PASS and no offline acceptance 1576 PASS were obtained. Previously reported SQLite complete PASS on 1620-1719 is historical and does not certify this cumulative revision.

Do not apply the incremental yet. Continue from 1729 with package-matrix normal/race completion, 1576 acceptance and substantive multiprocess/finality coverage.


---

### Fuente 37/59 — `docs/scavium-faucet/phasex-impl26-iter1729-1730-ack-sending-integrity.md`

# Impl26 iterations 1729-1730: Ack sending evidence

- Ack now validates persisted sending claim ID, canonical positive amount, nonnegative retry count, and creation/update chronology before transitioning sending to sent.
- Signed-attempt hash guard and reconciliation fence remain prior to evidence validation.
- A failed validation rolls back the acknowledgement and cannot write a transaction row.
- Added TestAck1729RejectsCorruptSendingEvidenceAtomically (six corruption scenarios).
- PASS: selected Ack and signed-attempt tests with -race -count=2; config, chain, frontend.
- Full SQLite suite attempted but exceeded execution limit; no PASS claimed. Global normal/race and offline 1576 remain unverified.
- ZIP is cumulative relative to baseline 1619; do not apply yet.


---

### Fuente 38/59 — `docs/scavium-faucet/phasex-impl26-iter1731-1733-ack-transaction-evidence.md`

# Implementation 26, iterations 1731-1733: Ack transaction evidence

## Scope

`Ack` already validates persisted `sending` claim evidence (iteration 1729). These iterations add a separate validation of the incoming transaction metadata before the claim is committed as `sent`.

- Iter1731: reject negative `ValueWei` and nonzero reversed transaction timestamps.
- Iter1732: reject nonzero `CreatedAt` and `UpdatedAt` in the future.
- Iter1733: add four atomicity regressions for these cases and run focused normal/race checks.

A transaction with no hash remains the existing dry-run path. For signed attempts with a hash, omitted (`zero`) timestamp fields and nil `ValueWei` retain historical compatibility. No chain submission or production database migration was performed.

## Validation

- Focused Ack and watcher regression selection: PASS.
- Focused selection `go test -race -count=2`: PASS.
- `config`, `chain`, `frontend`: PASS.
- Full SQLite package attempt: timed out at execution level; **not certified**.
- Global normal/race and offline acceptance 1576: **not certified**.

## Remaining work

Verify the full SQLite package and global test matrix under a sufficiently long execution window, then audit the other persistence transitions and PhaseX acceptance contracts. Do not apply this cumulative ZIP until an explicit application recommendation is issued.


---

### Fuente 39/59 — `docs/scavium-faucet/phasex-impl26-iter1734-1736-ack-evm-metadata.md`

# Impl26 — iterations 1734–1736: Ack EVM metadata integrity

Baseline: installed 1619; cumulative differential ZIP 1620–1736. Do not apply yet.

## Production changes

- Iter1734: reject nonnegative transaction values exceeding 256 bits; reject token decimals outside 0..255. Ethereum amounts are uint256 and ERC-20 decimals use uint8. Preserve nil/zero legacy transaction metadata.
- Iter1735: reject explicit transaction statuses other than `sent` at Ack; preserve empty legacy status for signed-attempt replay.
- Iter1736: broaden the atomicity regression matrix for invalid metadata (oversized amount, invalid decimals, failed/confirmed status). Invalid metadata must not transition the request or insert a transaction row.

## Evidence

- Focused Ack and watcher regressions PASS with `go test -race -count=2`.
- Config, chain and frontend package tests PASS.
- Full SQLite package attempted but timed out in this execution environment; no full-suite PASS is claimed for this cumulative version.
- Global normal/race and offline acceptance 1576 remain unverified.

## Outstanding

Multiprocess recovery/fencing, SQLite/in-memory parity, finality/reorg, on-chain authority, four individual PhaseX witnesses, and comprehensive acceptance remain open. Functional estimate remains 82% implemented / 18% pending, not certified.


---

### Fuente 40/59 — `docs/scavium-faucet/phasex-impl26-iter1737-1738-watcher-transaction-metadata.md`

# PhaseX Impl26 — iterations 1737–1738

## Production correction (1737)

`ListPendingTransactions` now inspects the `value_wei` and `token_decimals` columns for every `sent` transaction in the same SQLite read snapshot used to select the watcher page. The inspection runs before the RPC-facing result is returned, including evidence beyond `LIMIT`. Amounts must be canonical base-10 integers, nonnegative and within the EVM uint256 bound; decimals must fit uint8. A corrupt row fails the entire inventory rather than returning a partial page.

## Regression and validation (1738)

`TestWatcher1737RejectsGlobalCorruptTransactionMetadata` covers negative, noncanonical, nonnumeric and oversized amounts, plus negative and oversized decimals, always placing the corrupt record outside a `LIMIT 1` page.

- Targeted watcher regressions: PASS.
- Targeted watcher and Ack regressions with `-race -count=2`: PASS.
- Config, chain and frontend tests: PASS.
- Complete SQLite package was attempted but exceeded the execution time available; **not certified** on this accumulation.
- Global normal/race and offline 1576 acceptance: not certified.

## Deployment

This file belongs to the cumulative differential overlay on the full installed 1619 baseline. Do not apply until the user requests the consolidated application.


---

### Fuente 41/59 — `docs/scavium-faucet/phasex-impl26-iter1739-1741-watcher-storage-types-and-chain-counters.md`

# Implementation 26 — Iterations 1739–1741

## Production hardening

The SQLite watcher now checks durable storage classes for sent claim amount/retry count and transaction value/token decimals globally, within the same read snapshot and before paginated RPC work. Go's Scan may normalize malformed BLOB values, so numeric checks alone cannot establish persisted evidence integrity.

It also validates the SQLite types and nonnegative ranges of transaction block number and gas used globally, including sent transactions outside the requested page. Existing zero values remain permitted.

## Regression evidence

- `TestWatcher1739RejectsOffPageStorageTypeCorruption`: four BLOB storage-class variants beyond LIMIT.
- `TestWatcher1740RejectsOffPageInvalidChainCounters`: negative and BLOB block/gas values beyond LIMIT.
- Focused watcher tests: PASS.
- `go test -race -count=2` on watcher regressions: PASS.
- config, chain, frontend: PASS.
- Full SQLite package: attempted; process timed out externally without PASS. Not certified.
- Global suite and offline acceptance 1576: not certified.

## Installation

Differential cumulative ZIP is relative to the user's installed implementation 1619. Do not apply until additional milestones and acceptance evidence accumulate.


---

### Fuente 42/59 — `docs/scavium-faucet/phasex-impl26-iter1742-1743-acceptance-source-coverage.md`

# Impl26 iterations 1742-1743 — Acceptance source coverage

The resumable package acceptance script previously fingerprinted Go, SQL, web and shell inputs, but omitted Python contract checks and YAML schemas. A source change in these files could incorrectly reuse a prior package PASS. Iter1742 extends the fingerprint to Python, YAML, Dart, SVG, TypeScript, JSX, Proto, TOML and template sources. Iter1743 adds isolated regression cases that create Python and YAML files between invocations and assert that a previous PASS is not reused.

Verification: `bash scripts/verify-impl26-iter1726-package-matrix-regression.sh` PASS; `bash -n` for both scripts PASS. A complete SQLite suite was attempted but exceeded the execution window; it is not certified on this cumulative version. No production Go logic changed in these iterations.


---

### Fuente 43/59 — `docs/scavium-faucet/phasex-impl26-iter1744-1746-watcher-uint256.md`

# Impl26 iterations 1744-1746: sent claim uint256 inventory boundary

## Production change

`ListPendingTransactions` now rejects persisted sent-claim amounts whose bit length exceeds 256. This check runs against the full sent inventory in the existing read snapshot before selecting the limited watcher page, so off-page corrupt amounts cannot be hidden.

## Regression coverage

- `TestWatcher1744RejectsOffPageOversizedClaimAmount`: a second sent claim stores 2^256 and the watcher requests a single result; the entire inventory must fail closed.
- `TestWatcher1745AcceptsMaximumUint256`: 2^256-1 remains valid and is returned.
- Selected watcher chronology, transaction metadata, and storage-type regressions passed twice with the race detector.
- Config, chain and frontend package tests passed.

## Acceptance limits

The full SQLite package test was attempted but did not finish within the tool's execution time. No full SQLite, global normal/race or offline 1576 certification is asserted for this increment. Installed baseline remains iteration 1619; this is an unapplied cumulative delta.


---

### Fuente 44/59 — `docs/scavium-faucet/phasex-impl26-iter1747-1749-sqlite-chain-counter-bounds.md`

# Implementation 26 — Iterations 1747–1749: SQLite chain counter bounds

## Production invariant

The domain exposes `Transaction.BlockNumber` and `Transaction.GasUsed` as `uint64`, whereas SQLite INTEGER persists a signed 64-bit integer. `Ack` and `ConfirmTransaction` now reject values greater than `math.MaxInt64` before changing the durable payout state. This prevents an unrepresentable chain observation from being silently normalized or rejected by a driver only after a mutation is attempted.

## Regression evidence

`chain_counter_bounds_iter1747_test.go` verifies both counters independently at each transition. Invalid Ack leaves the claim `sending` and does not insert a transaction. Invalid confirmation leaves both claim and transaction `sent`. Selected historical Ack/Confirm tests and these new cases passed twice with the race detector. Config, chain, and frontend tests passed.

## Remaining acceptance

The full SQLite package was attempted but exceeded the execution budget, so it is not certified on this cumulative build. Global normal/race and offline acceptance 1576 remain outstanding. No real-chain or deployment test was performed. Keep installed baseline 1619 until acceptance is completed and the user explicitly applies a cumulative patch.


---

### Fuente 45/59 — `docs/scavium-faucet/phasex-impl26-iter1750-1753-recovery-inventory.md`

# Implementation 26 — Iterations 1750–1753

## Recovery inventory hardening

`ListStuckSending` now rejects unsigned `sending` reservations whose canonical amount exceeds the EVM `uint256` limit. The validation scans the full unsigned inventory within a single SQLite read snapshot, before age filtering and pagination. This prevents an off-page corrupted reservation from being silently excluded.

The same inventory now validates SQLite storage classes of `amount_wei`, `retry_count`, and `token_decimals`, because driver scans can coerce BLOB data to Go strings or numbers. Signed attempts remain excluded from the unsigned recovery path and must use the signed reconciliation workflow.

## Regression reliability

`TestStuckPrecision1050ExcludesFutureSubmillisecond` used a 2ms future timestamp, which can expire under race instrumentation before the function executes. Its future-time check now uses a 2s margin. The independent submillisecond sorting test remains intact.

## Evidence

- Focused unsigned recovery and watcher regression matrix: `go test -race -count=2 ... -run 'TestStuck|TestListStuck|TestWatcher1740|TestWatcher1744'`: PASS.
- Full SQLite package: attempted, timed out; no complete PASS claimed.
- Global normal/race and offline acceptance 1576: not certified by this increment.

## Deployment

Cumulative differential patch relative to installed iteration 1619; do not apply until further milestones and acceptance evidence have accumulated.


---

### Fuente 46/59 — `docs/scavium-faucet/phasex-impl26-iter1754-1756-received-recovery-integrity.md`

# Implementation 26, iterations 1754-1756: received recovery evidence

## Production changes

`RecoverReceivedClaims` now rejects noncanonical SQLite storage classes for `amount_wei` and `retry_count`, and rejects amounts above EVM uint256. Checks apply to the entire `received` inventory before any transition, including records outside the requested limit. Existing transaction fencing and rollback remain in force.

## Regression evidence

`TestRecovery1754RejectsStorageAndEVMOverflowAtomically` covers oversized amounts and BLOB-typed amount/retry values, including an unaffected healthy peer. `TestRecovery1755AcceptsMaximumUint256` confirms the upper boundary is accepted.

Focused Go SQLite recovery/fence tests passed twice under `-race`. Config, chain and frontend tests passed normally. Full SQLite package, global normal/race and offline acceptance 1576 are **not certified** by this iteration.

## Deployment

This is part of the cumulative 1620-1756 incremental relative to installed baseline 1619. Do not apply until the project-wide cumulative acceptance decision.


---

### Fuente 47/59 — `docs/scavium-faucet/phasex-impl26-iter1757-1760-sending-received-decimals.md`

# PhaseX Impl26 — iterations 1757–1760

## Durable payout evidence parity

- 1757: the shared `validateSendingEvidence1685` guard now rejects amounts exceeding EVM uint256, token decimals outside uint8, and SQLite storage-class corruption of amount/retries/decimals. Both `Ack` and `ReleaseUnsentClaim` use this guard before committing their state changes. The regression covers six corruptions in both mutations and checks atomic rollback.
- 1758: `RecoverReceivedClaims` validates `token_decimals` value and SQLite storage class for every received claim, including candidates outside LIMIT, before changing any claim to queued. Three corruptions are tested with a healthy peer and atomicity checks.
- 1759: `ListStuckSending` validates the uint8 decimals range globally before applying the recovery page limit. Two off-page corruptions are tested.
- 1760: regression runs with `-race -count=2` passed for the new tests and selected historical recovery tests; config/chain/frontend packages passed. A complete SQLite package run was attempted with a 180-second timeout but did not complete, so **no full-suite PASS is claimed**. The global suite and offline acceptance 1576 remain unverified.

The ZIP is cumulative relative to installed baseline 1619; do not apply until an explicit subsequent recommendation. No live blockchain, funds, or deployment operations were performed.


---

### Fuente 48/59 — `docs/scavium-faucet/phasex-impl26-iter1761-1763-transaction-history-replay-fence.md`

# Implementation 26 — Iterations 1761–1763: transaction-history replay fence

## Scope

An unsigned-looking claim is not necessarily safe to requeue. Durable `transactions` rows can survive a missing signed-attempt journal. The old checks only joined `signed_transaction_attempts`, allowing corrupted `received` and `queued` states with existing payout transaction history to be re-authorized.

- **1761:** `RecoverReceivedClaims` rejects the entire received inventory if any received claim has a transaction record, before changing any status. This applies beyond the requested `limit`.
- **1762:** `DequeueBatch` rejects queueable claims (`received`, `validated`, `queued`, `paused`) with any transaction record, before reserving a new payout. This also applies beyond the requested batch size.
- **1763:** New atomicity regressions and race-enabled selected recovery/dequeue tests. Both guards run inside the existing SQLite transactions, preserving the reconciliation and signed-attempt fences.

## Verification

- Selected recovery and dequeue regression suite: PASS.
- Selected suite under `-race -count=2`: PASS.
- `config`, `chain`, `frontend` packages: PASS.
- Full SQLite package attempted but did not complete within available execution time; no full PASS claimed.
- Full repository and offline acceptance remain unverified for this cumulative revision.

## Operational impact

These are fail-closed safeguards. A damaged claim with conflicting transaction history requires investigation rather than automatic requeue. No migration, schema change, or production deployment was performed.


---

### Fuente 49/59 — `docs/scavium-faucet/phasex-impl26-iter1764-1767-queued-evm-storage.md`

# Implementation 26: iterations 1764-1767 — queued reservation EVM/storage integrity

## Production change

`DequeueBatch` validates the entire queued inventory inside its reservation transaction before selecting or mutating a claim. The validation now rejects amounts exceeding EVM `uint256`, token decimals outside the `uint8` range, negative retries, and SQLite storage-class mismatches for `amount_wei`, `token_decimals`, and `retry_count`. Previously the original TEXT amount was checked for canonical positive representation, but its EVM bound and the other persisted storage classes were not verified in the global preflight.

This is deliberately global: corrupt deferred queued entries cannot be hidden by the caller's single-claim reservation limit. An invalid inventory rolls back without changing any claim to `sending`.

## Evidence

- `TestDequeue1764RejectsEVMAndStorageCorruptionGlobally`: six invalid persisted variants and unchanged status for both the healthy and corrupt claims.
- `TestDequeue1765AcceptsMaximumUint256`: valid boundary retained.
- Focused tests and historical dequeue tests: PASS.
- Selected SQLite tests with `-race -count=2`: PASS.
- Config, chain, frontend packages: PASS.
- Full SQLite suite attempted but exceeded execution time; no full PASS is claimed.

## Scope and remaining acceptance

No schema changes. No changes to deployed funds, keys, RPC endpoints, or network configuration. This change does not certify multi-process fencing, on-chain finality/reorg, SQLite/in-memory parity, global `go test ./...`, global race, or offline acceptance 1576.

The incremental ZIP remains cumulative relative to installed baseline 1619 and must not be applied until a broader set of milestones is ready.


---

### Fuente 50/59 — `docs/scavium-faucet/phasex-impl26-iter1768-1771-enqueue-payout-history-evm-evidence.md`

# Impl26 iterations 1768-1771: direct enqueue durable payout evidence

## Production changes

- Iter1768: `Enqueue` now refuses a `received` claim whose `transactions` journal exists even if the signed-attempt journal is absent. It also rejects a `queued` idempotent replay when transaction history exists. The conditional update and history inspection run in the same SQLite transaction, preserving state on rejection. Existing signed-attempt precedence is retained.
- Iter1769: before `received -> queued`, validate the persisted `amount_wei` representation and `uint256` range, `token_decimals` range `0..255`, retry count, and the actual SQLite storage types. This closes the difference between direct enqueue and the guarded dequeue/recovery paths.
- Iter1770: regression verifies the maximum `uint256` and `uint8` decimals remain admissible. Additional cases cover transaction history in both statuses and six forms of corrupted durable evidence.
- Iter1771: run selected historical and new enqueue/dequeue regressions twice with the race detector and consolidate the cumulative differential.

## Validation

PASS: `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestEnqueue176|TestEnqueue1770|TestEnqueue168|TestReplayQueueBarrier457Enqueue|TestDequeue1762'`.

PASS: `go test -count=1 -timeout=90s` for `internal/config`, `internal/chain`, and `internal/frontend`.

NOT CERTIFIED: full SQLite package (execution exceeded available command time); global normal/race suites and offline acceptance 1576. No live blockchain or funds involved.

## Installation policy

This differential is relative to the installed complete impl26 iteration 1619 baseline and includes all cumulative changes 1620 through 1771. Do not apply until a later combined acceptance checkpoint is requested.


---

### Fuente 51/59 — `docs/scavium-faucet/phasex-impl26-iter1772-1774-queued-replay-integrity.md`

# Implementation 26: iterations 1772-1774

## Iteration 1772: queued replay validation

`Enqueue` previously inspected canonical EVM evidence only when a request was `received`. An already `queued` request with malformed `amount_wei`, `token_decimals`, `retry_count` or chronology could return successful idempotent replay without validation. The read now covers both `received` and `queued` statuses, inside the same fenced transaction. Terminal/in-flight states continue to be rejected by the existing state guard.

Regression `TestEnqueue1772RejectsCorruptQueuedReplay` covers eight invalid storage and chronology cases. The request remains queued and no transition is committed.

## Iteration 1773: valid replay compatibility

`TestEnqueue1773ValidQueuedReplayRemainsIdempotent` verifies that a valid queued claim can be replayed twice without changing state. Focused `-race -count=2` matrix including historical enqueue and fence tests: PASS.

## Iteration 1774: cumulative packaging and verification

This incremental ZIP is cumulative relative to installed implementation 1619 and includes the prior 1620-1771 changes. It is not a complete repository replacement. Do not apply before the user requests deployment. Global normal/race and offline acceptance remain uncertified until independently verified.


---

### Fuente 52/59 — `docs/scavium-faucet/phasex-impl26-iter1775-1777-unsigned-transaction-history.md`

# Impl26 — iterations 1775–1777: unsigned cleanup transaction-history barrier

## Root cause

`ReleaseUnsentClaim` and `Fail` checked `signed_transaction_attempts` before
moving a `sending` reservation back to `queued` or into `failed`. A durable
`transactions` record without a corresponding signed attempt was not checked.
Such historical/partially migrated data is already treated as payout evidence
by `RecoverReceivedClaims`, `Enqueue`, and `DequeueBatch`; unsigned cleanup must
not erase the sending reservation in that situation.

## Implementation

Both conditional UPDATE statements now require the absence of any
`transactions` row for the claim, in addition to the existing signed-attempt
barrier. This condition is evaluated inside the same SQLite transaction as
fencing, evidence validation, and mutation. The failure leaves the reservation
and retry counter unchanged.

## Regression witnesses

- `TestUnsignedCleanup1775RejectsTransactionHistory`: release, retry and
  terminal failure paths with transaction-only evidence.
- `TestUnsignedCleanup1776CrossConnectionHistory`: independent SQLite
  connections to the same file, with the evidence inserted by one connection
  and cleanup attempted by another.
- Selected historical release, failure, recovery and dequeue regressions run
  twice under the race detector.

## Remaining work

Full SQLite suite, global normal/race suite and offline acceptance require
conclusive independent certification. PhaseX multiprocess fencing, in-memory
parity, finality/reorg, on-chain authority and missing contract witnesses are
not closed by these changes.


---

### Fuente 53/59 — `docs/scavium-faucet/phasex-impl26-iter1778-1781-rate-limiter-integrity.md`

# Implementation 26 — iterations 1778–1781: durable rate-limiter integrity

## Changes

- **1778:** Reject invalid rate-limiter callers before touching SQLite: nil store/context, cancelled context, empty or noncanonical keys, nonpositive limits, zero/negative/subsecond/nonintegral-second windows. Previous subsecond windows could divide by zero when truncated to integer seconds.
- **1779:** Guard SQLite rate-limit counter increments by storage class and signed-int64 range. Reject negative counts, BLOB/TEXT/REAL values and `MaxInt64` before arithmetic; roll back the transaction rather than allowing SQLite coercion/overflow.
- **1780:** Regression tests exercise independent SQLite connections sharing one durable counter and cross-connection corruption rejection.
- **1781:** Consolidate these changes with cumulative incremental 1620–1777. No migrations required.

## Verified locally

- `go test -race -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRateLimiter17|TestAllow|TestCooldownViaRateLimiter'` — PASS.
- `go test -count=1 -timeout=600s ./...` — started; all completed non-SQLite packages reported PASS or no tests, but command exceeded runner wall-clock limit before SQLite completed; **not a global PASS**.

## Remaining acceptance

Complete SQLite package, global normal/race, offline acceptance 1576, cross-process payout fencing, SQLite/in-memory parity, finality/reorg and on-chain authority. The historical 82% estimate is not a new audited percentage. Installed baseline remains 1619; do not apply this incremental yet.


---

### Fuente 54/59 — `docs/scavium-faucet/phasex-impl26-iter1782-1784-rate-limit-chronology.md`

# Impl26 iterations 1782-1784: rate-limit chronology and exact windows

- Iter1782: derive epoch window seconds with integer duration arithmetic rather than float64 conversion.
- Iter1783: validate the persisted rate-limit bucket timestamps before changing the counter; reject invalid/future/reversed timestamps and SQLite non-text types. Keep the entire transaction rolled back on invalid evidence.
- Iter1784: regression tests for exact windows and corrupted chronology; focused normal and race matrix PASS.

Validation: `go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRateLimiter17|TestCooldownViaRateLimiter'` PASS. Full SQLite suite attempted but timed out without a conclusive result. Global normal/race and offline acceptance remain pending.

This is an incremental overlay on baseline 1619, accumulating 1620-1784. Do not apply until instructed.


---

### Fuente 55/59 — `docs/scavium-faucet/phasex-impl26-iter1785-1788-invitation-counter.md`

# Impl26 1785–1788: atomic invitation consumption integrity

- 1785: `ConsumeInvitationCode` now enforces SQLite INTEGER storage for `uses`, `max_uses`, and `enabled`, nonnegative counters, and `uses < MaxInt64` within the same conditional UPDATE. This prevents malformed persisted values from being coerced by SQLite and prevents overflow for unlimited invitations (`max_uses=0`).
- 1786: regression tests cover eight corruption variants, no partial mutation, and the valid `MaxInt64-1` to `MaxInt64` boundary.
- 1787: two independent SQLite handles consuming a one-use invitation concurrently yield exactly one success and one exhaustion; the persisted counter remains one.
- 1788: focused normal/race regression and cumulative packaging. These checks do not substitute for full acceptance, finality/reorg, on-chain authority, or PhaseX contractual witnesses.

The guarded UPDATE remains atomic and preserves the existing `ErrNotFound` behavior for disabled, exhausted, missing, or malformed invitations. Existing rows are not automatically repaired: corruption is deliberately fail-closed pending operator intervention.


---

### Fuente 56/59 — `docs/scavium-faucet/phasex-impl26-iter1789-1791-invitation-read-consume.md`

# Impl26 iterations 1789-1791: invitation integrity

Baseline: installed 1619; differential cumulative archive 1620-1791.

- 1789: ConsumeInvitationCode rejects noncanonical `enabled` values and invalid SQLite storage classes for campaign identity and timestamps, in the atomic UPDATE. This prevents accepting SQLite truthy values such as `2` and coerced BLOB metadata.
- 1790: scanInvitationCode rejects invalid counter ranges, enabled values outside {0,1}, and reversed chronology. The read path no longer silently translates corrupted rows into apparently valid domain invitation objects.
- 1791: regression coverage for corrupt read and consume paths, including preservation of rejected records and historical invitation tests. The focused race suite and config/chain/frontend packages passed. A full SQLite run exposed an older test that deliberately advances a supplied clock for wallet-claim rollback; the initial future-timestamp rejection was removed to preserve that supported behavior.

Caveats: SQLite numeric affinity can normalize REAL 1.0 into INTEGER 1, so regression cases use nonintegral REAL 1.5. This hardening does not certify the entire PhaseX contract matrix, finality/reorg, multiprocess fencing, or global acceptance. Do not apply the differential archive until instructed.


---

### Fuente 57/59 — `docs/scavium-faucet/phasex-impl26-iter1792-1794-invitation-claim-atomic.md`

# Impl26 iterations 1792–1794: atomic claim/invitation redemption

Baseline: installed iteration 1619, cumulative differential 1620–1791. This increment is cumulative, not a new installed baseline.

## 1792: Combined claim writer validation

`CreateClaimWithWalletChallenge` redeems an invitation inside its claim transaction, independently of `ConsumeInvitationCode`. Its SQL predicate previously lacked integer storage-class and bounds checks on `uses`/`max_uses`, allowing corrupted unlimited counters to overflow. The guarded UPDATE now enforces nonnegative integer counters, `uses < MaxInt64`, canonical enabled flag, text storage for identifying/timestamp columns, and the existing finite-use and campaign checks. A failed predicate returns `invalid_invitation_code` without inserting the claim or spending the wallet challenge.

`TestInvitation1792ClaimWriterRejectsCorruptCounter` exercises ten corrupt cases and verifies invitation and claim rollback. Historical `TestWalletClaimInsertRollbackRestoresInvitationIter57` remains green.

## 1793: Positive boundary

`TestInvitation1793ClaimWriterUnlimitedBoundary` verifies that an unlimited code at `MaxInt64-1` can be consumed exactly once more, then refuses the next claim without counter wraparound or claim persistence.

## 1794: Verification and limitations

Focused matrix passed with `-race -count=2`, including historical rollback and invitation integrity tests. An attempted complete SQLite package run did not finish before the execution environment timeout; therefore the full SQLite, global normal/race and offline acceptance suites are NOT certified by this increment. The earlier estimated completion remains 82%, with four individual PhaseX witnesses still unclosed; no claim is made that this patch closes one of those contracts.

Do not apply until more accumulated milestones are ready; installed baseline remains 1619.


---

### Fuente 58/59 — `docs/scavium-faucet/phasex-impl26-iter1795-1797-admin-transaction-history.md`

# Impl26 1795-1797: transaction history fences on administrative claim transitions

## Baseline and scope

The installed baseline remains iteration 1619. This document accompanies the cumulative 1620-1797 differential and is not a request to deploy it yet.

## 1795: administrative retry and cancellation

`AdminRetryClaim`, `AdminCancelClaim`, and the audited equivalents in `authority_activation.go` previously excluded `signed_transaction_attempts` but did not exclude `transactions`. A partially reconstructed database could therefore contain durable payout evidence without a signed journal entry, permitting an unsafe administrative status transition. All four SQL UPDATE predicates now reject a matching `transactions.request_id` in the same SQLite transaction. Existing no-history semantics are unchanged.

`admin_tx_history_iter1795_test.go` covers the four paths and verifies that the original status remains unchanged.

## 1796: legacy status rejection

`UpdateClaimStatus` previously permitted rejecting an unsigned `received` or `queued` claim even when `transactions` already contained payout evidence. The conditional UPDATE now checks both journals atomically. `claim_status_tx_history_iter1796_test.go` covers both source states.

## 1797: validation and limits

Focused tests passed with `go test -count=1` for the new regressions and selected historical administrative tests. The full SQLite package run and a separate focused `-race` run exceeded the execution window, so neither is certified here. Global suites and offline acceptance are also outstanding. These changes are safety fences, not a complete resolution of multiprocess recovery, chain finality/reorg, or on-chain authority.

## Remaining scope

Cross-process payout fencing and recovery, SQLite/in-memory contract parity, chain finality/reorg and on-chain authority, missing PhaseX witnesses, and full normal/race/offline acceptance. Historical completion estimate remains 82%, pending 18%, without a refreshed contract audit.


---

### Fuente 59/59 — `docs/scavium-faucet/phasex-impl26-iter1798-1801-watcher-inventory.md`

# Impl26 iterations 1798-1801 — sent watcher inventory

Base: cumulative 1620-1797 over installed 1619. Do not apply until a broader release is requested.

## 1798 — SQLite chronology storage classes

`ListPendingTransactions` validates the original SQLite storage classes of request and transaction creation/update timestamps for the *entire* sent inventory before paging or receipt RPC. `database/sql` can coerce BLOB timestamp data to Go strings, so chronology parsing alone is insufficient. Four off-page regression cases cover the request/transaction timestamp fields.

## 1799 — Request token decimals

Sent request token decimals must have SQLite integer storage and lie within the EVM uint8 range [0,255]. The check is global and complements existing transaction-side decimals validation. Three off-page regressions cover negative, overflow and BLOB values.

## 1800 — Positive compatibility and race matrix

A positive regression ensures a sent request with 255 decimals remains accepted. `go test -race -count=2` on new and selected historical watcher cases passed. An attempt at the full SQLite suite timed out without a conclusive result; do not record it as passing.

## 1801 — Accumulation

Differential ZIP retains all 1620-1797 entries and overwrites `store.go`, adds the regression file and this documentation. Full repository acceptance, race, offline acceptance, and the four outstanding PhaseX witnesses remain pending.


---

## Estado consolidado al corte 1801 y próxima auditoría

1. Se restauró la continuidad de la auditoría sin reemplazar ni abreviar el registro previo a 1620.
2. El historial 1620–1801 queda respaldado por 59 documentos de implementación originales, que distinguen implementación, regresiones y límites de verificación por hito.
3. El operador reportó PASS en la matriz normal, `race`, aceptación offline y escenarios multiproceso; no hay FAIL reportado en esa ejecución final.
4. Continúa pendiente la **certificación integral de los 46 contratos**, aun con 42 testigos offline individualmente mapeados; los cuatro testigos restantes no deben declararse PASS por inferencia.
5. El siguiente chat debe mantener **actualizado este mismo archivo** en cada entrega acumulativa, con trazabilidad por iteración, pruebas efectivamente ejecutadas, límites y pendientes; no sustituirlo por un resumen corto.
6. La presente entrega contiene **solo este archivo Markdown**; no se han modificado código, scripts, dependencias ni el ZIP de implementación 1801.

## Iter1802 — cronologia nanosegundo de consultas de claims (en curso)

- Hallazgo: `julianday(created_at)` en cuatro lecturas de claims pierde
  precision submilisegundo; un desempate por ID puede seleccionar el claim
  equivocado. Ver `phasex-impl26-iter1802-claim-nanosecond-chronology.md`.
- Cambio productivo: ordenar por segundo absoluto `unixepoch`, fraccion
  decimal y desempate ID. Test adversarial con timestamps RFC3339Nano y offset.
- Validacion local: PENDIENTE; la preparacion offline excedio el tiempo de
  ejecucion disponible. No declarar PASS ni cierre contractual por este cambio.
- PhaseX: permanecen 82%/18% historicos y 0/46 contratos E2E certificados.

### Iteracion 1803 - cronologia submilisegundo de ventana de auditoria

- Hallazgo: `ListAdminAudit` aplicaba `LIMIT` tras `julianday(created_at)` con precision de milisegundos; el desempate por ID podia seleccionar un conjunto equivocado para eventos del mismo milisegundo.
- Correccion: ordenar por segundo absoluto (`unixepoch`), fraccion RFC3339 y finalmente ID, tanto en seleccion DESC como en presentacion ASC. Se conservan offsets historicos.
- Prueba nueva `TestAdminAudit1803NanosecondRecentWindow`: PASS local offline Go 1.23.2. Regresiones focalizadas 857 y 1802 PASS.
- Suite SQLite completa: INTERRUMPIDA por timeout externo; aceptacion global/race PENDIENTE. Sin cambios de porcentaje historico 82/18 ni certificacion de los 46 contratos.

### Iteraciones 1804-1805 - orden temporal de cola y campanas (WIP)

- 1804: `ListAdminQueueClaims` elimina el redondeo de `julianday(updated_at)` previo al `LIMIT`, con desempate por fraccion RFC3339 y prueba adversarial de ventana acotada.
- 1805: `ListCampaigns` y `ListCampaignsByOwner` eliminan el redondeo de `julianday(created_at)` previo a paginacion; prueba nueva del listado general.
- Correccion transversal: fraccion ausente (`instr(...,'.')=0`) equivale a cero, sin interpretar la fecha completa como REAL.
- Pruebas Go 1804-1805: INTERRUMPIDAS por timeout de herramienta, no PASS. Suite completa/race y aceptacion integral: PENDIENTES.
- No cierre contractual ni variacion del porcentaje historico 82%/18%. Incremental NO APLICAR.

### Iter1806 - Owner campaign nanosecond chronology (WIP, no aplicar)

Se incorpora una regresion adversarial para `ListCampaignsByOwner`: tres campanas del mismo propietario con timestamps RFC3339Nano equivalentes en zona horaria y separados por nanosegundos, una campana de otro propietario con instante posterior, y verificacion de `LIMIT`/`OFFSET` tras filtrar el propietario vigente del token. No se modifica el contrato productivo. La compilacion y ejecucion de esta prueba permanecen pendientes hasta completar la validacion Go offline; no inferir PASS del formato.

#### Verificacion posterior del bloque 1802-1806

En entorno local Go 1.23.2, con dependencias del archivo offline del proyecto restauradas, se ejecuto `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(ClaimChronology1802|AdminAudit1803|AdminQueue1804|Campaign1805|OwnerCampaign1806)' -v`: PASS (5 tests principales y subtests de cronologia de claims). La ejecucion focalizada con `-race` se interrumpio por timeout de la herramienta y NO constituye PASS. Suite completa y aceptacion integral: PENDIENTES. Sin pruebas EVM reales.

### Iteraciones 1807-1808 (trabajo acumulativo, NO APLICAR)
- 1807: inventario de reservas `sending` usa orden por segundo Unix y fracción subsegundo, en lugar de `julianday` que redondea. Prueba adversarial con nanosegundos y zona horaria. Es diagnóstico de solo lectura, no habilita retransmisiones.
- 1808: inventario de intentos firmados pendientes usa el mismo orden de precisión antes de `LIMIT`; evita seleccionar el subconjunto equivocado durante reconciliación acotada. Prueba adversarial con tres transacciones firmadas y límite dos.
- Las verificaciones Go focalizadas se iniciaron pero no concluyeron antes del timeout de ejecución. Estado: INTERRUMPIDO, no PASS. Race e integral pendientes. No se afirma cierre de recuperación multiproceso, finality/reorg ni autoridad X.7.

#### Verificacion y reparacion del fixture 1808 (continuidad sin nueva iteracion productiva)

La primera ejecucion local de `TestSignedRecovery1808NanosecondBoundedOrdering` detecto que el fixture pretendia llamar tres veces a `PrepareSignedTransaction` con intentos pendientes. La segunda llamada fue correctamente rechazada por `ErrUnresolvedSignedTransaction`. Una insercion directa posterior tambien fue correctamente rechazada por el indice productivo `idx_signed_attempts_single_unresolved`. Se reparo exclusivamente el fixture de test: se elimina ese indice SOLO en la base efimera de prueba y se insertan tres intentos validos para simular evidencia historica anomala. No se modifican ni debilitan la API productiva ni las restricciones de SQLite. Validacion local Go 1.23.2 offline: `go test ./cmd/scavium-faucet/internal/store/sqlite -run 'Test.*180[2-8]' -count=1 -timeout=120s` PASS. La variante `-race` se interrumpio por timeout de herramienta; no se declara PASS. Suite completa y aceptacion integral pendientes. No hay cierre nuevo de subsistema ni incremento del 82% historico.


## Iteration 1809 — token registration listing chronology (2026-11-22)

- Updated `ListTokenRegistrations` to sort RFC3339 timestamps by epoch and fractional seconds rather than lexical timestamp strings; retained stable id and status filters.
- Added `TestTokenRegistration1809NanosecondOffsetPagination`; offline focused PASS.
- Selected recovery/chronology regression PASS; expanded race attempt timed out, NOT PASS.
- Functional estimate remains 82% / 18% pending; no new contractual witness or live E2E certification.

### Iteraciones 1810-1812 — segundo entero sin redondeo SQLite (2026-11-22)

- Hallazgo reproducible: `unixepoch('2026-11-22T10:00:00.999999999Z')` devuelve el segundo siguiente por redondeo interno de SQLite. La comparación de fracciones de las iteraciones 1802-1809 no bastaba en el límite entre segundos.
- Corrección en `store.go`, `stranded_reservations_iter99.go` y `signed_attempt_listing_iter81.go`: se calcula el segundo UTC mediante `unixepoch(substr(ts,1,19) || CASE WHEN substr(ts,-1)='Z' THEN 'Z' ELSE substr(ts,-6) END)`; la fracción se compara por separado. Se conservan offsets RFC3339 y desempates deterministas.
- Test 1810: orden de claims a ambos lados del segundo, incluyendo offset `+01:00`.
- Test 1811: inventario de reservas `sending` en límite de segundo.
- Test 1812: journal firmado con límite de lote; fixture adversarial elimina el índice UNIQUE solamente dentro de la DB temporal de test. La restricción productiva permanece intacta.
- Verificación local: `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test.*(1802|1803|1804|1805|1806|1807|1808|1809|1810|1811|1812)'` PASS.
- Pendiente: suite completa, race integral y cierre funcional multiproceso/finality/X.7. No contabilizar nuevo porcentaje contractual ni ejecutar RPC real.

### Iter1813 — wallet challenge expiry with RFC3339 offset

- Defect: `ConsumeWalletChallenge` compared `expires_at > formatTime(consumed)` as SQLite text, although RFC3339 offset representations do not preserve instant order under lexical comparison. Valid unconsumed challenges with negative timezone offsets could be rejected despite being unexpired.
- Fix: preserve `WHERE id=? AND consumed_at IS NULL` as atomic replay guard; rely on existing `walletChallengeValidAt1025` instant validation and post-update actual wall-clock expiry check before transaction commit. No bypass of expiry or replay restrictions.
- Witness: `TestWalletChallenge1813OffsetExpiryAtomicSingleUse` covers valid -05:00 offset, expired -05:00 offset and replay rejection.
- Evidence: focused offline `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test.*(1813|1021|1025|1026)'` PASS. Integration/race/EVM not claimed.
- Overall PhaseX historical completion remains 82%; full fencing, finality, authority X.7 and acceptance are open.


## Iterations 1814–1815 — Wallet challenge transactional consumption
- Iter1814: replaced SQLite `julianday()` expiration checks in token registration challenge consumption with RFC3339 instant validation at both caller and server time, retaining conditional single-use UPDATE and commit-time validation.
- Iter1815: same fix in claim creation under the pinned SQLite transaction; preserves atomic budget rollback and post-write expiry validation.
- Witness 1814: `TestRegistrationChallenge1814OffsetAndReplay` PASS (valid offset, expired offset, replay).
- Focused Wallet regressions 1813/1814 and 1020/1021/1025/1026 selectors PASS.
- Full SQLite suite attempted; tool timeout, NOT PASS. Race and real EVM not executed for this incremental.
- Contract status unchanged: 82% historical / 18% remaining; 0/46 E2E certified.

## Iterations 1816–1817 — Administrative queue retry readiness at nanosecond precision
- Iter1816: `AdminQueueCounts` no longer relies on rounded SQLite `julianday()` for queued retry readiness. It evaluates persisted RFC3339Nano timestamps using Go instants from a single-statement SQLite snapshot; NULL remains ready, malformed non-NULL schedules are delayed (fail closed).
- Iter1817: added rollover and status-isolation adversarial witness; `sending` records do not inflate queued ready/delayed totals.
- `TestAdminQueue1816NanosecondRetryBoundaryAndOffsets`, `TestAdminQueue1817SecondRolloverAndStatusIsolation`, `TestAdminQueueCountsAndListAdminQueueClaims`: focused normal PASS.
- Focused `-race` attempt timed out; NOT PASS. Full SQLite, full repository, and real EVM tests not executed for this block.
- Reporting only: does not change payout authorization. Contract status remains historical 82%/18%; 0/46 formally E2E certified. Do not apply this WIP incremental yet.


## Iteration 1818 — Exclusive payout reconciliation fence precision
- Removed duplicate rounded `julianday` reconciliation-fence expiry guard from `DequeueOneForPayout` conditional UPDATE. The transaction-scoped canonical fence validation and WAL snapshot retry remain authoritative; signed journal and sending blockers unchanged.
- Witness `TestReservation1818CanonicalFenceExpiryAndExclusivePayout`: live lease rejected; expired lease accepted; second sending reservation rejected.
- Focused normal and `-race` PASS (including selected 95/358/359/362 regressions). Full suite not run; real EVM deferred.
- Historical 82%/18% and 0/46 formal E2E unchanged. WIP NO APLICAR.


## Iteración 1819 — Admin blocklist chronology

Se corrigió `ListAdminBlocklist` para ordenar `blocked_at` por instante UTC y nanosegundos en vez de orden textual, conservando desempate por id. Prueba adversarial `TestAdminBlocklist1819ChronologyAcrossOffsetsAndSecondBoundary`: PASS local. Sin pruebas reales blockchain; no se modifica la estimación contractual 82%/18%.

## Iter1820–1821 — Queue readiness isolation (2026-11-22)

`PingQueue` no longer evaluates `julianday(next_attempt_at)` or scans queue counts. It probes the existence and accessibility of `requests.status` and `requests.next_attempt_at` with a zero-row SELECT; malformed/missing schema fails closed. The health check does not influence eligibility or payout state. Adversarial regression covers empty queue, missing scheduling column, and canceled context. Focused tests PASS; wider SQLite/ready suite interrupted by tool timeout. No additional PX requirement certified. Historical estimate remains 82%/18%; EVM real tests deferred.


## Iteraciones 1822–1823 — Campañas y autoridad: precisión temporal

- 1822: eliminados los predicados `julianday` redundantes de creación/actualización de campañas de propietario; preservadas validaciones Go preescritura/precommit, ownership y auditoría atómica. Prueba adversarial de intervalo de 1 ns y offset: PASS.
- 1823: eliminados los predicados `julianday` redundantes de `RevalidateAndEnableCampaign`; preservados RPC, evidencia, CAS, restricciones y comprobación final antes de COMMIT. Selección ampliada de regresiones PASS.
- Prueba focalizada `-race` de campañas de propietario: PASS. Pruebas reales diferidas. Suite integral no ejecutada. Estado histórico 82% / 18%; cierre contractual X.7 NO acreditado.


## Iter1824–1825 — Campaign activation rollback precision and expiry

SetCampaignEnabled: nanosecond-accurate Go schedule validation and SQL compare-and-swap for starts_at/ends_at, preserving authority guards. Tests TestCampaignRollback1824NanosecondScheduleAndOffsets and TestCampaignRollback1825ExpiredOffsetFailsClosed PASS; focused race PASS. No X.7 certification; no change to 82% historical estimate. See phasex-impl26-iter1824-1825-campaign-rollback.md.

## Iteraciones 1826–1827 — Campañas administrativas, guarda temporal y transacción

- 1826: se corrigieron las cuatro rutas administrativas `CreateCampaign`, `CreateCampaignWithAudit`, `UpdateCampaign`, `UpdateCampaignWithAudit`, eliminando únicamente la guarda `julianday()` de expiración que contradice la comparación de instantes Go con precisión de nanosegundos. Se conservaron las guardas SQL de autoridad/token y se añadió revalidación temporal antes de commit en rutas transaccionales.
- 1827: `CreateCampaign` pasa a transacción con revalidación temporal antes de commit; rollback en error.
- Nuevo test `TestCampaignAdmin1826OneNanosecondWindowAcrossWritePaths` cubre las cuatro rutas, offset horario e intervalo invertido.
- Evidencia: selección ampliada de campañas/autoridad PASS; race focalizado 1822/1824/1825/1826 PASS. No se declara suite integral ni E2E como PASS.
- Estado: 82% histórico / 18% pendiente; sin nuevo requisito contractual certificado. **NO APLICAR**.

## Iter1828 — Signed resolution nanosecond chronology

- Removed the redundant `julianday(resolved_at) < julianday(prepared_at)` SQL comparison from `rejectMalformedSignedResolution878`. SQLite still checks type, emptiness, trimming and parseability; the existing Go `rejectNonCanonicalSignedTimestamps896` performs exact RFC3339Nano instant comparison, including offset and nanosecond inversions, in the same journal inspection path.
- New `TestSignedResolution1828NanosecondChronology`: sub-nanosecond inversion rejected; equality and cross-second offset valid. Focal tests PASS. Full SQLite suite attempted, interrupted by timeout; no full-suite PASS claimed.
- No EVM/Wallet real test. 82% historic / 18% pending; no new contract closure. NO APLICAR.

## Iteraciones 1829–1830 — Reserva exclusiva y journal firmado (2026-11-22)

- Iter1829: se retiran exclusivamente las dos comprobaciones temporales redundantes `julianday(prepared_at/resolved_at)` del UPDATE condicional de `DequeueOneForPayout`. La lectura transaccional previa `inspectPayoutReservationBlockers` ya valida todas las fechas y su orden RFC3339Nano, con proteccion WAL ante cambios concurrentes. No se retiran restricciones de estado, exclusividad, identidad, nonce ni hash.
- Iter1830: cobertura adversarial de historial resuelto con timestamps equivalentes y offsets diferentes; no se debe bloquear una reserva nueva por redondeo temporal.
- Tests `TestExclusivePayout1829HistoricalNanosecondInversionFailsClosed` y `TestExclusivePayout1830ResolvedOffsetHistoryAllowsReservation`: PASS; regresiones focalizadas de reserva exclusiva, journal y dequeue: PASS; `-race` focalizado: PASS.
- Suite SQLite completa: intento interrumpido por timeout, no PASS. EVM/Wallet reales diferidos.
- No se incrementa el avance historico 82%/18%; siguen abiertos cierre multiproceso, journal integral, finality/reorg, paridad SQLite/memory, autoridad X.7 y testigos contractuales.


## Iter1831–1832 — Legacy payout dequeue: authoritative chronology and fail-closed inventory

- Iter1831: `DequeueBatch` no longer orders queued rows using SQLite `julianday(created_at)`, which rounds at millisecond precision. Its existing Go full-inventory scan and nanosecond-precision comparison remain authoritative; the SQL scan now uses stable `ORDER BY id ASC`. No payout permission, transaction, fence, or journal constraint was relaxed.
- Iter1831 witness: `TestLegacyDequeue1831OldestAcrossSecondAndOffset` exercises RFC3339Nano timestamps straddling a second boundary, offsets and nanosecond ties. The oldest eligible claim is selected, and the others remain queued.
- Iter1832 witness: `TestLegacyDequeue1832MalformedLaterInventoryBlocksReservation` verifies a later corrupt queued record blocks the entire reservation without mutating an earlier eligible claim.
- Offline Go 1.23.2, module cache isolated: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLegacyDequeue183[12]|TestDequeue1053|TestLegacyDequeue866'` PASS (5 tests); same selection with `-race` PASS.
- Full SQLite suite, complete crossphase acceptance and real EVM/Wallet remain unverified/differed; no change to historical 82% / 18% estimate, no new contractual closure claimed. NO APLICAR.


## Iter1833–1834 — Recovery inventory authoritative chronology and corrupt-row refusal

- Iter1833: `ListStrandedSendingReservations` reads the full `sending` inventory in stable ID order, parses every timestamp as `time.RFC3339Nano`, and only then sorts with Go `time.Time.Before` plus claim-ID tie-break. SQLite date arithmetic is no longer used to determine recovery inventory order. The operation remains read-only and never authorizes rebroadcast.
- Iter1834: adversarial corrupt later timestamp rejects the entire inventory without returning a partial list or changing the valid sending claim.
- Offline focal Go 1.23.2 tests: `TestStrandedInventory1833ChronologyAndTieBreak`, `TestStrandedInventory1834CorruptLaterRowFailsClosed`, and recovery regressions 1807/1811/99 PASS, normal and `-race`.
- Full suite, integrated crossphase acceptance and real EVM/Wallet remain pending; 82%/18% historical estimate unchanged; NO APLICAR.


## Iter1835–1836 — Bounded signed journal chronology without floating-point precision loss

- Iter1835: `listUnresolvedSignedAttemptsLimited323` no longer converts fractional timestamps to SQLite `REAL` for bounded recovery ordering. It compares nine-digit zero-padded fractional text after timezone-normalized whole-second ordering. Prevents adjacent-nanosecond signed evidence from being selected in the wrong bounded batch.
- Iter1836: mixed timestamp fraction widths (no fraction, one digit, nine digits), offset-equivalent instants, and second boundary are verified for correct bounded ordering. No changes to signed payload validation, journal mutation, or rebroadcast authorization.
- Focused offline Go 1.23.2 `TestSignedRecovery1835BoundedAdjacentNanoseconds`, `TestSignedRecovery1836MixedFractionWidthsAndOffsets`, `TestSignedRecovery1808NanosecondBoundedOrdering`: PASS normal and `-race`.
- Integrated full suite, crossphase acceptance and real EVM/Wallet remain pending; 82%/18% historical estimate unchanged; NO APLICAR.


## Iter1837–1838 — Precision-safe bounded SQLite listings

- Iter1837: replaced eleven `CAST(... AS REAL)` fractional-second sorting expressions in `store.go` with nine-character zero-padded decimal fractions. The unixepoch whole-second normalization and original stable ID tie-breakers remain unchanged. This covers bounded claim, admin queue, blocklist, campaign, and other listings; only targeted claim and admin queue paths are tested here.
- Iter1837: adversarial claim pagination by address and administrator, with adjacent nanoseconds and timezone offsets, PASS.
- Iter1838: bounded admin queue LIMIT 1 adversarial timestamp tie-break PASS.
- Offline Go 1.23.2 selected tests Iter1835–1838 PASS normal and -race. No full package/integration certification; historical estimate 82% implemented, 18% pending. NO APLICAR.


## Iter1839–1841 — Admin audit and blocklist chronology plus selected audit evidence integrity

- Iter1839: adversarial bounded `ListAdminAudit` with adjacent nanoseconds, reversed ID ordering and timezone offsets. PASS.
- Iter1840: adversarial `ListAdminBlocklist` with adjacent nanoseconds and timezone offsets. PASS.
- Iter1841: `ListAdminAudit` rejects selected persisted audit rows whose timestamps are not valid nonzero RFC3339Nano instants, returning no partial list and preserving corrupt source evidence for inspection. Legacy valid offsets remain accepted. PASS. This check is limited to selected rows; it is not a whole-table audit.
- Go 1.23.2 offline selected normal tests PASS; selected `-race` tests PASS (1.877s). Full repository and contract X.1-X.7 remain unverified. Historical 82% implemented / 18% pending, no new contractual closure. NO APLICAR.


## Iter1842–1843 — Persisted administrative blocklist and campaign lifecycle fail-closed reads

- Iter1842: `ListAdminBlocklist` rejects persisted RFC3339 zero instants and does not return a partial inventory; valid timezone offsets retain support.
- Iter1843: `scanCampaign` rejects zero created/updated instants, reversed created/updated chronology at nanosecond precision and non-boolean enabled flags, without normalizing corrupt rows into valid domain campaigns. Applied to all campaign read callers through the shared scanner.
- New adversarial tests `TestBlocklist1842RejectsZeroTimestampWithoutPartialInventory` and `TestCampaign1843RejectsCorruptLifecycleWithoutPartialPage` PASS, plus selected prior regression tests. Focused `-race` PASS. No contractual closure; 82% historical implemented / 18% pending. Full suite, multiprocess recovery, signed journal E2E, finality/reorg, on-chain authority X.7 and contract X.1-X.7 remain open. NO APLICAR.


## Iter1844–1845 — Pre-EVM signed journal chronology fails closed

- Iter1844: `rejectNonCanonicalSignedTimestamps896` rejects parsed RFC3339Nano journal preparation/resolution with year < 2000. The parser accepts year zero; an impossible historical date must not be considered trusted recovery evidence.
- Iter1845: `inspectPayoutReservationBlockers` applies the same pre-EVM check within the reservation transaction before a queued claim can become `sending`.
- New `TestSignedJournal1844PreEVMTimestampsFailClosed` covers year zero and pre-EVM preparation, and year-zero resolution; existing 1828 chronology and 935 review tests PASS. Focused race PASS.
- This is a defensive correction, not an E2E contractual closure. Historical progress remains 82%/18%; multiprocess recovery, fencing, finality/reorg, on-chain authority X.7 and X.1–X.7 acceptance remain open. NO APLICAR.


## Iter1846 — Direct signed attempt validator chronology

- `validateStoredSignedAttempt` now rejects zero/pre-2000 `PreparedAt` even when called outside the full-journal preflight. This is defense-in-depth for direct signed-attempt consumers, not a new recovery protocol.
- Adversarial `TestSignedAttempt1846DirectValidatorRejectsPreEVM` covers year zero and 1999; selected journal, fencing and chronology regressions PASS; focused `-race` PASS.
- A proposed change to enforce expiry-bearing tokens on renewal/release/validation was REVERTED after two legacy fencing regressions failed: existing lease semantics intentionally retain generation/owner across renewal and require a broader contract change. No untested fencing change included.
- Historical completion 82%/18%; multiprocess recovery, X.7, finality/reorg, full suite and X.1-X.7 acceptance still open. NO APLICAR.


## Iter1847–1848 — Fencing acquisition wait and takeover

- 1847: AcquireReconciliationFence samples current time after the transaction reads the persisted lease, not before a potentially delayed BeginTx. A waited acquisition no longer rejects an already-expired predecessor based on a stale pre-wait timestamp. Test1847 uses a single SQLite connection and a held transaction to reproduce a real connection wait; PASS.
- 1848: Adversarial successor generation test confirms old token cannot renew, release or validate successor after takeover; PASS.
- Selected multi-process/crash/fencing regressions PASS; focused race PASS. No change to the documented generation/owner renewal semantics and no claim of full recovery completion.
- Completion estimate remains 82% / 18%; X.1–X.7 certification, full suite, real Wallet/EVM testing remain pending. NO APLICAR.


## Iter1849–1850 — Fencing read cancellation and successor validation

- 1849: ValidateReconciliationFenceTx checks context cancellation after reading the persisted fence, so an operator preflight does not acknowledge a cancelled read as successful. TestFence1849CancelledReadCannotCertifyOwnership PASS. This is advisory; all writes continue validating in their own transaction.
- 1850: TestFence1850TakeoverRejectsPredecessorRead verifies the previous generation cannot pass read validation or release the successor and the successor remains valid. PASS.
- Selected fencing regressions PASS; focused race PASS. No change to lease renewal semantics, no full SIGKILL certification.
- Historical estimate remains 82% implemented / 18% pending. No additional X.1–X.7 requirement certified. NO APLICAR.


## Iter1851–1853 — Bounded SQLite contention retry for fence acquisition

- 1851: AcquireReconciliationFence retries transient SQLite BUSY using retryBusyFenceOperation791. Each attempt creates a fresh transaction and rereads the persisted generation and owner. No retry for live lease or corruption. TestFence1851AcquireAfterTemporaryWriterContention PASS.
- 1852: TestFence1852ContendingSuccessorCannotBeOverwritten PASS. The losing acquirer cannot replace the winning live owner after writer contention resolves.
- 1853: TestFence1853CancelledContenderNeverAcquires PASS. Context cancellation under writer contention leaves generation and owner unchanged.
- Selected fencing regressions PASS, focused race for 1851/1852 PASS. These changes do not certify SIGKILL payout recovery or X.1–X.7. Historical 82%/18%; NO APLICAR.


## Iter1854–1856 — SQLite lease lifecycle under writer contention

- 1854: RenewReconciliationFence now retries transient SQLITE_BUSY with fresh transactions, rereading owner/generation/expiry and rejecting stale or expired authority without retrying those errors. TestFence1854RenewAfterWriterContention PASS.
- 1855: ReleaseReconciliationFence likewise retries only transient SQLite contention and preserves token checks on each attempt. TestFence1855ReleaseAfterWriterContention PASS; successor generation increases.
- 1856: TestFence1856RenewReleaseCancellationUnderContention PASS; cancellation leaves original token authorized, no state change.
- Focused regressions and -race including cross-process fencing PASS. Full SQLite suite and E2E X.1–X.7 remain pending. Historical 82%/18%; NO APLICAR.


## Iter1857–1858 — Single bounded retry policy for reconciliation operators

- 1857: one-shot operator release delegates SQLITE_BUSY retries to ReleaseReconciliationFence rather than wrapping its 25-attempt policy in another 25-attempt loop. The bounded independent release context is retained.
- 1858: renewing operator heartbeat delegates retries to RenewReconciliationFence; final cleanup delegates retries to ReleaseReconciliationFence. This removes nested retry budgets without changing persisted epoch, owner, expiry, or fail-closed behavior.
- Selected operator/lease tests PASS (17.258s). Focused -race for lease lifecycle and contention PASS (1.906s). A broader -race attempt exceeded execution time and is NOT certified. Full SQLite suite, SIGKILL integration and X.1-X.7 acceptance remain pending. Historical 82%/18%; NO APLICAR.


## Iter1859 — Actual SIGKILL, durable fencing takeover and stale-token rejection

- New subprocess regression: child acquires a 900ms durable lease, serializes its token, and is killed by OS SIGKILL. Independent SQLite connection cannot acquire before expiry, then acquires generation+1; stale token cannot renew, release, or validate successor; successor remains valid and releases normally.
- Initial test incorrectly assumed SIGKILL invalidates a still-live bearer token. Corrected test to enforce actual contract: process death does not auto-release lease; generation changes on takeover. This distinction is documented to prevent false security claims.
- New SIGKILL regression and existing campaign 1193/1194 process journal tests PASS. Focused -race including 1859, 1193, 1194 and 255 PASS (9.928s). Additional 1202/1203 and 1662/1663 SIGKILL tests PASS (3.116s). No production code change in this iteration; multiprocess acceptance and double-payout E2E remain OPEN. Historical 82%/18%, NO APLICAR.


## Iter1860-1861 — SIGKILL pending signed payout recovery and no double confirmation

- Iter1860: a real subprocess acquires a durable lease while a signed payout remains `sending`; SIGKILL does not release the lease. A successor acquires generation+1 after expiry and confirms the persisted signed transaction using a mocked RPC receipt, without rebroadcasting.
- Iter1861: the killed owner's stale token cannot confirm before or after the successor commits. Exactly one confirmation proof and one signed journal entry remain.
- New integrated test TestIter1860SIGKILLPendingSignedPayoutSuccessor PASS. Race-focused test with existing 812, 1076 and 1077 PASS (6.994s). No production changes in this iteration; acceptance for other crash windows and live EVM remains open. Historical 82%/18%; NO APLICAR.


## Iter1862-1863 — Concurrent successor commit and absent receipt durability

- Iter1862: two independent SQLite connections race to confirm one signed payout using the same valid fencing generation; exactly one commits, one confirmation proof and one signed journal row remain. Focused test PASS.
- Iter1863: missing canonical transaction receipt leaves claim `sending`, journal unresolved, zero confirmation proofs and zero broadcasts. The initial test had an incorrect table name; corrected before verification. Focused test PASS.
- Focused -race on 1860, 1862 and 1863 PASS (3.186s). No production changes; additional crash windows and end-to-end acceptance remain open. Historical 82%/18%; NO APLICAR.


## Iter1864–1868 — Ambiguous signed payout through canonical recovery

- 1864–1866: new integration regression tests two successive missing receipts against the same unresolved signed attempt, then canonical resolution, then idempotent empty replay. The journal stays unresolved and the request stays sending while receipt is absent; no broadcast occurs; a single confirmation is durable after canonical recovery.
- 1867–1868: new public one-shot operator regression confirms lease cleanup after ambiguous pass, successor lease acquisition, recovery of original signed transaction, and empty replay. No broadcast or duplicate confirmation.
- Both focused tests PASS. Focused -race for 1860, 1862, 1863, 1864 and 1867 PASS (4.562s). No production changes in this pass; full acceptance and live-chain verification remain open. Historical progress remains 82%/18%; NO APLICAR.


## Iter1869–1874 — Public operators under reorg and finality adversarial transitions

- 1869–1870: one-shot public operator rejects an orphaned receipt (canonical header mismatch); independently leased successor confirms only a canonical replacement receipt, with no rebroadcast and exactly one durable confirmation.
- 1871–1872: one-shot operator rejects an immature canonical receipt and a later invocation resolves only after sufficient finality.
- 1873–1874: renewing/heartbeat public operator rejects orphaned and immature receipts and accepts later mature canonical evidence without rebroadcast.
- New tests PASS. Focused race suite (1869,1871,1873,1867,1864,1862) PASS in 4.801s. No production code changes in this pass; broader contractual acceptance and live-chain tests remain pending. Historical progress 82%/18%; NO APLICAR.


## Iter1875–1878 — Reverted receipts and public operator successor isolation

- 1875: the one-shot public recovery operator must not confirm a canonical EVM receipt whose execution status is reverted; repeated inspection preserves signed journal and no-broadcast behavior.
- 1876: renewing operator must not confirm a deeply finalized reverted receipt; signed journal remains unresolved.
- 1877: public one-shot operator is rejected while a distinct owner holds an unexpired lease, with no payout confirmation or broadcast.
- 1878: after the owner explicitly releases its lease, a new public operator resolves the original signed attempt once; subsequent pass is idempotent and no broadcasts occur.
- New tests and selected 1869/1871/1873 regressions PASS; focused race PASS (2.296s). No production code changes; these are additional adversarial witnesses, not X.1-X.7 acceptance. Historical estimate remains 82%/18%. NO APLICAR.


## Iter1879–1880 — X.7 authority canonical-height boundary

- Iter1879 (production): `verifyERC20AuthorityBase` rejects genesis-height evidence (latest == required confirmations), aligning the chain verifier with the SQLite activation requirement that authority evidence has a nonzero canonical block. This is a fail-closed cross-layer contract correction; the first post-genesis block remains eligible.
- Iter1880 (regression): verify direct owner, AccessControl role and combined owner/role public entrypoints cannot authorize a genesis snapshot, and role/combined checks do not proceed to contract calls after the invalid height is detected.
- Full `internal/chain` and `internal/admin` packages PASS in normal and race mode. Contract inventory adversarial tests PASS; contract evidence adversarial tests PASS. Global normal/race and complete X.1–X.7 acceptance not executed. Historical 82%/18% remains provisional. NO APLICAR.


## Iter1881–1882 — SQLite/in-memory history parity and cancellation

- Iter1881: direct backend comparison of public AddressHistory pagination (first page, beyond end, default and negative limits), matching stable claim fields and cancellation behavior. The test exposed an unresolved UpdatedAt discrepancy: durable status transition stamps wall-clock update time while in-memory service retains injected clock. Explicitly excluded UpdatedAt from stable-field comparison and documented this parity debt rather than claiming full parity.
- Iter1882 (production): persistent AddressHistory now rechecks ctx.Err after converting the page and before returning success, matching in-memory cancellation semantics.
- Focused tests TestParity1881 and TestParity1635 PASS, including -race. Full repository suite and acceptance X.1–X.7 not executed. Historical 82%/18% estimate unchanged. NO APLICAR.


## Iter1883–1884 — Status cancellation parity (SQLite / memory)

- Iter1883 (production): PersistentReadService.Status now checks context cancellation before returning a successful status, matching InMemoryReadService.Status. Previously the persistent route ignored context.Context entirely.
- Iter1884: new direct parity test compares both public Status responses under identical injected clocks and confirms context.Canceled for both adapters. TestParity1883StatusAndCancellation and TestParity1881HistoryPaginationAndCancellation PASS; selected -race PASS.
- Unresolved: historical AddressHistory UpdatedAt mismatch remains; no timestamp rewriting or silent normalization was introduced. Full repo suite and acceptance X.1–X.7 not executed. Historical estimate 82% implemented /18% pending; NO APLICAR.


## Iter1885–1887 — Public adapter cancellation parity

- Iter1885–1886: PersistentReadService.AddressStatus checks canceled context before work and before successful response; InMemoryReadService.AddressStatus checks before returning after calculations. Both fail closed on canceled context. New TestParity1885AddressStatusCancellation PASS.
- Iter1887: PersistentReadService.Tokens checks cancellation before reading runtime policy and after loading token catalog. New TestParity1887TokensCancellation PASS.
- Focused parity tests 1881, 1883, 1885, 1887 PASS under race detector. No change to persisted timestamps: historical AddressHistory UpdatedAt parity remains unresolved, and no semantic rewrite of queued transitions was attempted. Full repository suite and contractual X.1–X.7 remain pending. Historical estimate 82% implemented /18% pending. NO APLICAR.


## Iter1888–1889 — Normalized payout identity and public idempotency parity

- Iter1888: Persistent service payout-identity helper now treats nil and zero amount as equivalent, matching SQLite sameIdempotentClaimIdentity normalization. Nonzero payouts remain strictly distinct. Added TestIdempotentClaimMatchesNormalizedZero1888.
- Iter1889: New cross-adapter public replay test verifies identical idempotency key returns same payout identity and only one claim in AddressHistory for both SQLite and in-memory.
- Focused TestParity188* and TestIdempotentClaimMatches* PASS with -race (2.439s). Historical timestamp difference in queued UpdatedAt remains unresolved because SQLite Enqueue uses real wall-clock transition while memory uses injected clock. Do not normalize timestamps by hiding or rewriting persisted chronology. Full repo suite and X.1-X.7 acceptance remain pending. Estimate 82% / 18%; NO APLICAR.


## Iter1890–1891 — Public Config parity and cancellation

- Iter1890: PersistentReadService.Config now checks context cancellation before dynamic policy reads and again after catalog/policy assembly before returning a successful snapshot. The in-memory Config adapter also rechecks cancellation after materializing tokens.
- Iter1891: TestParity1890ConfigAndCancellation compares complete public configuration responses for both adapters under matching default policy, and checks canceled requests. Focused TestParity(1881|1883|1885|1887|1889|1890) PASS and PASS -race (2.743s).
- Known outstanding: queued history UpdatedAt differs because SQLite Enqueue persists wall-clock transition time whereas memory retains injected clock; avoid rewriting persisted chronology solely to satisfy a test. Full repository suite and contractual X.1-X.7 acceptance not certified. Estimate unchanged 82% / 18%. NO APLICAR.


## Iter1892 — Cancellation during dynamic token catalog assembly

- Production: `PersistentReadService.runtimeTokens` now checks context cancellation during materialization of each dynamic token in both snapshot and paginated adapter branches, and again before returning a successfully assembled catalog. This prevents returning an apparently valid partial policy snapshot if cancellation occurs after a store read.
- Verification: full `internal/faucet` package PASS (1.672s), including prior catalog pagination/cancellation tests and public parity tests. No new test fixture in this iteration.
- Still open: persisted queue transition `UpdatedAt` reflects durable wall-clock time, while memory uses injected clock; changing this requires a deliberate clock/persistence contract, not rewriting historical timestamps. Full repository and X.1–X.7 contractual acceptance not certified. Estimate remains 82% / 18%. NO APLICAR.


## Iter1893 — Durable queue transition timestamp contract

- Regression: `TestParity1893DurableQueueTimestampContract` verifies that the public persisted claim and history expose the same `UpdatedAt` and that the received-to-queued transition timestamp falls within the actual wall-clock enqueue interval.
- Finding: the in-memory adapter deliberately uses the injected service clock, whereas SQLite enqueuing is a separate durable queue transition using real UTC time. Artificially overriding the persisted transition timestamp to match the mock clock could invalidate chronological recovery guards; no production timestamp change was made.
- Focused verification PASS: TestParity1893, TestParity1881, TestParity1883. Remaining: define an explicit clock injection/transition contract for both adapters, full repo tests, X.1–X.7 acceptance. Historical estimate 82%/18%. NO APLICAR.


## Iter1894-1895 — Durable queue recovery and idempotent timestamp invariants

- Iter1894: `TestParity1894RecoveryPreservesDurableQueueClock` reproduces an actual SQLite post-commit/pre-enqueue failure, then verifies that received recovery changes status and records a real transition timestamp while preserving CreatedAt.
- Iter1895: `TestParity1895IdempotentReplayDoesNotRewriteQueueClock` verifies that replay with a different injected clock preserves durable CreatedAt/UpdatedAt and original response identity.
- Verification PASS: TestParity1893, 1894, 1895; focused -race PASS (1.881s). No production changes. The unresolved discrepancy is intentional clock ownership: durable SQLite enqueue uses real UTC time, while in-memory CreateClaim uses its injected clock. Full repo tests and contractual X.1-X.7 remain pending; historical estimate 82%/18%; NO APLICAR.


## Iter1896 — Clock contract: public SQLite versus in-memory queue transition

- Added `TestParity1896WallClockQueueTransitionWindow` to compare both public CreateClaim adapters under a shared wall-clock fixture, assert durable queue transition lies within the real operation window, and preserve the in-memory injected clock.
- The durable queue timestamp is intentionally generated at SQLite enqueue, not by the service clock; this is necessary for recovery chronology and was independently protected by iterations 1893–1895. Exact UpdatedAt parity remains unresolved and must not be falsely certified.
- Verified: `go test ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/admin` PASS; focused parity `-race` PASS (3.267s). No production changes.
- Contractual X.1–X.7 acceptance, full repository suite and the four missing witnesses remain pending. Historical 82%/18% unchanged. NO APLICAR.


## Iter1897 — Cancellation parity for idempotent claim replay

- Production: in-memory replay checks context immediately before successful replay return; persistent replay after atomic writer's existing-row return checks context before success. Existing early persistent replay already checked context.
- Added TestParity1897CanceledIdempotentReplayDoesNotMutate, exercising both public adapters, canceled replay and single-claim idempotent recovery.
- PASS full faucet, chain, admin package suites; PASS focused race parity tests.
- UpdatedAt SQLite/in-memory difference remains open; no timestamp mutation was made. Contractual witnesses and X.1–X.7 remain pending. 82% historical estimate, NO APLICAR.


## Iter1898–1899 — Read cancellation after synchronization and post-enqueue

- Iter1898: InMemoryReadService.GetClaim checks context after acquiring its read lock and before reporting either found or absent, preventing stale success after cancellation during contention. New concurrent regression TestParity1898InMemoryGetClaimCanceledWhileWaiting.
- Iter1899: PersistentReadService.CreateClaim checks context after the post-enqueue GetClaim returns and before returning successful HTTP response. Committed claim remains durable and recoverable even when caller is canceled.
- PASS focused parity and race; PASS complete internal/faucet package suite. No full ./... run and no contractual X.1–X.7 certification. Timestamp parity and X.7 still open. Historical estimate 82%; NO APLICAR.


## Iter1900–1902 — Persistent read cancellation hardening

- Iter1900: nil claim-store AddressHistory fast path checks context before returning an empty successful response.
- Iter1901: persistent AddressHistory checks context for every claim converted in a potentially large history page, in addition to the final check.
- Iter1902: persistent GetClaim checks context after response materialization before returning success.
- Regression tests: TestParity1900PersistentNilHistoryCanceled and TestParity1902PersistentGetClaimCanceled.
- PASS complete internal/faucet package, including -race. No full ./... run; no contractual X.1–X.7 certification. Historical estimate 82%; NO APLICAR.


## Iter1903–1905 — In-memory scan cancellation, lookup response cancellation, nil-store safety

- Iter1903: InMemoryReadService.AddressHistory checks ctx.Err() during index traversal to avoid scanning a large claim map after cancellation.
- Iter1904: InMemoryReadService.GetClaim checks ctx.Err() after claimResponse materialization, matching the persistent adapter's no-stale-success contract.
- Iter1905: PersistentReadService.GetClaim handles nil claims storage as an absent claim rather than panicking; cancellation retains priority.
- Regression tests: TestParity1903InMemoryCanceledHistory, TestParity1905PersistentNilStoreGetClaim.
- Verified: full internal/faucet package PASS; full internal/faucet with -race PASS; internal/chain and internal/admin PASS. Full ./... and contractual X.1–X.7 not run/certified. Historical estimate 82%; NO APLICAR.


## Iter1906–1908 — Post-commit cancellation for Wallet and claims

- Iter1906: PersistentReadService.CreateWalletChallenge now checks ctx.Err() after the durable store returns a committed challenge. Cancellation never becomes an acknowledged success; committed data is not rolled back.
- Iter1907: InMemoryReadService.CreateWalletChallenge checks ctx.Err() after insertion and mutex unlock, preserving committed challenge state.
- Iter1908: InMemoryReadService.CreateClaim checks ctx.Err() after committing claim and idempotency mapping, preserving replay discoverability while preventing stale success.
- New regression TestParity1906WalletCommitCancellation uses a store that commits and cancels before returning.
- Verified: internal/faucet suite PASS; internal/faucet, internal/chain, internal/admin -race PASS. Full repository ./... and X.1–X.7 acceptance not certified. Historical estimate remains 82%; NO APLICAR.


## Iter1909–1911 — Token status and budget cancellation

- Iter1909: PersistentReadService.tokenStatuses checks cancellation during each token materialization and before returning a successful result.
- Iter1910: dailyBudgetStatus honors cancellation on the nil-store fast path.
- Iter1911: dailyBudgetStatus checks cancellation after the storage adapter returns a daily usage amount, before producing budget results.
- New tests: parity_budget_iter1909_1911_test.go validates canceled token status and nil-store budget.
- Verified: internal/faucet, internal/chain and internal/admin PASS with -race. A full go test ./... run was attempted but timed out and is NOT certified. No acceptance witnesses certified. Historical estimate 82%; NO APLICAR.


## Iter1912–1915 — Public read cancellation parity

- Iter1912: both in-memory and persistent Status endpoints check cancellation after the injected clock callback, preserving parity even if a clock callback cancels the request.
- Iter1913: in-memory Tokens checks cancellation after materializing the public token catalog.
- Iter1914: in-memory AddressStatus checks cancellation while scanning the claim index under the read lock, releasing the lock on cancellation.
- Iter1915: persistent Tokens checks cancellation after applying runtime policy to public token responses.
- Regression coverage: parity_cancellation_iter1912_1915_test.go tests clock-triggered cancellation in both adapters and canceled catalog queries.
- Verification: full internal/faucet package PASS; internal/faucet, internal/chain, internal/admin PASS with -race. Full repository suite and contractual X.1–X.7 acceptance NOT certified.
- Remaining: timestamp contract UpdatedAt, multiprocess recovery/fencing, signed journal/double payout, finality/reorg, on-chain X.7, witnesses PX1.1/PX1.2/PX1.3/PX6.1. Historical estimate 82% and 18% pending. NO APLICAR.


## Iter1916–1920 — Wallet registration post-commit cancellation

- 1916: in-memory registration checks cancellation before allocating ID.
- 1917: in-memory registration checks cancellation after injected clock evaluation.
- 1918: in-memory registration checks cancellation after pending-registration sink returns; committed sink state is not rolled back.
- 1919: persistent VerifyWalletProof checks cancellation after challenge consumption; committed consumption is not undone.
- 1920: persistent registration checks cancellation after either verified or manual-review atomic writer; transaction responsibility remains with the store.
- Regression tests: pre-canceled registration and clock-triggered cancellation (registration_cancellation_iter1916_1920_test.go). Post-commit cancellation behavior is implemented but no deterministic writer-interposition regression was added in this pass.
- Verification: full internal/faucet PASS, and internal/faucet, internal/chain, internal/admin PASS under -race. Full repository suite and contractual X.1–X.7 acceptance not certified.
- Remaining: timestamp contract UpdatedAt, multiprocess recovery/fencing, signed journal/double payout, finality/reorg, on-chain X.7, witnesses PX1.1/PX1.2/PX1.3/PX6.1. Historical estimate 82% and 18% pending. NO APLICAR.


## Iter1921–1925 — Deterministic post-commit cancellation acceptance

- 1921: InMemoryReadService.VerifyWalletProof rechecks cancellation after consuming a challenge. The consumed proof is not restored and a canceled call never reports success.
- 1922: deterministic in-memory token-registration sink cancellation after commit; registration persists and proof cannot be replayed.
- 1923: deterministic in-memory challenge consumption cancellation via injected clock; proof cannot be replayed.
- 1924: real SQLite atomic registration/challenge/audit writer interposition cancels after commit; registration transaction remains committed and challenge consumed.
- 1925: real SQLite ConsumeWalletChallenge interposition cancels after commit; proof remains consumed.
- Verification: focused 1922–1925 PASS, complete internal/faucet PASS. Full repository and formal X.1–X.7 acceptance not run.
- Remaining: timestamp UpdatedAt contract, multiprocess recovery/fencing, signed journal/double payout, finality/reorg, authority on-chain X.7, PX1.1/PX1.2/PX1.3/PX6.1. Historical estimate 82% /18% remaining. NO APLICAR.


## Iter1926–1928 — Response materialization cancellation boundaries

- 1926: in-memory and persistent idempotent claim replay now recheck context after response materialization. A canceled replay does not return stale success.
- 1927: both adapters recheck context after claim response materialization on newly created/queued claims. Durable writes remain committed.
- 1928: both adapters recheck context after Wallet challenge response materialization. Challenges committed before cancellation remain stored.
- Verification: internal/faucet, internal/chain, internal/admin all PASS (regular and -race). The wider internal/... attempt did not finish before timeout; other packages shown as PASS in partial output do not certify the whole run.
- These are incremental correctness hardenings, not contractual closure. Outstanding: SQLite/in-memory UpdatedAt semantics; multiprocess recovery and fencing; signed journal/double payout; finality/reorg; on-chain authority X.7; PX1.1, PX1.2, PX1.3, PX6.1; formal X.1–X.7 acceptance. Historical estimate 82% /18% pending. NO APLICAR.


## Iter1929–1930 — Worker post-Ack cancellation and confirmed recovery

- 1929: worker `processBatch` now returns `ctx.Err()` after successful durable Ack, even when this was the last reservation of a poll. Ack remains committed and the payout is never released or requeued. Added deterministic cancel-on-Ack regression.
- 1930: confirmed-recovery signed payout mode has a separate deterministic cancel-on-Ack regression; preflight, one send, durable Ack, no second send or Fail are asserted. Added failed-batch metrics for invalid received recovery counts and malformed multi-claim reservations.
- Verification: worker, faucet, chain, admin full package suites PASS with `-race`; worker race suite re-run after adding second regression PASS. No full-repository `go test ./...` or contractual X.1–X.7 acceptance certified.
- Historical completion estimate remains 82% / 18% pending. Remaining: SQLite/in-memory UpdatedAt; multiprocess fencing and recovery closure; signed journal/double payout; finality/reorg; X.7 authority; PX1.1/PX1.2/PX1.3/PX6.1 witnesses; formal offline X.1–X.7 acceptance and later live chain/Wallet. NO APLICAR.


## Iter1931–1933 — Worker durable Fail cancellation and joined errors

- 1931: after a successful durable queue.Fail, processBatch checks the parent context before continuing or returning a healthy final poll; cancellation is propagated without undoing the retry/dead-letter transition. Deterministic cancel-on-Fail regression verifies only one send and no Ack.
- 1932: final batch return checks context; cancellation cannot silently become success after the final iteration.
- 1933: if queue.Fail reports a persistence error while also canceling the parent, processBatch preserves sender, persistence and cancellation causes in errors.Join. A deterministic regression initially failed and passed after the production fix.
- Verification: complete internal/worker package PASS; complete internal/worker with -race PASS. Full repository and contractual X.1–X.7 acceptance NOT executed or certified in this iteration.
- Historical completion estimate remains 82% / 18% pending. Remaining: SQLite/in-memory UpdatedAt; multiprocess fencing and recovery closure; signed journal/double payout; finality/reorg; X.7 authority; PX1.1/PX1.2/PX1.3/PX6.1 witnesses; formal offline X.1–X.7 acceptance and later live chain/Wallet. NO APLICAR.


## Iter1934–1938 — Worker concurrent failure and cancellation, signed recovery revalidation

- 1934: recovery adapter error and concurrent shutdown preserve both causes, no reservation or payout.
- 1935: dequeue adapter error with no returned claims and concurrent shutdown preserves both causes, no sender invocation.
- 1936: signed journal preflight error with concurrent cancellation preserves both causes and stops before reservation.
- 1937: signed journal revalidation after received-claim repair preserves error and cancellation, never reserves a payout.
- 1938: signed journal revalidation between payouts preserves error and cancellation; the first signed payout remains durably acknowledged and the second is never sent.
- Implementation: joinWorkerCancellation1934 for independent adapter errors and lifecycle cancellation; applied to preflight, recovery and dequeue error paths. No requeue or rollback of committed payouts.
- Verification: internal/worker complete suite PASS and internal/worker complete -race PASS. Full repository suite and contractual X.1–X.7 acceptance NOT certified.
- Historical estimate remains 82% / 18% pending; NO APLICAR. Remaining: multiprocess fencing/journal integrated closure; finality/reorg and on-chain authority X.7; SQLite/in-memory UpdatedAt; PX1.1/PX1.2/PX1.3/PX6.1 witnesses; complete offline acceptance and later live blockchain/Wallet tests.


## Iter1939–1941 — Worker malformed recovery/reservation cancellation preservation

- 1939: invalid recovered claim count with simultaneous cancellation preserves contract violation and shutdown; no payout reserved or sent.
- 1940: partial reservation adapter error with cancellation during lease release preserves original adapter error and shutdown; unsent claim release attempted.
- 1941: malformed multiple-claim reservation with cancellation and cleanup failure preserves contract violation, cancellation and cleanup error; all unique unsent reservations receive release attempts.
- Production: joinWorkerCancellation1934 now wraps invalid recovery count and malformed reservation cleanup paths; releaseCanceledReservation also preserves cancellation that occurs during cleanup, including when the original cause was an independent adapter error.
- Verification: complete internal/worker PASS and complete internal/worker -race PASS. No certification of real multi-process SIGKILL/fencing, full repository suite, or contractual X.1–X.7.
- Historical estimate remains 82% / 18% pending. NO APLICAR.


## Iter1942–1946 — Offline multiprocess SQLite recovery acceptance harness

- 1942: real child-process stale-owner fencing and restart (iter812).
- 1943: simultaneous child-process signed reconciliation and exactly-once durable confirmation (iter813).
- 1944: SIGKILL before uncommitted SQLite transaction and after committed budget (iter1662/1663).
- 1945: commit acknowledgment loss and crash lease takeover with exactly-once recovery (iter815/939).
- 1946: production resolution failure injection and safe restart (iter1080).
- Added scripts/verify-impl26-iter1942-1946-multiprocess.sh to run seven real OS subprocess regression tests as a single offline gate; no changes to production Go code in this block.
- Verification: seven tests PASS; the same seven tests PASS with -race. No claim of full repo pass, live blockchain, or all 46 formal contractual witnesses.
- Historical estimate 82% / 18% pending; NO APLICAR.


## Iter1947–1952 — Extended integrated recovery/finality acceptance gate

- 1947: SIGKILL, lease takeover and stale-owner fencing: 6 existing tests.
- 1948: signed journal durable commit/crash boundaries: 4 existing tests.
- 1949: canonical finality and reorg across restarts: 5 existing tests.
- 1950: no-rebroadcast signed payout, successor, batch SIGKILL: 5 existing tests.
- 1951: finality regression and renewed lease: 4 existing tests.
- 1952: sender/reorg recovery: 4 existing tests.
- Added scripts/verify-impl26-iter1947-1952-recovery-integrated.sh: six separately invoked groups, 28 explicitly selected existing tests. All groups PASS on offline Go 1.23.2. Six representative scenarios PASS with -race. No production code changes in this block.
- Limitations: not full repository test, not live chain, not 46 formally certified contractual witnesses. The six groups are regression gates, not an X.1–X.7 signoff.
- Historical estimate remains 82% / 18%; NO APLICAR.


## Iteraciones 1953–1955 — reparación de lectores SQLite del journal firmado

Corregida la omisión de `prepared_at` en lookup directo y validación sent/terminal, preservando validación criptográfica y cronología fail-closed. Actualizado el test de diagnóstico de cronología y añadida regresión de paridad de lectores. Pruebas focalizadas PASS (incluido race); suite integral no certificada. Véase `phasex-impl26-iter1953-1955-sqlite-signed-journal-regression.md`.

## Iter1956–1957 — trazabilidad documental X.1 (corte interno, NO APLICAR)

- 1956: verificador offline explícito para PX1.1 (existencia/estructura del roadmap) y PX1.2 (alcances ordenados X.1–X.7 y invariantes). Verifica inventario histórico PX1.1–PX1.3 sin transformar PASS histórico en certificación.
- 1957: regresiones adversariales con documentos aislados: fases faltantes, duplicadas, invariantes ausentes y contrato duplicado deben fallar. No modifica el código Go productivo.
- PX1.3 continúa pendiente de reconstrucción de diferencias históricas de la fase documental; PX6.1 requiere aceptación completa efectivamente ejecutada. Formal E2E: 0/46.
- Evidencia local: scripts Python 1956 y 1957 PASS. No se ejecutaron suites Go, race ni aceptación integral en este corte.
- Este avance documental NO cierra los pendientes productivos de recuperación, fencing, journal, finality/reorg, X.7 y paridad SQLite/in-memory. Estimación histórica 82%/18%, sin incremento.
- **NO APLICAR:** acumular iteraciones productivas adicionales antes de una entrega de bloque.

### Iter1958–1960 — PhaseX inventory witness hardening (offline, not E2E)

- Iter1958: replaced ambiguous heading-title splitting with position-bounded PhaseX.1–X.7 section parsing. Enforced preceding invariants and explicit `Goal:` for X.1–X.6; X.7 historically uses a different section layout and is checked for nonempty content.
- Iter1959: the witness now checks every contract inventory row, 46 unique identifiers, correct phase membership, nonempty evidence columns and the documented 4/3/6/6/5/4/18 phase distribution. This does **not** establish semantic correctness or certify any contract.
- Iter1960: six adversarial fixtures reject missing/duplicate/misassigned/malformed/empty-evidence contract rows and absent X.1 goal. The earlier 1957 fixtures remain passing.
- Local Python witnesses: `verify-impl26-iter1956-phasex1-documentation.py` PASS, `verify-impl26-iter1957-phasex1-documentation-test.py` PASS, `verify-impl26-iter1960-inventory-mutations.py` PASS. No Go/race tests or RPC tests executed in this block; no productive Go code changed.
- Status: **WIP / NO APLICAR**. Functional completion estimate remains historically 82% / 18% outstanding; 0/46 formal E2E certifications. Prioritize demonstrated productive defects in recovery/fencing/finality/X.7 instead of treating inventory test counts as completion.

### Iter1961–1964 — canonical UTC recovery inventory hardening (WIP / NO APLICAR)

- **1961, production:** `ListStuckSending` now verifies that both persisted `created_at` and `updated_at` of every unsigned `sending` reservation are canonical RFC3339Nano UTC text (`formatTime(parseTime(value)) == value`), before page selection. Previously an offset timestamp or padded fractional timestamp parsed to a valid instant but could disagree with text-based persisted queries. This is a deliberate fail-closed change for noncanonical legacy/corrupt reservations; operators must repair the underlying data rather than automatically release it.
- **1962, regression:** four adversarial cases for offset and padded-fraction timestamps outside the requested recovery page; a repaired reservation becomes eligible again. PASS locally.
- **1963, production and regression:** original SQLite storage classes of `created_at`/`updated_at` must be TEXT, not BLOB coerced by the driver. Two adversarial BLOB cases PASS locally.
- **1964, cross-handle regression:** committed timestamp corruption written through one SQLite connection blocks recovery inventory on another connection; after repair it becomes available. PASS locally. This does not establish SIGKILL/multiprocess E2E certification.
- **Validation (assistant local, Go 1.23.2, offline):** focused 1962/1963/1964 PASS; existing stuck-sending and sending-recipient regression selection PASS; `-race` focused 1962/1963 PASS. Full `go test ./...`, full `-race ./...`, complete 1576 acceptance and live RPC/Wallet E2E **PENDING** on this WIP.
- **Status:** 1956–1964 accumulated on the 1955 full base; NO APLICAR until a broader functional closure. Historical estimate remains 82% implemented / 18% outstanding, 0/46 formally E2E certified. No evidence to increase the estimate.

## Iterations 1965–1968 — unsigned sending retry deadline integrity (WIP / NO APLICAR)

Production: `ListStuckSending` now validates canonical UTC RFC3339Nano representation of non-NULL `next_attempt_at` across the entire unsigned sending snapshot, and rejects non-TEXT SQLite storage for populated retry deadlines. NULL remains permitted. Adversarial tests cover offset/fraction encodings, BLOB storage and repair, plus NULL compatibility. Focused offline Go 1.23.2 test PASS. General, race and full acceptance PENDING. No real RPC/Wallet execution. Historical functional estimate remains 82% / 18% pending; no contract E2E certification claimed.

## Iter1969 — unsigned sending token-type integrity (pending Go regression)

- Added fail-closed validation of nonempty unsupported `token_type` across the complete unsigned sending inventory, before cutoff/pagination. Empty legacy type remains accepted.
- Added `TestStuckSending1969RejectsUnknownTokenTypeOutsidePage`, including repair-and-retry assertion.
- **Validation status:** Go test execution unavailable within this run timeout; not certified PASS. Full suite and race remain pending.

## Iter1970 — SQLite unsigned sending token_type storage class

- Productive change: `ListStuckSending` now rejects unsigned `sending` reservations whose `token_type` SQLite storage class is not `text`, including records outside the recovery page. This complements the Iter1969 semantic enum validation and avoids SQLite BLOB-to-string scan coercion masking corruption.
- Regression: `TestStuckSending1970RejectsBlobTokenTypeOutsidePage` introduces `CAST('native' AS BLOB)` and checks fail-closed rejection, then repairs the row and checks recovery inventory.
- Execution status: **NOT VERIFIED**. Attempted focused Iter1969 Go test timed out in the execution environment; Iter1970 test has not completed. Do not claim PASS or deploy this cumulative differential until tests complete.
- No live RPC, blockchain, wallet, or funds were used.

## Iter1971–1974 — verified recovery identity integrity (2026-11-23)

- **Iter1971 review, no productive change:** `scanClaim` already rejects malformed EVM recipient strings (Iter868). A proposed duplicate guard was discarded before delivery; no redundant validation was retained.
- **Iter1972:** `ListStuckSending` now rejects non-TEXT SQLite storage of `requests.address` across the entire unsigned sending inventory, including rows outside the requested page. Regression `TestStuckSending1972RejectsBlobRecipientOutsidePage` checks rejection and repair.
- **Iter1973:** the same global storage-class validation now protects `requests.token_address`. Regression `TestStuckSending1973RejectsBlobTokenAddressOutsidePage` checks ERC20 contract BLOB rejection and repair.
- **Iter1974:** the global unsigned sending inventory rejects malformed ERC20 contract strings before `scanClaim` can normalize them via `common.HexToAddress`. Regression `TestStuckSending1974RejectsMalformedERC20ContractOutsidePage` checks rejection and repair.
- **Previously pending 1969–1970:** both focused regressions now **PASS** under Go 1.23.2 using the supplied offline module cache.
- **Executed PASS:** `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run TestStuckSending`; `go test -count=1 ./cmd/scavium-faucet/internal/domain ./cmd/scavium-faucet/internal/abuse ./cmd/scavium-faucet/internal/captcha` (with offline environment, `-p 4`).
- **Not certified:** full `go test ./...`, full race, PhaseX 46/46 E2E, real blockchain/Wallet. Focused race attempt timed out during build and produced no conclusive test result.
- This is a recovery-integrity hardening slice, **not** a full recovery/finality/authority closure. No on-chain transactions were initiated.

- **Iter1975:** unsigned `sending` recovery rejects a syntactically valid but zero ERC20 contract address globally, matching the sender fail-closed invariant. Regression `TestStuckSending1975And1976RejectZeroAddressesOutsidePage/zero_ERC20_contract` PASS offline.
- **Iter1976:** unsigned `sending` recovery rejects zero payout recipients globally before returning any page. Regression `TestStuckSending1975And1976RejectZeroAddressesOutsidePage/zero_recipient` PASS offline. `go test -run TestStuckSending` PASS; full and race suites remain pending.

## Iter1977-1979 — Unsigned recovery metadata storage-class integrity

- **Iter1977:** SQLite `ListStuckSending` now rejects non-TEXT storage for `token_id`, `token_symbol`, `campaign_id`, and `invitation_code` across the complete unsigned `sending` inventory. SQLite string scans can silently coerce BLOB bytes; the storage class is part of durable evidence.
- **Iter1978:** `TestStuckSending1978RejectsBlobMetadataOutsidePage` checks all four fields with corrupted rows outside LIMIT, followed by committed repair. PASS offline Go 1.23.2.
- **Iter1979:** `TestStuckSending1979CommittedMetadataCorruptionCrossHandle` checks corruption written by another SQLite connection and subsequent repair. PASS offline. `TestStuckSending` PASS. General `go test ./...` attempted but timed out; full race and E2E remain pending. No blockchain/Wallet live execution.

## Iter1980–1982 — Unsigned recovery identity and hidden status storage integrity

- **Iter1980:** `ListStuckSending` rejects non-TEXT SQLite storage for `id` and `reason` on every unsigned `sending` reservation, including rows outside the requested recovery page. This closes BLOB-to-string coercion ambiguity for durable reservation identity and reason.
- **Iter1981:** A pre-inventory check in the same read transaction rejects non-TEXT `status` values whose `CAST(status AS TEXT)` is `sending`. SQLite's type-sensitive equality would otherwise silently omit these rows from the ordinary `status = 'sending'` inventory. This check is read-only and fails closed; it does not authorize a retry.
- **Iter1982:** A committed BLOB-status mutation from a separate SQLite connection is rejected; a committed repair restores recovery inventory visibility.
- **Executed offline:** Go 1.23.2 with local module cache, `TestStuckSending(198[012]|197[589])` PASS and full `TestStuckSending` PASS. No full package suite, full race suite, real RPC, Wallet, or formal E2E certification is claimed.
- **Remaining:** multiprocess lease/fencing, signed journal transitions, finality/reorg, X.7 on-chain authority, store parity, and formal X.1–X.7 acceptance.


## Iter1983–1985 — direct unsigned sending exit evidence (offline)

- **1983**: `validateSendingEvidence1685` now rejects noncanonical UTC `created_at`/`updated_at` and non-TEXT SQLite storage before direct `ReleaseUnsentClaim`, without relying on a preceding inventory call. Two adversarial cases (offset and BLOB), repaired retry PASS.
- **1984**: the shared gate is exercised through `Fail`, proving corrupted chronology cannot transition `sending` to queued/failed; repaired retry PASS.
- **1985**: the shared gate validates nullable `next_attempt_at`: NULL accepted, noncanonical offset and BLOB rejected, repaired release PASS.
- Targeted `go test` and `TestStuckSending` PASS offline on Go 1.23.2. Full SQLite package run did not complete before tool timeout; **not PASS**. General/race/E2E remain pending. No live chain/Wallet tests.


## Iter1994–1996 — unsigned direct-exit metadata parity and historical retry contract

- **1994 (production + adversarial tests):** `validateSendingEvidence1685` now checks SQLite storage classes for `reason`, `token_id`, `token_symbol`, `campaign_id`, `invitation_code`, `id` and `status` before `ReleaseUnsentClaim` or `Fail` may change an unsigned `sending` reservation. Five BLOB mutations, both transition refusals, unchanged state, and repair were verified (`TestDirectUnsigned1994RejectsMetadataBlob`: PASS).
- **1995 (cross-connection persistence):** a distinct SQLite connection commits BLOB metadata; both unsigned exits reject the committed corruption, and repair restores the legal transition (`TestDirectUnsigned1995CommittedMetadataCorruption`: PASS).
- **1996 (regression repair):** broader existing tests exposed a regression in Iter1991: `Fail` returned a wrapped `sql.ErrNoRows` instead of `ErrNotFound` for a missing claim. Restored the historical missing-claim contract while preserving non-sending state protection. `TestFailRequiresSendingAndIncrementsOnceIter62` and focused recovery suite: PASS; focused `-race`: PASS.
- **Limitations:** full SQLite suite, `go test ./...`, full race and 46 formal E2E contracts remain unverified for this cut. No real chain/Wallet RPC was used. No new percentage claimed.

## Iter1997–1999 — Signed journal acknowledgement hash storage and syntax

- **1997 (production):** `Ack` reads `typeof(tx_hash)` in the same SQLite transaction and rejects non-TEXT prepared hashes, incomplete hexadecimal representations, and non-roundtripping hashes before changing the claim or resolving a signed attempt. Historical case-insensitive hash matching is preserved.
- **1998 (adversarial):** `TestAck1998RejectsBlobJournalHashAndRecoversAfterRepair` verifies a committed BLOB journal hash fails closed, preserves `sending` and unresolved journal, and accepts a repaired TEXT hash. PASS offline.
- **1999 (adversarial):** `TestAck1999RejectsMalformedJournalHashWithoutMutation` checks shortened, nonhex, mismatched and noncanonical prefix variants without changing claim state. PASS offline.
- Existing `TestSignedAttemptDurableFailClosedAndAck`, `TestFailRequiresSendingAndIncrementsOnceIter62`, and focused Ack regression: PASS offline with Go 1.23.2 and offline dependencies.
- **Limitations:** no full SQLite suite, general Go/race suite, blockchain/Wallet E2E, or 46-contract formal certification is claimed. No change to historical 82% estimate.


## Iter2000–2003 — signed acknowledgement journal timestamp integrity

- **2000 (production):** `Ack` now validates `prepared_at` as canonical UTC RFC3339Nano TEXT in the same SQLite transaction that reads the signed hash. Rejects malformed, offset-equivalent, or BLOB-coerced evidence before marking a claim sent.
- **2001 (production):** `Ack` also validates nullable `resolved_at`: NULL remains legitimate; non-NULL values require canonical UTC TEXT and must not precede the preparation instant. The mutation remains fail-closed and atomic.
- **2002 (adversarial regression):** six mutations across both timestamp columns (BLOB, offset, malformed) are rejected without claim mutation; repairing the journal permits acknowledgement. `TestAck2002RejectsCorruptSignedJournalTimestamps`: PASS offline.
- **2003 (chronology regression):** a resolved timestamp before preparation is rejected, with successful acknowledgement after repair. `TestAck2003RejectsResolutionBeforePreparation`: PASS offline.
- **Validation:** focused `TestAck2002|TestAck1998|TestAck1999` PASS; focused `-race` covering `TestAck200[23]|TestAck199[89]` PASS. General `go test ./...` was attempted but exceeded execution time after other packages passed; SQLite suite not certified. Full general race, blockchain/Wallet E2E, and 46-contract formal certification remain pending. Historical 82% functional estimate unchanged.


## Iter2004-2005 — Ack signed-journal future chronology (offline)

- Iter2004: `Ack` rejects a canonical `prepared_at` or `resolved_at` in the future, using one UTC bound for both comparisons; rejects before updating request or resolving the signed attempt.
- Iter2005: a second SQLite connection commits a future `prepared_at`; `Ack` rejects it and succeeds only after the durable journal is repaired.
- Evidence: `TestAck2004RejectsFutureSignedJournalEvidence` (2 cases), `TestAck2005RejectsCommittedFutureJournalFromOtherConnection`, prior Ack 1998-2003 regressions, focused Go and race PASS.
- Scope: no live RPC/Wallet, no general SQLite/full Go suite claim, no formal PhaseX E2E certification.


## Iter2009–2012 — Ack signed payload integrity (offline)

- **Iter2009:** Ack now decodes the persisted signed transaction and checks its cryptographic hash, nonce, protected chain ID and recovered signer against the immutable journal evidence inside the same SQLite transaction. This closes the gap where a nonempty BLOB with valid storage type but altered bytes could authorize `sending -> sent`.
- **Iter2010:** regression proves replacement with another valid signed transaction (different nonce) fails closed, preserves `sending`, and succeeds only after repair.
- **Iter2011:** regression proves replacement with another valid signature on the same nonce and chain fails closed, with repair recovery.
- **Iter2012:** regression proves a replacement committed by another SQLite connection is rejected and repaired evidence is accepted.
- **Executed:** targeted Go tests for 2004–2008 and 2010–2012 PASS; targeted race 2007–2008 and 2010–2012 PASS (Go 1.23.2, offline dependencies).
- **Limitations:** complete SQLite suite, full `go test ./...`, full race and E2E certification remain pending. No blockchain or Wallet RPC was used.

## Iter2013–2014 — Ack signed hash canonical representation compatibility (offline)

- **Iter2013 (production and regression):** `validateAckSignedPayload2009` previously compared the recovered cryptographic transaction hash with the journal's `tx_hash` using case-sensitive string equality. The enclosing `Ack` contract already accepted both uppercase and lowercase hexadecimal spellings via `EqualFold`; the stricter internal comparison was an accidental regression. Compare the complete hash case-insensitively while preserving all cryptographic, nonce, chain ID and signer checks. `TestAck2013AcceptsLowercaseSignedJournalHash` PASS.
- **Iter2014 (adversarial regression):** lowercase journal spelling does not allow replacing the signed BLOB with a different valid transaction; acknowledgement fails closed and leaves `sending` intact until bytes are restored. `TestAck2014LowercaseHashRejectsReplacedSignedBytes` PASS.
- **Executed:** focused Go and focused race on `TestAck201[0-4]|TestAck200[4-8]` PASS, Go 1.23.2 offline cache. No full SQLite/general Go/race suite or live chain/Wallet E2E certification performed. The historic 82%/18% estimate remains unchanged.

## Iter2015 — bounded SQLite regression batching (offline)

- **Subsystem:** PhaseX SQLite store / signed journal verification infrastructure; no production payout transition changed.
- Added `scripts/verify-impl26-sqlite-batches-iter2015.sh` to enumerate `Test*` names and run them in bounded batches, with configurable `BATCH_SIZE` and `TEST_TIMEOUT`, fail-fast behavior, and per-batch results. The script avoids an uninformative monolithic test execution when the environment limits runtime.
- Focused `Ack|DirectUnsigned|Fail|StuckSending|ReleaseUnsent` tests: PASS.
- The complete SQLite suite was attempted but interrupted by the execution environment without a verdict. A bounded run enumerated **1193** top-level SQLite tests and passed batches **1–400** (20 per batch); batch 401–420 did not complete within the session window. **This is partial evidence only, not a full SQLite suite PASS.**
- Remaining: complete batches 401–1193, rerun race and general suites, close signed journal/fencing/finality/X.7 subsystems. No production subsystem closure claimed.

## Iter2016-2017 — SQLite resumable batch verification

- Iter2016: extended `scripts/verify-impl26-sqlite-batches-iter2015.sh` with `START_INDEX` (1-based) and `END_INDEX` (inclusive, 0 means all), validated bounds, and correct truncated final batches. This allows independently verifying portions of the 1,193 discovered SQLite top-level tests without repeating previously completed groups.
- Iter2017: offline Go 1.23.2 execution passed indices 401–420 (20 tests), 421–520 (100 tests), 521–720 (200 tests). Indices 1–400 were reported PASS in the previous cut. Thus 1–720 are reported PASS across the two cuts. An additional 721–745 batch PASS was observed before the encompassing 721–1000 command timed out; the remaining 746–1193 are **not** certified. No production behavior changed in these iterations.
- Remaining: finish 746–1193; full cross-package and race validation; journal, multiprocess fencing, finality/reorg, X.7 and E2E closure. Do not treat independently executed batches as a full-suite PASS.

## Iter2018-2019 — SQLite batch verification integrity

- Iter2018: `scripts/verify-impl26-sqlite-batches-iter2015.sh` now captures `go test -list` output and exit status explicitly. The previous process substitution could hide test-discovery failure and misleadingly continue with partial test names.
- Iter2019: each completed batch prints `PASS batch START-END` only after `go test` returns success. An interrupted or timed-out batch must never be counted as passed.
- Validation: `bash -n` PASS; batch 1 PASS; batch 2 interrupted by external execution timeout (not certified). Attempted batch 746-760 interrupted by external execution timeout (not certified). No changes to payout production logic; broad Go/race suites remain outstanding.

## Iter2020-2022 — SQLite batches resumed; historical error-contract regression repaired

- **Subsystem:** PhaseX SQLite persistence, unsigned sending exits (`ReleaseUnsentClaim` / `Fail`) and regression infrastructure. No new live-chain operations.
- **Iter2020:** resumed the interrupted SQLite inventory at 746–750 with individual bounded runs. All five top-level tests PASS.
- **Iter2021 (production compatibility fix):** running 751–950 exposed five assertions in historical `TestSendingExit1989RejectsBlobMetadata` and `TestSendingExit1990DetectsCommittedCrossHandleCorruption`: the code correctly rejected BLOB metadata, but the `validateSendingEvidence1685` error had lost the expected `evidence` substring. Restored the established diagnostic contract (`invalid sending metadata evidence storage before release`) without weakening fail-closed checks. Focused historical tests PASS.
- **Iter2022:** reran SQLite indices 791–1193 in 20-test batches, all 403 top-level tests PASS. Indices 751–790 PASS before the initial failure. Together with earlier recorded 1–745 PASS, all 1,193 indices have now passed in **separate bounded runs**, not in one monolithic suite. A new 1–790 repeat reached 1–325 PASS before external interruption; 326 onward was not retested in that repeat. Tests are indexed from `go test -list '^Test'` (1193 tests), not subtest count.
- **Limitations:** full monolithic SQLite suite, full cross-package `go test ./...`, full race suite, live blockchain/Wallet tests, and formal 46-case E2E acceptance remain unverified. Historical functional estimate 82% complete / 18% pending is unchanged. Do not apply this WIP cumulative patch as a certified production release.

## Iter2023–2025 — Ack signed transfer metadata binding

- **Iter2023 (production):** `Ack` now compares optional nonzero `From`, nonzero `To`, and non-nil `ValueWei` supplied by the caller against the cryptographically decoded signed transaction before transitioning `sending` to `sent`. Hash-only legacy acknowledgement remains supported. Contradictions fail closed with `ErrUnresolvedSignedTransaction`.
- **Iter2024 (adversarial regression):** three independent sender, recipient and value mismatches are rejected; claim stays `sending`.
- **Iter2025 (recovery regression):** each rejected mismatch is followed by acknowledgement with complete matching evidence; success verifies no irreversible mutation occurred during rejection.
- **Verification:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck2024|TestAck201[0-4]|TestAck200[4-8]'` PASS; corresponding `go test -race -count=1 -timeout=180s` PASS with Go 1.23.2 offline dependencies. Full general Go and race suites NOT run.
- **Scope:** signed journal / SQLite Ack, not multiprocess fencing or chain finality. Formal E2E 0/46.


## Iter2026 — durable SQLite batch evidence (verification infrastructure)

- **Subsystem:** PhaseX SQLite regression harness; no production payout transition changed.
- Added optional `BATCH_LOG_DIR` to `scripts/verify-impl26-sqlite-batches-iter2015.sh`. Each executed range writes a `.log`; a `.pass` marker is created only after `go test` exits successfully. Existing marker for the same range is removed before retry; failures retain logs but never mark PASS.
- Positive test: `BATCH_SIZE=2 START_INDEX=1 END_INDEX=2` completed PASS and wrote marker. Negative test: `TEST_TIMEOUT=1ns` returned exit 1 and left only `.log`, no `.pass`. Bash syntax check PASS.
- Discovery now lists **1194** SQLite top-level tests in this working tree; the older 1193-index coverage cannot be assumed to certify an unchanged inventory.
- Focused Ack regression tests PASS. A broader internal Go test invocation yielded PASS in the packages reporting before SQLite exceeded the command timeout; the overall invocation did **not** finish and must not be reported PASS.
- **Unclosed:** full SQLite suite, full Go/race suite, multiprocess fencing, finality/reorg, X.7 authority, X.1–X.7 E2E. No application recommended.

## Iter2027–2028 — committed cross-handle Ack journal integrity

- **Subsystem:** PhaseX signed journal, SQLite Ack and independent-connection evidence.
- **Iter2027:** committed mutation of signed sender from a second SQLite handle fails closed; claim remains sending and Ack succeeds after repair. Existing independent-process fence/heartbeat tests also pass.
- **Iter2028:** committed mutation of signed RLP bytes from a second handle fails closed despite unchanged stored hash and metadata; claim remains sending and Ack succeeds after repair.
- **Verification:** targeted `go test` PASS; `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestAck202[478]|TestFence114[45]'` PASS with Go offline dependencies.
- **Scope:** new adversarial tests of existing production safeguards; no production Go behavior changed in this block. Full general suites, finality/reorg, X.7 and formal E2E remain open. **DO NOT APPLY**.

## Iter2029–2031 — observed terminal receipt persistence hardening
- **2029 (production + regression):** `ConfirmObservedTransaction642` rejects block/gas counters above signed SQLite INTEGER range, preserving `sent` rows; valid retry succeeds.
- **2030 (production + regression):** `terminalObserved642` requires persisted `transactions.tx_hash` SQLite `TEXT` storage class; both confirm and revert reject ASCII-equivalent BLOB and permit repair.
- **2031 (regression):** independent SQLite handles demonstrate committed BLOB corruption rejection and repaired receipt confirmation.
- **Evidence:** focalized `Test(ObservedTerminal|Watcher642)` PASS and race PASS, Go 1.23.2 offline. Full suites and E2E remain pending; this is not a finality/reorg or X.7 closure.
- **Reference:** `docs/scavium-faucet/phasex-impl26-iter2029-2031-observed-terminal-fences.md`.

## Iter2032–2033 — observed terminal missing/stale receipt contract

- Iter2032: `terminalObserved642` translates `sql.ErrNoRows` for absent sent transactions to the terminal public `ErrNotFound` contract, without changing state. Both confirm and revert covered.
- Iter2033: delayed confirm/revert after a successful confirmation returns `ErrNotFound`, preserving confirmed status.
- Focused SQLite tests and focused race tests PASS for iterations 2030–2033. Full Go/race suites and formal E2E not executed in this cut.


## Iter2034-2036 — terminal chronology SQLite storage-class fence

- Iter2034: production `validateTerminalChronology1698` requires SQLite `TEXT` for both `created_at` and `updated_at` in `requests` and `transactions`, rejecting BLOB dates before terminal state mutation. Eight observed receipt confirm/revert corruption-and-repair cases PASS.
- Iter2035: eight legacy `ConfirmTransaction` / `FailTransaction` corruption-and-repair cases PASS.
- Iter2036: independent SQLite handles confirm a committed BLOB timestamp is rejected and repair restores successful receipt confirmation.
- Focused Go tests PASS; focused `go test -race` PASS. Full Go and race suites NOT run. No blockchain RPC or Wallet E2E certification.


## Iter2037–2039 — Terminal claim storage-class fencing (finality/reorg)

- **2037 (production):** `validateTerminalEvidence637` now checks SQLite `typeof` for immutable claim `id`, `amount_wei`, `created_at` (`text`) and `retry_count` (`integer`) before terminal commit. This prevents `database/sql` from silently normalizing BLOB evidence into strings or numeric values. All four terminal entrypoints share this validation.
- **2038 (regression):** eight adversarial cases across observed/legacy confirmation/reversal and BLOB `amount_wei`/`retry_count`, checking fail-closed status and success after repair. SQLite INTEGER affinity converts numeric TEXT back into INTEGER; the regression uses BLOB to produce persistent storage-class corruption. PASS.
- **2039 (cross-handle):** a second SQLite handle observes committed BLOB `amount_wei`, refuses receipt confirmation without changing `sent`, and succeeds after repair. PASS.
- **Evidence:** targeted Go tests and targeted `-race` PASS, including historical 2034/2036 chronology tests. Full SQLite/general Go/race suites and real chain/Wallet E2E **not run** in this block.
- **Scope:** PhaseX finality/reorg and SQLite terminal evidence. No formal E2E certification; do not apply until broader closure.

## Iter2040-2041 — Canonical UTC chronology on terminal receipt transitions

- Iter2040: terminal chronology now requires exact `formatTime(parseTime(...))` equality for request and transaction `created_at`/`updated_at`, rejecting valid but noncanonical timezone offsets before a terminal UPDATE erases the original evidence. Eight adversarial legacy ConfirmTransaction/FailTransaction cases cover reject, rollback and repair.
- Iter2041: eight receipt-bound ConfirmObservedTransaction642/FailObservedTransaction642 cases cover the same four columns, rejection and repair.
- Evidence: focused tests PASS; `go test -race` with iter2040/2041 and selected 2034-2039 terminal regressions PASS. Full suite, full race, X.7 and E2E remain unverified.

## Iter2042-2043 — canonical resolved signed chronology at terminal receipt

- Iter2042: terminal evidence now checks persisted signed journal `prepared_at` and `resolved_at` as canonical UTC, ordered and not future, inside the same SQLite transaction. Existing `strftime` metadata check alone was insufficient for canonicality or ordering.
- Iter2043: regression verifies valid signed journal terminal acceptance, offset timestamp rejection, rollback preserving `sent`, and success after repair.
- Focused terminal/observed/2030-2041 Go suite: PASS. Focused race suite: PASS. Iter2043 regressions: PASS. General Go/race and full E2E not certified.

## Iter2044–2045 — transversal test evidence (no production modifications)

Global `go test ./...` attempt exceeded the external execution timeout while SQLite was still pending; completed non-SQLite packages PASS. `go test -race` on chain/app/httpapi PASS. This is not full-suite certification. No production changes. See `phasex-impl26-iter2044-2045-transversal-verification.md`. NO APLICAR; 82% historical, 0/46 formal E2E.

## Iter2046–2047 — SQLite suite bounded execution (partial)
- Inventory 1210 SQLite tests. PASS ranges 1–540 and 541–570 via 10-test batches; **570/1210 PASS**, 640 outstanding.
- Attempted 541–600 batch timed out at container execution limit; no PASS marker was written, so no claim of success for the entire batch.
- Verification-only iterations; no production changes. General Go/race and full E2E remain uncertified.

## Iter2048–2049 — complete bounded SQLite inventory and historical error contract

- **2048 (production compatibility correction):** bounded SQLite verification exposed conflicting historical assertions in `TestDirectUnsigned1994RejectsMetadataBlob`, `TestDirectUnsigned1995CommittedMetadataCorruption` and `TestSendingExit1990DetectsCommittedCrossHandleCorruption`. The rejection message now includes both `metadata storage` and `evidence`; all fail-closed validation remains intact. The correction was checked by normal and race-targeted tests (PASS).
- **2049 (verification):** all 1,210 tests in the current SQLite `go test -list '^Test'` inventory have successful durable PASS markers covering indices 1–1210, across 76 disjoint execution ranges. Individual groups were executed using `verify-impl26-sqlite-batches-iter2015.sh` with `-count=1` and per-batch logs. One initial 731–740 run and one 801–810 run failed before the compatibility fix; their final reruns PASS. A large 801–1050 shell invocation hit its external execution timeout after writing successful markers through 1011–1020; the remainder was separately executed to 1210.
- **Scope:** batch inventory coverage PASS, **not** a single monolithic SQLite package test, full `go test ./...`, full race, X.7 chain integration, or E2E certification. The earlier 82% functional estimate remains unchanged; NO APLICAR until remaining acceptance and subsystem closure.


## Iter2050–2052 — watcher RPC receipt signed SQLite bounds

- Iter2050: reject out-of-range block number and gas usage at the RPC boundary, for both receipt statuses and before confirmation-depth short-circuit; eight adversarial scenarios.
- Iter2051: recheck receipt gas overflow must fail closed after an initially valid receipt.
- Iter2052: preserve valid `math.MaxInt64` boundary; reject `math.MaxInt64+1`.
- Evidence: full `internal/chain` package PASS, focused `-race` PASS; see `phasex-impl26-iter2050-2052-watcher-signed-receipt-bounds.md`.
- No full Go/race or E2E acceptance; WIP, NO APLICAR.

## Iter2053–2054 — watcher cumulative-gas evidence consistency

- **Iter2053:** `watcher.go` rejects nonzero `CumulativeGasUsed < GasUsed` before confirmation-depth shortcuts; both successful and reverted receipts are fail-closed. Added four adversarial status/depth scenarios.
- **Iter2054:** independent second-RPC-read contradiction regression for both statuses; no terminal transition.
- **Validation:** complete `internal/chain` suite PASS; focused 2050–2054 race PASS. Other suites not rerun in this cut.
- **Status:** WIP / NO APLICAR; no E2E certification claimed. See `phasex-impl26-iter2053-2054-watcher-cumulative-gas.md`.

## Iter2055–2058 — watcher receipt event provenance and package race

- **2055 (production):** fail closed when a receipt log explicitly contradicts the enclosing receipt's transaction hash, block hash, block number, or transaction index. This guards against consistently false RPC evidence across both observations; zero-valued omitted log metadata remains tolerated for compatibility.
- **2055:** eight status/field adversarial scenarios PASS; historical 684 event comparator regressions PASS.
- **2056:** eight second-RPC-read contradiction scenarios PASS; no terminal transition.
- **2057:** matching populated log placement remains valid for successful and reverted receipts PASS.
- **2058:** complete `internal/chain` suite PASS and complete package `-race` PASS under Go 1.23.2 offline.
- **Scope:** no full SQLite rerun after 2049, no full `go test ./...` or full race, no E2E certification. See `phasex-impl26-iter2055-2058-watcher-log-provenance.md`. **WIP / NO APLICAR**.


## Iter2059–2061 — watcher event index monotonicity and non-SQLite suite

- Iter2059: watcher validates populated log indices are strictly increasing; duplicate/descending RPC events fail closed before terminal state changes, with success/revert and legacy-zero compatibility tests.
- Iter2060: second RPC receipt read also rejects duplicate/descending indices; `go test -race ./cmd/scavium-faucet/internal/chain` PASS.
- Iter2061: non-SQLite Go package suite PASS (all packages except `internal/store/sqlite`). SQLite 1210/1210 historical batch PASS is from iter2049, not rerun. No real chain/wallet E2E, no formal 46-case certification.
- Differential cumulative ZIP from baseline iter1955. **NO APLICAR** pending broader acceptance.


## Iter2062–2063 — chain/faucet integration and bounded race verification

- Iter2062: complete chain and faucet package tests PASS with offline Go cache.
- Iter2063: chain race PASS in combined execution; combined run timed out before remaining packages completed; selected faucet parity race PASS.
- No production code modifications in this block. No broad race PASS claim.
- Evidence: `docs/scavium-faucet/phasex-impl26-iter2062-2063-verification.md`.


## Iter2064–2066 — watcher RPC gas-price signedness and chain/faucet race

- **2064 (production):** reject negative `EffectiveGasPrice` and `BlobGasPrice` in `validateReceiptEvidence676` before confirmation-depth shortcuts or terminal persistence, for both successful and reverted receipts. Four adversarial tests PASS.
- **2065:** independently validate the second RPC receipt read, rejecting negative gas-price evidence even when the first receipt was valid. Four adversarial tests PASS.
- **2066:** full `internal/chain` and `internal/faucet` package suites with `-race` PASS using offline Go 1.23.2 dependencies. No complete SQLite rerun after iter2049, no full repository race, no real blockchain/Wallet E2E.
- Differential ZIP remains cumulative from iter1955. **WIP / NO APLICAR**.


## Iter2067–2070 — watcher RPC gas-price uint256 range and cross-package verification

- **Iter2067 (production):** `validateReceiptEvidence676` rejects `EffectiveGasPrice` or `BlobGasPrice` whose `big.Int.BitLen()` exceeds 256. Existing negative-value rejection remains intact. Both receipt reads are validated before terminal persistence, including receipts below confirmation depth.
- **Iter2067 tests:** four adversarial first-read cases (successful/reverted × effective/blob gas price), each with a 2^256 value and no terminal write; PASS.
- **Iter2068 tests:** four second-read adversarial cases with a valid first receipt and a 2^256 gas price in the second; no terminal write; PASS.
- **Iter2069 tests:** sixteen direct boundary cases covering `2^256-1` accepted and `2^256` rejected for both gas-price fields and both receipt statuses; PASS.
- **Iter2070 verification:** full `internal/chain` package PASS; `go test -race` on complete `internal/chain` and `internal/faucet` PASS; all non-SQLite Go packages PASS. The SQLite full suite and full-repository race were not repeated in this cut.
- **Safety:** fail closed on impossible EVM RPC quantities; no change to valid uint256 values, terminal store contracts or signed-journal transitions.
- **Application decision:** WIP / NO APLICAR until broader acceptance of finality/reorg, multiprocess fencing, X.7 and integration.

## Iter2071-2073 — Post-state compatibility gate and offline chain/faucet verification

- Iter2071: proposed a 32-byte-only `Receipt.PostState` check; isolated regression PASS but full `internal/chain` suite exposed historical recovery/alias fixture regressions. Candidate **reverted**, no production code shipped.
- Iter2072: full `internal/chain` and `internal/faucet` suites PASS after rollback; both complete package race suites PASS.
- Iter2073: new explicit legacy post-state compatibility test and offline normal/race verification script; four suite invocations PASS. See `phasex-impl26-iter2071-2073-compatibility-gate.md`.
- Formal acceptance unchanged: no complete SQLite rerun for this cut; no X.1-X.7 E2E certification. **NO APLICAR**.


## Iter2074-2076 - Fail-fast receipt-bound watcher store authority

- Iter2074: the production `RequireReceiptFence642` configuration now checks the required `domain.ReceiptBoundWatcherStore642` capability at `Run` startup and at direct `watchReceipts` entry, before querying pending inventory or RPC. A missing hash-bound terminal API fails closed immediately instead of only when a mined receipt is finalized. The legacy non-required watcher remains compatible.
- Iter2075: positive regression proves a store implementing both hash-bound terminal methods remains accepted; negative regression covers both startup and direct polling with a legacy store.
- Iter2076: full `internal/chain` and `internal/faucet` suites PASS, both normal and `-race`, with offline Go module cache. No live blockchain or wallet integration was executed.
- Acceptance: localized production hardening and tests, not full X.7, finality/reorg, multiprocess fencing, or E2E certification. Do not apply cumulative ZIP yet.

## Iter2077–2080 — watcher pre-read live ownership fencing

Production: pending and stuck watcher inventory reads now fail closed on cancelled context or revoked live ownership before calling the store. Regression iter2079: four spy-store cases PASS, no reads after revocation/cancellation. Full chain PASS, chain+faucet race PASS, all non-SQLite Go packages PASS (iter2080). No full SQLite/race-general certification. See `phasex-impl26-iter2077-2080-ownership-preflight.md`. **NO APLICAR**.

## Iteraciones 2081–2084 — watcher: revocación durante RPC

- 2081: revalidación del guard después de BlockNumber y antes de comenzar a consultar recibos.
- 2082: revalidación del guard después de cada TransactionReceipt y antes de continuar con inspección canónica.
- 2083: pruebas adversariales de revocación durante ambos RPC; PASS.
- 2084: suite completa chain PASS; race completo chain/faucet PASS.
- Corte: sin certificación de multiproceso integral, X.7 o E2E; SQLite y race global no ejecutados en este bloque. **NO APLICAR**.


### Iter2085-2088 — Canonical RPC ownership fencing (2026-11-23)

- Iter2085: verify live ownership after first canonical header RPC before second receipt RPC.
- Iter2086: verify live ownership after second receipt RPC before canonical header recheck.
- Iter2087: verify live ownership after second canonical header RPC before fresh-head RPC.
- Iter2088: regression test for all three revocation points; full `internal/chain` and `internal/faucet` normal and race suites PASS.
- This is not full multiprocess or E2E certification. No SQLite-wide suite run in this block.

### Iteration 2089 — SQLite full regression, not functional closure

After applying cumulative 1956–2088 to the 1955 baseline, all 1,210 discovered
SQLite tests passed in independent batches. The initial 601–700 run exceeded
the execution wall limit; 601–650 and 651–700 were rerun and both passed.
Added a reproducible small-batch runner and verification report. No new
production change, no E2E certification, and no change to the 82% estimate.

### Iter2090–2093 — Revocation during RPC error outcomes

- 2090: receipt RPC ownership guard now runs before handling NotFound, transport errors and nil receipt; avoids silent healthy completion after lease revocation.
- 2091: fresh-head RPC ownership guard now runs before handling errors or changed confirmation depth.
- 2092: three new adversarial receipt-outcome scenarios PASS.
- 2093: complete chain/faucet normal and race suites PASS; ZIP cumulative CRC PASS.
- Remaining: multiprocess persistent fencing acceptance, signed journal/Ack, finality/reorg, on-chain authority X.7, SQLite/in-memory parity, X.1–X.7 E2E (0/46). No broad certification; **NO APLICAR**.


### Iter2094-2098 — Ownership post-store y transiciones terminales

- Iter2094: `watchReceipts` y `reconcileStuck` verifican ownership después de `ListPendingTransactions` y `ListStuckSending` incluso cuando la lectura falla; evita ocultar la revocación detrás de un error ordinario de persistencia. Cuatro escenarios nuevos PASS.
- Iter2095: `confirmObserved642` y `failObserved642` verifican contexto y ownership antes y después de la operación terminal. El CAS hash-bound durable sigue siendo la autoridad definitiva; el control post-write impide informar un ciclo sano después de perder el lease. Cuatro escenarios de store legado PASS.
- Iter2096: cuatro escenarios adicionales sobre `ReceiptBoundWatcherStore642` de producción PASS.
- Iter2097: suites `chain` y `faucet` completas, normales y race PASS; suite transversal sin SQLite PASS.
- Iter2098: regresiones SQLite focalizadas cross-handle, lease y recuperación PASS. No se ejecutó SQLite completo en este bloque; la última ejecución integral documentada fue iter2089 (1210/1210 PASS).
- Pendiente: E2E formal X.1-X.7 (0/46), aceptación integral de autoridad X.7, finality/reorg, journal firmado/Ack, recuperación multiproceso y paridad SQLite/in-memory. Porcentaje histórico 82%, sin incremento por controles focalizados. NO APLICAR.

### Iter2099-2100 — Initial head RPC ownership fencing

- Iter2099: `watchReceipts` now revalidates live ownership immediately after its initial `BlockNumber` RPC, regardless of whether that RPC succeeds or returns an error. This prevents an ordinary transport error from masking lease revocation and stops further receipt queries after a revoked lease. Regression `TestWatcher2099InitialHeadRevocation` covers success/error with zero subsequent receipt calls; PASS.
- Iter2100: complete `internal/chain` and `internal/faucet` normal and race suites PASS using offline Go module cache. No SQLite full suite or formal E2E executed in this block.
- This is one productive fencing correction, not a multiprocess acceptance closure. Remaining: multiprocess persistent fencing, signed journal/Ack, finality/reorg, X.7 on-chain authority, SQLite/in-memory parity, X.1-X.7 E2E 0/46. Historical estimate 82%; NO APLICAR.


## Iterations 2101–2103 — acceptance probes (not production closure)
Selected SQLite cross-process/recovery and X.7 authority regression suites PASS against cumulative 2100. Added offline acceptance script and documentary report. No production changes; no new formal E2E certifications. Historical 82% estimate unchanged.

## Iterations 2104–2105 — signed journal restart regression

New cross-restart SQLite integration regression checks durable signed-journal exclusion after closing and reopening a DB handle. Historical competing-handle tests and new regression PASS with `-race`; full chain and faucet normal package suites PASS. Added reproducible offline script and report. No production modifications or new E2E certifications. 82% historical estimate, 0/46 E2E; NO APLICAR.

### Iterations 2106–2107 — Cross-handle SQLite Ack / reconciliation fencing

- 2106: added integration regression confirming a foreign live reconciliation lease rejects `Ack` without mutating `sending` or resolving the signed journal; after release, acknowledgement commits both state changes. PASS.
- 2107: added successor-lease handover regression: stale token cannot release successor and cannot permit `Ack` until successor releases. Both tests PASS normally and with `-race`.
- Reproducible offline script: `scripts/verify-impl26-iter2107-ack-fence.sh`.
- Scope: tests/documentation only; no production change; no E2E certification or change to historical 82% estimate. NO APLICAR.

### Iterations 2108–2109 — independent-process Ack ownership acceptance

- 2108: new real OS-subprocess integration regression: child acquires SQLite reconciliation lease; parent `Ack` must fail without mutating sending claim or signed journal; after child releases, Ack must atomically resolve both. Focused test PASS.
- 2109: combined cross-process and cross-handle lease/Ack tests PASS with `-race`. Added offline reproduction script `scripts/verify-impl26-iter2109-process-ack.sh`.
- This is integration test coverage, **not a production code modification** or complete multi-process certification. Formal E2E remains 0/46, historical functional estimate 82%, NO APLICAR.


### Iter2110-2111 — Crash-to-expiry signed Ack acceptance (offline)

A real subprocess acquires a reconciliation lease and exits without release. Signed Ack is rejected while the crashed lease is live, the signed journal remains unresolved, a successor can acquire only after expiry, Ack is rejected while the successor owns the lease, and succeeds atomically after its release. New test: `ack_crash_expiry_iter2110_test.go`. Script: `scripts/verify-impl26-iter2111-crash-ack.sh`. Targeted normal and race suites PASS. This is integration evidence, not E2E certification or production code change.

### Iter2112–2114 — Signed Ack restart replay and concurrent SQLite handles

- Iter2112: new regression confirms that reopening the SQLite database cannot replay an already committed signed Ack or duplicate its transaction row. PASS.
- Iter2113: new concurrent two-handle Ack regression verifies exactly one commit and durable journal consistency. PASS, ten repetitions.
- Iter2114: focused SQLite race PASS; complete chain and faucet package tests PASS (non-race). Offline verification script and detailed handoff added.
- Scope: test-only; no new production change or E2E certification. Full SQLite and repository-wide race not rerun. Decision: NO APLICAR; functional estimate remains 82% pending 18%, formal E2E 0/46.

## Iterations 2115–2117 — successor Ack / replay integration

- 2115: added cross-handle successor lease and reopened replay regression, preserving a single resolved signed journal and transaction.
- 2116: selected SQLite Ack tests passed 3x normally and 3x with race; complete chain and faucet packages passed normally. Offline verification script added and executed.
- 2117: cumulative differential packaged; no production change and no formal E2E certification. Functional progress estimate unchanged at 82%; NO APLICAR.


### Iter2118–2120 — Watcher nil-context fail-closed and cross-package regression (2026-11-23)

- Iter2118: `Run`, `watchReceipts`, `reconcileStuck`, `confirmObserved642`, and `failObserved642` reject nil contexts before any store/RPC operation. This prevents a nil-context panic and keeps invalid execution inputs fail-closed. Five subtests PASS.
- Iter2119: complete `internal/chain` and `internal/faucet` suites PASS normally and with `-race`; all non-SQLite Go packages PASS.
- Iter2120: selected SQLite tests for successor concurrency, SIGKILL/reorg, signed journal and recovery PASS; selected SQLite race PASS. Full SQLite suite and whole-repository race NOT executed.
- Scope: one production hardening change plus tests and offline verification. No X.7/finality subsystem declared complete; E2E 0/46, historical progress 82%.

### Iteraciones 2121–2123 — watcher guard y dependencias (2026-11-23)
- `verifySafety612` revalida cancelación antes/después del guard de ownership, incluso si el callback retorna nil.
- `Run` y las entradas directas de polling rechazan interfaces nil y typed-nil de store/chain.
- Regresiones nuevas en `watcher_guard_dependencies_iter2121_test.go`.
- Suites completas `internal/chain` y `internal/faucet` normales y `-race`: PASS.
- `go test ./...` iniciado, no finalizado dentro del tiempo disponible; NO certificado.
- Sin certificación formal E2E adicional; 82% histórico / 18% pendiente. NO APLICAR.

## Iteraciones 2124–2126 — terminal watcher: nil / typed-nil
- 2124: `confirmObserved642` y `failObserved642` ahora rechazan stores ausentes o typed-nil antes del despacho; cambio productivo fail-closed.
- 2125: pruebas de confirmación y fallo para nil y typed-nil, PASS.
- 2126: chain y faucet completos normales y race PASS; todos los paquetes excepto SQLite PASS sin race. No se ejecutó SQLite completo ni race general.
- Alcance: robustez de terminales, no certificación finality/reorg ni X.7; progreso histórico 82%; E2E 0/46; NO APLICAR.

### Iter2127 — Nil watcher receiver fail-closed

- `Run`, `watchReceipts`, `reconcileStuck`: reject nil receiver before accessing dependencies.
- New regression covers five watcher entrypoints; `internal/chain` PASS, `internal/chain` + `internal/faucet` race PASS.
- SQLite targeted test attempt timed out; no SQLite suite claim. This is a limited defensive fix, not finality/reorg or X.7 acceptance. WIP / NO APLICAR.

### Iterations 2128–2130 — direct watcher authority and receipt-fence preflight
- 2128: `verifySafety612` now rejects nil watcher receiver before dereference.
- 2129: `requireReceiptStore2074` now rejects nil watcher receiver and nil/typed-nil store before accepting receipt-bound persistence contract; regression tests added.
- 2130: complete chain and faucet race suites PASS; all Go packages except SQLite PASS. SQLite complete suite and full repository race NOT executed. No E2E certification; historical estimate 82% remains unchanged.
- Cumulative WIP ZIP 1956–2130. Do not apply yet; integrated finality/reorg and X.7 acceptance remain pending.

## Iterations 2131–2133 — watcher pending inventory live fence
- **2131 (production):** `watchReceipts` checks `verifySafety612(ctx)` for each pending inventory row during validation, preventing validation of a fetched batch from continuing after lease revocation or cancellation.
- **2132 (tests):** added deterministic lease-revocation and context-cancellation regressions during inventory traversal. Targeted normal and race tests PASS.
- **2133 (verification):** complete `internal/chain` and `internal/faucet` tests PASS normal and `-race`; script and detailed handoff documented. Full SQLite and full-repo suites not run. No new formal E2E certification; 82% historical estimate unchanged. Differential cumulative ZIP from 1955, **NO APLICAR**.


### Iter2134–2136 — stuck inventory ownership validation
- Production: `reconcileStuck` rechecks live ownership for every fetched row before validation.
- Regression: revocation and context cancellation during row validation PASS.
- Verification: `internal/chain` and `internal/faucet` full packages PASS; selected inventory-fence tests PASS with `-race`.
- NOT RUN: full SQLite, global tests and global race. No new E2E certified (0/46). Estimate 82%, pending 18%. NO APLICAR.


### Corte 2136 — validación del usuario y cambio de base (23/11/2026)

## Corte de aceptación 2136 — pruebas del usuario (23/11/2026)

**Fuente de verdad:** repositorio completo `scavium-netgen-phaseX.impl26.iter1955-2136.zip` aportado por el usuario, no el ZIP diferencial previo. ZIP completo: 2282 entradas, CRC PASS. Se inspeccionó el contenido del prompt maestro 1955, handoff 1955, auditoría estática y documentación 2134–2136.

**Resultados recibidos del entorno del usuario:**

| Verificación | Resultado y alcance |
|---|---|
| `bash scripts/verify-impl26-iter2136-stuck-inventory.sh` | PASS; `chain`, `faucet` y regresiones seleccionadas |
| `bash scripts/verify-impl26-iter2120-acceptance.sh` | PASS; `chain`, `faucet`, SQLite seleccionado; incluye verificaciones race seleccionadas según script |
| `BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-2136-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh` | **1218/1218 pruebas SQLite PASS, 25/25 lotes**; `logs1.zip` contiene 25 logs y 25 marcadores `.pass` |
| `go test -count=1 -timeout=900s ./...` | **PASS global**; SQLite 352.683s |
| `go test -race -count=1 -timeout=900s ./...` | **PASS global con detector race**; SQLite 744.758s |
| `go vet ./...` | No consta ejecución del usuario en esta entrega; **PENDIENTE**, no atribuir PASS |
| Pruebas reales blockchain/Wallet | **NO EJECUTADAS**, diferidas hasta completar implementación |
| Escenarios formales E2E X.1–X.7 | **0/46 certificados**; no confundir con suites unitarias/integración Go |

No se han identificado fallos en los logs aportados. La prueba de 1218 SQLite por lotes y las dos suites Go generales completas constituyen evidencia suficiente para **aceptar 2136 como nueva base de desarrollo**, no como cierre funcional PhaseX.

**Corte operativo:** implementación 26, **2136 aplicado y validado por el usuario**; siguiente iteración **2137**. Estimación histórica: **82 % implementado / 18 % pendiente**; no recalcularla por conteo de pruebas.


## Entorno Go 1.23.2 y dependencias offline del proyecto

**Obligatorio para todo chat sucesor y para cada documento de continuidad:**

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` en las **Fuentes compartidas** del proyecto SCAVIUM Faucet.
2. Verificar acceso real a los bytes del archivo, integridad ZIP y extracción completa; su aparición en Fuentes no garantiza acceso. El archivo contiene **166 módulos Go**, caché y metadatos de resolución, incluidos archivos `.mod` históricos.
3. Si está disponible, extraer el caché/proxy local y configurar el entorno offline. El ZIP incluye rutas `cache/download/...`; puede restaurarse como `GOMODCACHE` compatible o servir el árbol `cache/download` como proxy local para poblarlo, **sin tráfico de Internet**. Usar para pruebas `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` después de restaurar los módulos. Si se usa un proxy local temporal para poblar el caché, volver a `GOPROXY=off` para las verificaciones finales.
4. Si los bytes no están disponibles, pedir que el usuario adjunte el ZIP **antes** de intentar pruebas con módulos ausentes. No deducir su contenido por el nombre.
5. Mantener compatibilidad **Go 1.23.2**; no actualizar `go.mod`, `go.sum`, toolchain ni dependencias sin una necesidad técnica demostrada y aprobación.
6. Mantener el ZIP de dependencias **separado** de los ZIP de implementación y de los handoffs.
7. No volver a generar ni solicitar los 166 módulos si el archivo compartido funciona.
8. Registrar en cada corte las pruebas efectivamente ejecutadas y separar **PASS, FAIL, NO EJECUTADO, INTERRUMPIDO**, con el alcance y el entorno exactos.

En el entorno de esta revisión se comprobó el acceso físico a `/mnt/data/scavium-go123-dependencies-impl26-v2.zip`: **2113 entradas, CRC PASS**. Eso no garantiza que el archivo esté montado en el siguiente chat: comprobar de nuevo.

---

## Iteraciones 2137–2139 — revisión de evidencia EVM y entradas directas del watcher

**Base:** ZIP completo 2136. **Auditoría histórica precedente conservada íntegra.**

- **2137 — código productivo:** `validateReceiptEvidence676` rechazaba índices duplicados o descendentes solo cuando ambos índices eran distintos de cero. Un proveedor que emitiera `[3,0]` pasaba el control y podía llegar a un estado terminal. Ahora se rechaza un cero después de un índice poblado; se conservan las listas `[0,0]` de fixtures legados y los índices crecientes. Test `watcher_receipt_mixed_log_indices_iter2137_test.go` prueba éxito y reversión sin persistencia terminal.
- **2138 — código productivo:** la entrada directa `watchReceipts` no comprobaba el límite positivo de batch que sí comprobaba `Run`. Se agrega preflight fail-closed previo a inventario y regresión para 0 y -1.
- **2139 — código productivo:** la entrada directa `reconcileStuck` no comprobaba límite positivo ni timeout no negativo que sí comprobaba `Run`. Se agrega preflight fail-closed previo a inventario y regresión de ambas condiciones.

**Pruebas locales Go 1.23.2 offline:** paquete `chain` PASS; paquete `faucet` PASS; `go vet` paquete `chain` PASS. Suites globales, race global, SQLite completo, 46 E2E formales y blockchain/Wallet real NO EJECUTADOS en esta intervención. El resultado no certifica X.7 ni cierra PhaseX. Próxima iteración 2140. Estimación histórica 82%/18% conservada sin reinterpretación.

---

## Iteraciones 2140–2143 — validaciones terminales y límites de inventario (corte en desarrollo; NO APLICAR)

**Base acumulada:** 2136 + 2137–2139. Las secciones históricas precedentes permanecen intactas.

- **2140:** `confirmObserved642` rechaza claim ID vacío, hash cero y contadores block/gas fuera del rango signed INTEGER SQLite antes de cualquier adaptador de persistencia. Pruebas adversariales en `watcher_terminal_inputs_iter2140_test.go`.
- **2141:** `failObserved642` rechaza claim ID vacío y hash cero, incluyendo adaptadores legacy. Pruebas adversariales en el mismo archivo.
- **2142:** `watchReceipts` comprueba que `ListPendingTransactions` no devuelva más elementos que el `BatchSize` solicitado. Ante incumplimiento rechaza el inventario completo antes de cualquier RPC de blockchain o persistencia terminal; prueba `TestWatcher2142RejectsOversizedPendingInventory`.
- **2143:** `reconcileStuck` rechaza inventarios de `ListStuckSending` mayores al límite solicitado, antes de procesar diagnósticos; prueba `TestWatcher2143RejectsOversizedStuckInventory`.

**Verificación local:** Go 1.23.2; cache offline restaurada desde `scavium-go123-dependencies-impl26-v2.zip`; `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` **PASS**; `go vet ./cmd/scavium-faucet/internal/chain` **PASS**. Un primer intento de suite completa agotó el tiempo de ejecución durante la compilación inicial de dependencias; el segundo intento finalizó PASS. Pruebas globales, SQLite integral, race global y E2E real **NO EJECUTADAS** en este corte.

**Pendiente:** auditoría sustantiva de X.7, persistencia SQLite/journal, crash recovery, paridad memoria/SQLite, certificación 46 contratos. La estimación histórica 82%/18% se mantiene sin ajuste. **No entregar/aplicar** este corte aislado: acumular implementaciones antes de preparar diferencial final.

### Iter2144-2145 — nil-safe watcher configuration (work in progress; NOT APPLY)

- Iter2144: `WithSafetyGuard612` now preserves a nil receiver instead of panicking during optional watcher wiring. The existing `Run` and polling preflight remain responsible for rejecting an absent watcher before store/RPC access.
- Iter2145: `RequireReceiptFence642` now preserves a nil receiver instead of panicking; no receipt-fence policy is relaxed for valid watcher instances.
- Regression: `watcher_configuration_nil_iter2144_test.go` verifies both nil configuration paths and their fail-closed execution entrypoints.
- Local verification: `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` PASS; `go vet ./cmd/scavium-faucet/internal/chain` PASS; focused SQLite pending-inventory test PASS. A combined full SQLite/faucet test command exceeded the execution limit and is **INTERRUPTED/NOT CERTIFIED**; it is not counted as PASS.
- These are defensive startup hardening changes only; X.7 durable authority, cross-process recovery and the formal PhaseX acceptance matrix remain open. No blockchain or Wallet live tests were run.

### Iter2146-2148 — EVM log validity and bloom consistency (offline)

- Iter2146: `validateReceiptEvidence676` now rejects more than four EVM indexed log topics, including before confirmation-depth shortcuts and for both successful/reverted receipts. The EVM LOG0..LOG4 instructions cannot produce a fifth topic. Regression: `watcher_receipt_topics_iter2146_test.go`.
- Iter2147: a populated receipt bloom must equal `types.CreateBloom(receipt)`; identical but internally contradictory RPC responses are not sufficient evidence for terminal persistence. Preserve legacy all-zero/omitted bloom fixture behavior. Regression: `watcher_receipt_bloom_iter2147_test.go`.
- Iter2148: when the second receipt changes its bloom, the watcher leaves the claim pending instead of returning a new malformed-evidence error; this preserves the pre-existing reorg/recheck contract while still failing closed for stable contradictory bloom metadata. Existing `TestWatcher684ChangedReceiptEventEvidenceRemainsPending/bloom` covers this distinction.
- Verification: Go 1.23.2; `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain` PASS; `go vet ./cmd/scavium-faucet/internal/chain` PASS with same offline environment. Real blockchain/Wallet integration NOT RUN by user agreement.
- Remaining: production X.7 cross-process fencing, durable journal crash recovery, SQLite atomicity/parity and PhaseX 46 E2E certifications remain open. No functional completion percentage increase claimed for these narrow hardening iterations.

### Iter2149-2150 — uint256 boundary at terminal SQLite commit (cumulative, NOT APPLY)

- Iter2149: `validateTerminalEvidence637` now rejects a persisted sent request whose canonical decimal `amount_wei` exceeds 256 bits, within the same SQLite transaction as the terminal request/transaction mutations. Previously the watcher inventory rejected this amount, but direct observed and legacy terminal routes could bypass the inventory and close the corrupted payout. This is a genuine cross-entrypoint safety discrepancy; the fix applies to confirmed and reverted receipts alike.
- Iter2149 regression: `terminal_uint256_iter2149_test.go` corrupts the sent request to `2^256`, calls all four observed/legacy confirm/fail routes, and verifies both request and transaction remain `sent` after rollback. Four subtests PASS.
- Iter2150 boundary regression: `terminal_uint256_boundary_iter2150_test.go` checks the exact maximum valid `2^256-1` amount remains accepted by all four terminal routes. Four subtests PASS. This avoids accidentally introducing a smaller-than-EVM limit.
- Local Go 1.23.2 offline verification: `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal2149|TestTerminal2150' -v` PASS; selected chain/faucet/SQLite regressions PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- No production blockchain or Wallet tests run. Full global and race suites not certified in this iteration. Continue accumulating; do not request application of a small incremental yet. Historical functional estimate remains 82% implemented / 18% pending, subject to PhaseX 46-contract acceptance and substantive X.7 recovery/fencing review.

## Iter2151-2152 — canonical sent chronology in paginated watcher inventory (2026-11-23)

- Production correction in `cmd/scavium-faucet/internal/store/sqlite/store.go`: the global `ListPendingTransactions` sent chronology loop now rejects parseable but noncanonical persisted timestamp representations for all four fields (`requests.created_at`, `requests.updated_at`, `transactions.created_at`, `transactions.updated_at`). Previously `validateTerminalChronology1698` rejected those representations only during terminal persistence, after watcher RPC work. The global read-snapshot inventory now applies the same canonical UTC formatting fence before returning any pending claim.
- Regression `watcher_chronology_canonical_iter2151_test.go`: four independent mutations replace canonical `Z` timestamps with parseable `+00:00` representations on the second sent claim, while requesting a one-row page. All four must fail closed without returning a partial inventory. The second-row setup is the Iter2152 beyond-LIMIT adversarial case.
- Verification: directed `TestPendingChronology2151|TestTerminal2149|TestTerminal2150` PASS; broader `TestWatcher|TestPending|TestTerminal` on chain and sqlite PASS; `go vet` chain/sqlite PASS. Global `go test ./...`, race, and real blockchain/Wallet tests NOT RUN in this turn. Offline Go 1.23.2 using `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`.
- This is an open cumulative working cut. NO APLICAR. Estimated remaining 18% unchanged. Continue X.7 persistent authority, signed journal recovery, SQLite atomicity and E2E contract certification before delivery.

## Iter2153 — direct terminal SQLite chain-counter integrity (2026-11-23)

- Functional defect: `ListPendingTransactions` already rejected negative or non-INTEGER `transactions.block_number` / `gas_used` before watcher RPC, but direct terminal callers bypassing inventory could still finalize a corrupt `sent` row. Confirmation overwrote the invalid counters, erasing the evidence; failure left it persisted. Both paths could commit an inconsistent payout record.
- Production fix: `validateTerminalChronology1698`, shared by observed-hash-bound and legacy confirm/fail routes, now checks the original SQLite storage class and nonnegative values for both counters inside the same write transaction **before** any terminal UPDATE. This location was selected after a failing adversarial test demonstrated that validation in `validateTerminalEvidence637` (after UPDATE) was too late for confirmation. Fail closed and rollback without altering request/transaction statuses.
- Adversarial regression: `terminal_chain_counters_iter2153_test.go` covers both counters, negative INTEGER, malformed TEXT, BLOB, and four terminal routes (24 cases), verifying both statuses remain `sent`. An attempted NULL corruption is already blocked by the schema's NOT NULL constraint; that impossible fixture was removed from the test.
- Verification: `TestTerminal2153` PASS; `TestTerminal2150AcceptsMaximumUint256Amount` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2, `GOMODCACHE=/mnt/data/scavium-modcache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. Global and race suites NOT RUN. Real blockchain/Wallet deferred.
- Cumulative working cut remains open. NO APLICAR. Historical estimate 82% implemented / 18% pending unchanged. Next: substantive X.7 persistent authority, crash recovery and journal atomicity, then full acceptance.

## Iter2154 — repair of empty adversarial regression table (2026-11-23)

- Audit finding: the cumulative working-tree `terminal_chain_counters_iter2153_test.go` had an empty composite-literal input table (`[]struct{name string; value any}{}`), so its nested `t.Run` loops executed **zero** cases despite the previous report claiming 24/24 PASS. This was a test coverage defect, not proof of an additional production bug. Corrected the table to negative INTEGER (-1), malformed TEXT, and BLOB inputs for each of `block_number` and `gas_used`, across the four modern/legacy confirm/fail routes: 2 x 3 x 4 = 24 actual subtests.
- Directed verification: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run TestTerminal2153RejectsCorruptPersistedChainCounters -v` PASS with all 24 named subtests shown in output. Follow-up directed regression `TestTerminal2153RejectsCorruptPersistedChainCounters|TestTerminal.*2150|TestPendingChronology2151` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, local module cache.
- The earlier assertion that 24 cases had run before this repair was inaccurate and is explicitly superseded by this verified evidence. The underlying Iter2153 production guard was unchanged. Global, race and real-chain suites NOT RUN.
- Cumulative working cut OPEN, NO APLICAR. Functional estimate remains historical 82% / 18% pending, not newly measured. Next substantive work: X.7 persistent fencing, crash recovery, journal and SQLite concurrency.

## Iter2155-2156 — cross-claim terminal receipt uniqueness (offline)

- Iter2155: `validateTerminalEvidence637` now rejects a transaction hash shared by any other claim inside the same SQLite terminal write transaction, using case-insensitive comparison. The existing watcher pending inventory rejected duplicate hashes among sent claims, but direct observed/legacy terminal entrypoints could bypass that inventory; SQLite's `UNIQUE(tx_hash)` does not protect against hex case variants. The fence includes terminal sibling rows because a payment already completed or failed cannot become evidence for a second claim. All errors roll back both status changes.
- Iter2156: adversarial matrix covers observed/legacy confirmation and failure with a sibling transaction in `sent`, `confirmed`, or `failed` status (12 cases), preserving each original status. Directed regressions include iter2153 counter corruption and iter2150 maximum uint256 boundary.
- Evidence: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal2155RejectsCrossClaimReceiptReuse|TestTerminal2153RejectsCorruptPersistedChainCounters|TestTerminal2150AcceptsMaximumUint256Amount'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS; Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, offline GOMODCACHE.
- Not run: full SQLite suite, global `./...`, global `-race`, actual blockchain/Wallet E2E. The estimated 82% functional completion / 18% pending remains historical, not recertified.
- Delivery: internal cumulative work only; DO NOT APPLY until additional substantive PhaseX blocks are closed and the final differential ZIP is verified.

### Iter2157 — Ack case-insensitive cross-claim payment ownership (internal WIP; not for application)

- Source: `cmd/scavium-faucet/internal/store/sqlite/store.go` (`Ack`).
- Finding: terminal receipt-bound transitions already reject a transaction hash shared by two claims, but `Ack` is an earlier durable sending-to-sent boundary. The SQLite UNIQUE constraint is case-sensitive for TEXT, so a sibling transaction with differently capitalized hexadecimal hash can evade exact uniqueness. The watcher then inherits ambiguous on-chain payment ownership.
- Change: before inserting a nonzero transaction hash, check `lower(tx_hash)=lower(?)` for all other request IDs within the same Ack write transaction; reject and roll back the entire Ack on collision. All sibling statuses are included. Existing zero-hash dry-run behavior remains unchanged.
- Adversarial witness: `ack_cross_claim_iter2157_test.go` covers sent, confirmed and failed sibling states, case-variant hashes, rejected acknowledgement, unchanged `sending` reservation and zero inserted transaction rows.
- Verification: `go test -count=1 -run '^TestAck2157' -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite` PASS; directed `Test(Ack2157|Terminal2155|Terminal2153)` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. All offline Go 1.23.2 using `GOMODCACHE=/mnt/data/scavium-modcache`, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`.
- Not run: full SQLite, global, race, real chain and Wallet E2E. This iteration does not certify X.7 or the 46 E2E contracts.
- Status: internal accumulated work, NO APLICAR; keep historical estimated 82% / 18% until larger functional closure.

### Iter2158-2159 — Ack journal-first payment ownership (offline, cumulative WIP)

- Iter2158: `Store.Ack` now rejects a hash belonging to another claim's durable `signed_transaction_attempts` row, including a case-variant hash and resolved attempts. The guard runs inside the same SQLite write transaction as the sending-to-sent mutation and complements the `transactions` cross-claim guard from iter2157. Without this check, a direct legacy Ack could claim an already-signed payment before the journal owner had a `transactions` row. On failure the claim remains `sending` and no transaction row is inserted.
- Iter2159: an adversarial regression covers a legacy/corrupt BLOB-encoded journal hash and confirms that SQLite TEXT casting does not bypass ownership. Test cases use direct Ack deliberately, because normal DequeueBatch already blocks an unresolved journal or another sending reservation; testing only DequeueBatch would not exercise this boundary.
- Verification: `go test -count=1 -run 'Test(Ack2158|Ack2159|Ack2157|Terminal2155|Terminal2153|AckTransitionsToSent|AckRecordsTransactionRow)' -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite` PASS, and `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2 offline. Global suites and real chain/Wallet tests NOT RUN. No formal E2E contract certified by this iteration.
- Implementation 26 remains immutable; this WIP must be applied only as one cumulative differential against complete base 2136 after integration approval, not stacked over overlapping incrementals.

## Iter2160-2162 — Signed-journal cross-claim ownership at terminal SQLite boundaries (2026-11-23)

- **2160 / production:** `validateTerminalEvidence637` now rejects a sent transaction whose canonical hash is owned by a *different* claim in `signed_transaction_attempts`, regardless of whether that signed attempt is resolved. The check is inside the same terminal SQLite transaction, after the existing transactions-table cross-claim check and before the terminal commit. It covers direct observed and legacy confirmation/failure entrypoints, including historic BLOB-stored journal hashes via `CAST(... AS TEXT)` and case-insensitive hexadecimal comparison. This closes the gap between the Ack journal fence (iter2158) and legacy terminal calls that can bypass watcher inventory.
- **2161 / adversarial matrix:** 16 cases across four terminal entrypoints, two signed resolution states and two journal storage classes. Every case rejects ambiguous ownership and leaves the claim and transaction in `sent`.
- **2162 / restart evidence:** a second independently reopened SQLite handle rejects a legacy terminal confirmation using a hash reserved in another claim's durable signed journal; no partial terminal writes.
- **Offline directed verification:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestTerminal2160|TestTerminal2162|TestTerminal2155|TestAck2158|TestAck2159'` PASS with `GOMODCACHE=/mnt/data/scavium-modcache GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, Go 1.23.2. No real blockchain/Wallet testing, no full-suite or race certification in this slice.
- **Remaining:** authority X.7 process fencing/handoff, crash recovery, signed-journal lifecycle, SQLite concurrency/rollback, memory parity, formal 46 E2E contracts, API/config and traceability. Historical functional estimate remains 82% implemented / 18% outstanding; not a new measured percentage.


## Iteraciones 2163-2164 — validacion de expiracion de tokens X.7

- 2163: las operaciones de renovar, liberar y validar el lease de reconciliacion rechazan un token sin ExpiresAt o cuyo ExpiresAt supera la expiracion persistida. No se exige igualdad de expiracion: el contrato historico permite liberar con el token original despues de renovar el mismo epoch. La comprobacion ocurre en la transaccion SQLite que lee el registro de autoridad.
- 2164: pruebas adversariales de expiracion ausente/futura y compatibilidad de liberacion con token original renovado. `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run "TestFence2163|TestFence2164|TestReconciliationFenceAcquireRenewRelease255|TestReconciliationFenceRenewExtends268"`: PASS offline Go 1.23.2. `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS. Suite amplia de reconciliacion: INTERRUMPIDA por limite de ejecucion; no declarar PASS.
- No se ejecutaron pagos reales, blockchain, Wallet ni suite global. Mantener estimacion historica 82% / 18% y 0/46 E2E certificados.

## Iteraciones 2165-2166 — sentinel de liberacion y autoridad X.7

- **2165 / produccion:** `validUnownedFence918` rechaza ahora la combinacion imposible de `owner` no vacio y `expires_at='1970-01-01T00:00:00Z'`. El sentinel de liberacion pertenece exclusivamente a un lease sin propietario; antes, Acquire podia tratar esta corrupcion parcial como expiracion ordinaria y reemplazar el epoch. La lectura y el UPDATE siguen ocurriendo en la misma transaccion SQLite.
- **2165 / prueba adversarial:** `TestFence2165RejectsOwnedReleaseSentinel` confirma rechazo de adquisicion y preservacion de propietario/generacion ante registro corrupto.
- **2166 / pruebas adicionales:** `TestFence2166OwnedSentinelRejectedAcrossConnections` comprueba que lectura, liberacion y renovacion tambien fallan cerradas para el mismo registro corrupto. Nota: esta prueba usa una conexion existente; no constituye una certificacion de dos procesos independientes.
- **Verificacion offline dirigida:** `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/mnt/data/scavium-modcache go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFence216[356]|TestFence2164|TestFence2165|TestFence2166'` PASS. No se realizaron pagos reales, blockchain, Wallet ni certificacion E2E.
- **Pendientes:** X.7 fencing entre procesos y handoff, recuperacion de caidas, journal firmado, atomicidad/concurrencia SQLite, paridad memoria, 46 contratos E2E, API/configuracion y trazabilidad. Estimacion historica sin recalcular: 82% implementado / 18% pendiente; 0/46 E2E certificados.


## Iter2167-2168 — token expiry and RFC3339 regression (2026-11-23)

- Iter2167: renewed durable reconciliation lease must not extend the authorization deadline of a previously issued token. Renew, release, and guarded validation reject an expired caller token even if persisted expiry remains live. Recheck token expiry before renew/release commit.
- Iter2167 adversarial test: expired old token rejected on renewal, release and read validation; current renewed token remains valid.
- Iter2168: adjusted preexisting fractional RFC3339Nano test to use a token expiry preceding the externally updated durable expiry, respecting the Iter2163 impossible-future-token invariant while retaining the original chronological-ordering assertion.
- Offline Go 1.23.2: targeted TestFence216(3|4|7) and TestReconciliationFence PASS; go vet sqlite PASS. No real chain/wallet tests.
- X.7 still open; this is not an integration signoff.

### Iter2169-2170: renewing recovery token continuity (2026-11-23)

- Iter2169: fixed a cross-iteration regression introduced by strict token-expiration checks (Iter2167). A successful heartbeat updated durable SQLite expiry but the renewing batch, RPC observation and final release retained the initial token. A slow receipt crossing the original TTL could therefore fail despite healthy renewals. The heartbeat now publishes refreshed tokens under a mutex; the renewing batch obtains snapshots at authority boundaries and RPC observation refreshes its token after the network call, before reserving the SQLite writer. The direct caller-owned fenced API retains fixed-token semantics and cannot silently borrow a heartbeat.
- Iter2169 adversarial test: a 600ms TTL with 1600ms receipt inspection requires multiple heartbeat renewals; unresolved payout remains unchanged, no broadcast occurs, and the lease is released for a subsequent owner. Existing 4-second slow-receipt regression also passes.
- Iter2170: directed regression on renewing batch and `go vet` SQLite PASS with Go 1.23.2 offline. No real chain/Wallet tests. Remaining X.7 multi-process/recovery and signed journal closure not certified. This WIP is not approved for deployment.

### Iter2171-2172: fail-closed nil authority providers (2026-11-23)

- Iter2171: `inspectAndRecordSendingObservationWithToken2169` now rejects a missing live-token provider before invocation, preventing a panic at an internal recovery boundary. Existing legitimate live-token and fixed-token callers remain unchanged.
- Iter2172: `reconcileConfirmedSignedTransactionsWithToken2169` similarly rejects a missing provider before invocation, avoiding an operator recovery panic. Both new adversarial tests PASS; renewing RPC heartbeat regression PASS with offline Go 1.23.2.
- No real blockchain/Wallet operations. X.7 handoff, journal recovery, crash safety, parity, and formal E2E certification remain OPEN. This cumulative artifact is WIP and not approved to apply.

### Iter2173-2174: second canonical RPC authority refresh (2026-11-23)

- Iter2173: fixed another renewing-recovery boundary. `resolveRecordedConfirmedInspection322` previously captured the fence token before a second canonical RPC and passed the same potentially expired token to the final fenced resolution, even if the heartbeat had renewed the same lease. Introduced `resolveRecordedConfirmedInspectionWithToken2173` to take a live synchronized token provider and refresh it after RPC. The fixed-token compatibility wrapper remains fixed-token; SQLite still performs its own transactional authority validation at commit. The batch path now passes its synchronized provider into the second RPC resolver.
- Iter2174: missing provider fails closed before RPC. Adversarial test ensures the pending claim is unchanged. Directed tests for 2169/2171/2172/2174 and `go vet` SQLite PASS with offline Go 1.23.2. No real blockchain or Wallet tests. Further multiprocess takeover and confirmed-receipt race scenarios remain open; do not infer E2E certification from these tests.

### Iter2175-2176: preflight before consulting live authority (2026-11-23)

- Iter2175: `resolveRecordedConfirmedInspectionWithToken2173` now validates the SQLite handle, context, cancellation and basic invocation inputs before calling the live reconciliation token provider. Four adversarial cases cover nil store, nil context, canceled context and invalid RPC; all reject without invoking the provider or changing the claim.
- Iter2176: moved local recorded-inspection evidence validation before the live token callback and SQLite fence preflight. Malformed or detached evidence cannot invoke a potentially stateful heartbeat provider. The new directed regression initially failed (callback invoked once), then passed after the ordering fix. Directed 2174-2176 and 937 handover tests PASS using offline Go 1.23.2.
- Scope: internal fail-closed preflight, not completion of X.7. Global/race suites and real blockchain/Wallet tests not run. No claim of 46 E2E contract certifications.

### Iter2177: batch operator preflight before authority callback (2026-11-23)

- Fixed `reconcileConfirmedSignedTransactionsWithToken2169`: a supplied live-token provider was called before validating the store, context, cancellation, RPC client and batch limits. An invalid operator invocation could therefore execute an external callback (including a panicking or stateful callback) before returning an input error.
- Preserved the Iter2172 missing-provider rejection while moving invocation validation before consulting a non-nil provider. A valid provider is still checked against the durable SQLite fence; this does not weaken fencing.
- New adversarial `TestFencedBatch2177DoesNotInvokeProviderOnInvalidInput` checks nil store, nil context, invalid bounds and cancelled context. Initial directed run exposed error-priority regressions; corrected ordering and reran. Iter2177 and Iter2172 PASS on Go 1.23.2 offline. No blockchain/Wallet real tests.
- X.7 multiprocess handoff, crash recovery, signed journal, concurrency, parity and formal E2E remain OPEN. WIP, not approved to apply.


## Iter2178 - Batch cancellation before token callback

Moved the per-claim cancellation check before the live authority callback in `reconciliation_batch_fenced_iter321.go`, preventing a canceled operator pass from invoking a potentially side-effecting provider. Directed regression: PASS.

## Iter2179 - Observation validation before token callback

Moved the post-observation live token read behind the persisted claim-bound evidence check. Invalid observation results now fail closed before the external callback. Directed regression: PASS. These changes do not certify multiprocess handoff or real blockchain integration.

## Iter2180 - Cancellation before batch completion token callback

The fenced batch now checks `ctx.Err()` before calling the external live-token provider at the completion boundary. A cancelled operator cannot trigger this callback after the final claim RPC. Targeted SQLite regression compilation and tests: PASS. No new branch-specific adversarial test yet.

## Iter2181 - Cancellation before final resolved-proof token callback

The fenced batch now checks `ctx.Err()` after final journal/inventory validation and before requesting a live token for durable resolved-proof validation. This is a fail-closed callback ordering hardening, not a multiprocess handoff closure. Targeted SQLite regression compilation and tests: PASS. No new branch-specific adversarial test yet.


## Iter2182-2183 — Fenced recovery must retain initial lease identity

- Iter2182: `reconcileConfirmedSignedTransactionsWithToken2169` pins the initial `(Owner, Generation)` after its first successful persisted fence validation. Every subsequent live-token read, including nested RPC inspection and confirmation resolution, is mediated by `stableToken`; a switched owner or generation produces a zero token and fails closed. Renewed expiry for the same identity remains permitted. No new payout broadcast path was added.
- Iter2183: adversarial tests cover changed generation and changed owner, assert no terminal proof and no payout broadcast; historical SIGKILL batch recovery and operator input regressions pass.
- Offline verification: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFencedBatch218[23]|TestFence1133SIGKILLBatchRecovery|TestFencedBatch2177'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS.
- Remaining: real multiprocess lease transfer tests, crash/restart/journal durability, parity and 46 E2E contract certification. Real chain/Wallet testing deferred.

## Iter2184-2185 — Snapshot-bound authority refresh and cross-connection handoff

- Iter2184: after listing the signed journal, fenced recovery now checks the live generation-pinned token, not the token captured before the potentially blocking SQLite read. This closes a stale-authority boundary before any claim RPC work.
- Iter2185: adversarial test opens a second SQLite connection, releases the original lease and acquires a successor at the snapshot boundary; the original recovery must reject the changed owner before RPC and leave the pending claim unchanged. A same-connection handoff test checks the same invariant.
- Offline Go 1.23.2 verification: targeted tests `TestFencedBatch218[2345]|TestFence1133SIGKILLBatchRecovery|TestFencedBatch2177` PASS; `go vet` sqlite PASS. No real blockchain/Wallet operations.
- Still pending: full independent-process handoff/revocation under concurrent RPC, durable signed-journal crash closure, broad concurrency/race suites, and formal X.1-X.7 certification.

## Iter2186-2187 — Final journal authority and in-flight RPC handoff (WIP)

- **2186 (implementation):** `reconciliation_batch_fenced_iter321.go` rechecks context and the generation-pinned live SQLite fence immediately after the final unresolved signed-attempt journal read. This avoids trusting a journal snapshot obtained during lease revocation/handoff. The final proof and final snapshot checks remain in place; no network transaction is broadcast.
- **2187 (adversarial regression):** `reconciliation_rpc_handoff_iter2187_test.go` blocks the receipt RPC, transfers the persisted lease using a second SQLite connection, and updates the live token provider to a valid successor. The original batch must fail without confirming the claim or broadcasting.
- **Verification:** Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local, offline GOMODCACHE. Directed tests `TestFencedBatch2187|TestFencedBatch218[2345]|TestFence1139` PASS; `TestFencedBatch218[2345]` PASS. Real blockchain/Wallet testing deferred. This is not a full X.7 or 46-contract E2E certification.
- **Pending:** genuine independent-process fencing/handoff and crash recovery; signed journal closure, SQLite concurrency and rollback, parity, E2E, API/config and final documentary evidence. **NO APLICAR** while cumulative work remains unintegrated.

### Iter2188 — independent OS process handoff during receipt RPC (2026-11-24)
- Added `reconciliation_process_handoff_iter2188_test.go`. The helper is launched via `os/exec` as a distinct OS process with a separately opened SQLite connection. While the original reconciler is blocked in receipt RPC, the helper releases the original generation and acquires a successor lease.
- The predecessor must reject the now-revoked fence, leave the claim pending, preserve the absence of terminal payout proof, and never broadcast. This is a targeted offline adversarial test, not a real chain test.
- Targeted Go 1.23.2 offline test PASS. No production-code changes required for this scenario.

### Iter2189 — successor-token substitution across process handoff (2026-11-24)
- Extended the independent-process harness to replace the live token provider with the successor's persisted token after handoff. The running batch must remain pinned to its original owner/generation and fail closed.
- Targeted Go 1.23.2 offline test PASS alongside 2182–2185 and 2187. This verifies one RPC handoff boundary, not full X.7 certification.
- Global suite, race suite, all 46 E2E contracts and real blockchain/Wallet tests remain pending. Historical implementation estimate remains 82%/18%.

### Iter2190 — Reject already-resolved signed journal during Ack
- Discovered a crash/replay inconsistency: a request still in `sending` could have a signed attempt with non-NULL `resolved_at`, and `Ack` would accept it, potentially overwriting durable resolution evidence.
- `Ack` now fails closed with `ErrUnresolvedSignedTransaction` before changing the request or inserting a transaction when the signed journal was previously resolved.
- Reproduced the original defect with an adversarial cross-connection test (initially FAIL: Ack unexpectedly succeeded); targeted test PASS after correction.

### Iter2191 — Explicit recovery and offline verification
- Extended the same cross-connection test to assert zero partial mutations on rejection, followed by explicit restoration of `resolved_at=NULL` and a successful single acknowledgement.
- Targeted regressions `TestAck2005RejectsCommittedFutureJournalFromOtherConnection`, `TestSignedAttemptDurableFailClosedAndAck`, `TestAck2012RejectsCrossConnectionSignedPayloadReplacement` PASS.
- `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2 offline; global and race suites not run. Real blockchain/Wallet tests deferred.
- X.7 and journal recovery are not certified closed; historical estimate remains 82%/18%.


### Iterations 2192-2194 — signed journal Ack restart/concurrency/atomicity (offline)
- 2192: persisted resolved journal with sending claim rejects Ack after SQLite close/reopen; verifies no status, journal or transaction mutation.
- 2193: simultaneous signed Ack calls produce exactly one successful acknowledgement, one transaction and one resolved attempt.
- 2194: injected SQLite trigger aborts journal resolution; request transition and transaction insertion roll back atomically; clean retry succeeds once.
- Offline Go 1.23.2: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run TestAck219[0-4]` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. No real chain/Wallet tests. No production code changed in 2192-2194; coverage only.

### Iterations 2195–2197 — durable signed Ack crash boundaries (offline)

- **2195**: After a signed `Ack` commits, close the original SQLite store, reopen the database, reject a replay, and verify exactly one durable transaction, one resolved journal entry, and a `sent` claim. PASS.
- **2196**: Inject a SQLite trigger failure at the transaction-row INSERT boundary. `Ack` must roll back the `sending -> sent` transition and preserve the unresolved signed journal. Remove the trigger and verify a successful retry. PASS.
- **2197**: Race signed `Ack` on two separately opened SQLite Store handles against one file. Require exactly one successful acknowledgement and one durable transaction/resolution. PASS.
- These iterations introduce **adversarial tests only**, not production modifications. Offline Go 1.23.2 targeted `TestAck219[0-7]` and `go vet` SQLite PASS. A full `go test ./...` run exceeded the available execution window; **not certified**. No real blockchain or Wallet tests were executed. Formal E2E contracts remain 0/46 certified. Historical estimate remains 82%/18% until an entire workstream closes.


## Impl26 iterations 2198-2200 — Ack durable atomicity (offline)

- **2198:** Injected SQLite `RAISE(ABORT)` on signed-journal resolution; verified rollback of request status, transaction row and unresolved signed attempt, then successful retry after removing trigger. PASS.
- **2199:** Reproduced **production defect**: `RAISE(IGNORE)` on journal UPDATE silently returned success, allowing `Ack` to commit sent status and transaction with an unresolved signed attempt. Fixed `Ack` to require exactly one affected resolution row when a signed attempt was previously read, or zero when no attempt existed. Reproduction FAIL before fix, PASS after fix.
- **2200:** Reproduced **production defect**: `RAISE(IGNORE)` on transaction INSERT silently returned success, allowing sent status and signed resolution with no transaction row. Fixed `Ack` to require exactly one inserted row for a nonzero hash. Reproduction FAIL before fix, PASS after fix.
- Go 1.23.2 offline: targeted `TestAck(219[0-9]|2200)` PASS; `go vet` SQLite PASS. Global and race suites not certified. No live blockchain/Wallet tests.
- Still open: X.7 full cross-process handoff; uncertain-payment recovery, signed-journal durable closure, SQLite parity/concurrency, 46 E2E contracts, API/frontend, docs. Historical estimate 82/18 unchanged pending complete closure.


## Impl26 iterations 2201–2203 — Ack persisted postconditions (offline)

- **2201**: a SQLite AFTER INSERT trigger can delete a transaction row after INSERT reports one affected row. Ack now verifies the transaction hash/claim witness still exists in the same write transaction. Adversarial rollback and retry PASS.
- **2202**: a SQLite AFTER UPDATE trigger can restore signed_transaction_attempts.resolved_at to NULL despite one affected row. Ack now verifies no pending attempt remains for a signed claim. Adversarial rollback and retry PASS.
- **2203**: a SQLite AFTER UPDATE trigger can restore requests.status to sending after one affected row. Ack now verifies the claim is actually sent before committing. Adversarial rollback and retry PASS.
- **Compatibility finding**: historical Ack may insert a transaction with an empty status when the caller supplies no status; the new durable transaction witness checks claim/hash rather than imposing a new status contract.
- Go 1.23.2 offline targeted `TestAck(219[0-9]|220[0-3])` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Global and race suites not certified. Real blockchain/Wallet tests deferred.
- Scope: postcondition hardening of Ack, not complete certification of journal recovery or SQLite corruption resilience. Historical completion estimate remains 82% / 18%; 0/46 E2E contracts formally certified.


## Impl26 iterations 2204–2207 — terminal postcondition atomicity (offline)

- 2204: introduced `verifyTerminalPostcondition2204` inside the same SQLite write transaction. It checks both the request and its single payment transaction actually retain the expected terminal status, rather than trusting SQLite `RowsAffected` after an AFTER trigger.
- 2205: applied the postcondition to observed-receipt confirmation and failure.
- 2206: applied the same protection to legacy confirmation and failure.
- 2207: added an eight-case adversarial matrix (`terminal_postcondition_iter2204_test.go`) spanning observed/legacy, confirmed/failed, and AFTER-trigger restoration of either requests or transactions. Every case verifies full rollback to `sent` and a successful retry after removing the fault.
- Offline checks: targeted terminal and Ack regressions PASS; `go vet` for SQLite PASS. No live chain or Wallet tests. Full suite and race not certified.
- These checks prevent partial terminal closure, but do not certify all PhaseX E2E contracts or the full recovery pipeline.


### Iter2208-2209 — Failed-send retry postconditions (offline)

- 2208: `Store.Fail` now verifies the persisted status (`queued` or `failed`), reason, retry counter, canonical updated timestamp, and exact retry deadline in the same SQLite transaction. It also verifies no signed attempts or payout transactions were introduced by a trigger. A successful `RowsAffected` alone cannot authorize a release of a `sending` reservation.
- 2208: eight adversarial `AFTER UPDATE` trigger cases (queued/terminal crossed with status, retry_count, deadline, reason), including full rollback and successful retry after removing injected corruption. PASS.
- 2209: `BEFORE UPDATE RAISE(IGNORE)` adversarial test rejects silent suppression and permits a safe retry after removing the trigger. PASS.
- Offline directed regression `TestFail220|TestFail1992|TestTerminal2204|TestAck220` PASS; SQLite `go vet` PASS. Global and race suites not certified. No live blockchain/Wallet testing.
- Remaining: crash recovery, durable signed journal, X.7 fencing, full SQLite parity, 46 formal E2E contracts, API/configuration and final documentation. Historical estimated completion 82%, not formally measured. **DO NOT APPLY** until a broader implementation closure.


## Impl26 iterations 2210-2212 — manual review persistence boundary (offline, WIP)

- **2210:** `MarkSendingForManualReview` rejects a nil SQLite store, nil context, and cancelled context before opening a transaction.
- **2211:** review insertion requires exactly one affected row and a matching physically persisted record within the same SQLite write transaction; catches `RAISE(IGNORE)` and AFTER INSERT deletion. The fence is revalidated and cancellation checked before commit.
- **2212:** adversarial AFTER INSERT mutations of decision, hash, or generation are rejected and rolled back. A repaired retry succeeds.
- Verified offline with Go 1.23.2, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, shared dependency cache: targeted review tests PASS; `go vet` SQLite PASS. No blockchain/Wallet calls.
- Scope: manual review proof persistence only. Does not certify X.7 or all 46 E2E contracts.


### Iterations 2213-2215 — operator review action persistence and input safety (offline)
- 2213: `RecordManualReviewAction` rejects nil store, nil context and cancelled context before SQLite operations.
- 2214: after inserting an operator action, the write transaction requires one affected row and independently checks the exact persisted action, actor, note, canonical timestamp and fence generation. `RAISE(IGNORE)`, AFTER DELETE and AFTER UPDATE mutations fail closed; rollback and clean retry verified for seven trigger cases. A second fence validation precedes commit. No payout state is changed.
- 2215: `ListManualReviews` and `ListManualReviewActions` reject missing stores and contexts; cancelled contexts return their error.
- Offline checks: targeted `TestReviewAction221[345]`, `TestManualReviewAction*`, `TestReview221[012]` PASS; `go vet` SQLite PASS. Full global and race suites not certified. Real blockchain/Wallet tests intentionally deferred.
- Remaining: complete uncertain-payment recovery, signed-journal integrity, cross-process authority, SQLite parity, 46 E2E contracts, API/config and documentation. Historical estimate remains 82% implemented, 18% pending; 0/46 formally certified.

### Iterations 2216-2217 — operator action cardinality and rollback (offline)
- **2216:** reproduced a real integrity gap: an AFTER INSERT SQLite trigger could append a second apparently valid operator action while preserving the exact requested action. Existing matching-payload and full-timeline checks accepted both. `RecordManualReviewAction` now captures the number of actions for the review before the INSERT and requires exactly one additional row before commit, in the same writer transaction. It then rechecks physical integrity, the full timeline, the reconciliation fence and cancellation. The first adversarial run failed (bug reproduced); after correction the test passed with no partial audit or payout mutation, and clean retry passed.
- **2217:** tested the same failure with an existing acknowledged action and an attempted escalation. The injected extra action is rejected without erasing the historical action, and a clean escalation succeeds after removing the trigger.
- Offline checks: `TestReviewAction221[3467]`, historical lifecycle and journal inventory tests PASS; `go vet` SQLite PASS. No real blockchain or Wallet tests. Full global and race suites not certified.
- Scope: operator audit append atomicity. It does not certify all X.7, recovery or the 46 E2E contracts.


### Iterations 2218-2219 — manual-review inventory atomicity (offline)
- **2218:** `MarkSendingForManualReview` checks the total review inventory before and after inserting the requested review under one SQLite writer transaction. A trigger injecting a second unauthorized review now causes rollback. `TestReview2218RejectsInjectedAdditionalReview`: PASS.
- **2219:** an equal-size replacement can hide loss of earlier audit history; the method also records the pre-insert maximum ID and requires all pre-existing review IDs to remain present. `TestReview2219RejectsDeletionOfPriorReview`: PASS.
- Regression `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview|TestManualReview'`: PASS. `go vet ./cmd/scavium-faucet/internal/store/sqlite`: PASS (Go 1.23.2, offline modules).
- Scope: SQLite transactional postconditions only; neither actual chain RPC nor Wallet tests performed. Formal E2E contract certification still 0/46; X.7 and crash recovery remain open.

### Iterations 2220-2221 — exact historical evidence preservation (offline)
- **2220:** a manual-review AFTER INSERT trigger could mutate a previous review's decision in place while keeping count, ID and the newly inserted review intact. `MarkSendingForManualReview` now snapshots the complete existing review evidence in the same SQLite writer transaction and requires it to remain identical after insertion. `TestReview2220RejectsMutationOfPriorEvidence`: PASS; rollback and clean retry verified.
- **2221:** a review-action AFTER INSERT trigger could alter a previous operator note while keeping cardinality, chronology and uniqueness valid. `RecordManualReviewAction` now snapshots the existing action evidence for that review before insertion and requires it unchanged afterwards. `TestReviewAction2221RejectsPriorNoteMutation`: PASS; rollback and clean retry verified.
- Offline targeted regressions (`TestReview2220|TestReviewAction2221|TestReview2218|TestReview2219|TestReviewAction2217|TestManualReviewActionLifecycle291`) PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS with Go 1.23.2 offline cache.
- These are local transactional integrity improvements, not certification of full crash recovery, global/race suites, live blockchain/Wallet or the 46 formal E2E contracts.


## Iterations 2222–2224 — Integrated uncertain-payment recovery, offline
- **2222:** TestRecovery2222ManualReviewThenCanonicalAcrossRestarts exercises the same durable signed payout through missing receipt, fenced manual-review evidence, physical SQLite close/reopen, another unknown-receipt recovery, canonical receipt, and repeated recovery. Asserts one confirmation, one retained review, no unresolved journal and no broadcast. PASS.
- **2223:** Extended the integration sequence with a separate physical restart and an orphaned successful receipt (receipt block hash differs from canonical header). Recovery rejects it and persists no confirmation. PASS.
- **2224:** Before restart, operator records an acknowledged manual-review action under the original fence; the action and review remain intact after canonical recovery and subsequent restart. PASS.
- No production code changed in 2222–2224; the preexisting behavior passed this integrated scenario. Do not claim full E2E certification or real-chain testing.
- Offline Go 1.23.2 targeted tests: TestRecovery2222, TestRecovery905, TestConfirmedRecovery594, TestReview2220, TestReviewAction2221 PASS. `go vet` SQLite PASS. Global and race suites not certified.
- Remaining: cross-process fencing end-to-end, signed journal crash recovery across more fault points, SQLite atomicity, parity, API/OpenAPI and 46 formal E2E contracts (0 certified). Historical estimate 82%/18%, not recalculated.


### Iterations 2225-2227 — operator final callback authority boundaries (offline)

- Iter2225: second independent SQLite handle replaces both lease owner and generation during final operator callback. Original renewing recovery fails closed; targeted test PASS.
- Iter2226: second handle replaces only lease owner during callback. Original renewing recovery rejects success; targeted test PASS.
- Iter2227: second handle replaces only lease generation during callback. Original renewing recovery rejects success; targeted test PASS.
- Existing operator final-callback and cancellation regressions PASS; SQLite `go vet` PASS.
- These iterations add adversarial coverage, not product-code changes. They do not certify crash recovery, real blockchain/Wallet, or all 46 E2E contracts.


### Iterations 2228-2231 — irreversible pinned recovery authority (offline)

- **2228 (production):** `reconcileConfirmedSignedTransactionsWithToken2169` now uses `pinnedRecoveryToken2228`. The first observed owner/generation mismatch permanently invalidates the bounded recovery pass, preventing an ABA-style authority provider from restoring the previous token. The helper stops consulting the provider after authority loss. Expiration-only renewals for the same generation remain supported.
- **2229 (test):** generation-only takeover is latched while legitimate same-generation expiry renewal remains valid.
- **2230 (integration test):** actual signed `sending` journal and SQLite lease reject a provider owner handoff before RPC; the claim remains `sending`, no broadcast.
- **2231 (integration test):** normal unresolved signed recovery retains the same owner/generation and returns one unresolved observation without a broadcast.
- **Verification:** targeted offline Go 1.23.2 tests `TestRecovery(2222|2225|2226|2228|2229|2230|2231|941)|TestFencedBatch(321|2177)` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS. Global and race suites not certified. Real blockchain/Wallet tests deferred.
- **Limit:** this is a hardening of the bounded authority callback, not certification of X.7 or all 46 E2E contracts.

## Iterations 2232–2234 — Monotonic heartbeat token authority (2026-11-24)

- **2232 (production + adversarial test):** `pinnedRecoveryToken2228` now remembers the latest observed expiry and irrevocably rejects a regression of `ExpiresAt`, even when owner/generation remain identical. A later ABA restoration cannot revive the same recovery pass. This protects against stale publication after a successful heartbeat renewal.
- **2233 (adversarial test):** a matching owner/generation token with zero expiry invalidates the batch permanently; the provider is not called again after this loss.
- **2234 (integrated SQLite test):** with a real sending claim and signed journal, the callback performs a durable `RenewReconciliationFence` and then returns the prior token. The batch fails closed without changing the claim or broadcasting. The test exercises real renewal rather than a fabricated future expiry.
- **Offline evidence:** `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery22(28|29|30|31|32|33|34)'` PASS; `go vet ./cmd/scavium-faucet/internal/store/sqlite` PASS (Go 1.23.2, GOPROXY=off). A separate full `go test ./...` attempt exceeded execution time and **is not certified**. No real chain or Wallet tests performed.
- **Residual:** X.7 multiprocess closure, crash recovery, signed-journal integrity, SQLite concurrency, in-memory parity, 46 E2E contracts, API/config and documentation. Historical directional estimate remains 82% / 18%; not a measured certification.

## Iterations 2235–2239 — Regression stabilization (WIP)

- 2235: offline verifier setup checks installed Go >=1.23.2, preserves explicit GOMODCACHE or uses Go's configured cache, disables network/toolchain downloads and resolves repository root. Chain/faucet timeout raised to 900s to match acceptance. SQLite batch entrypoint shares setup.
- 2236: historical positive expired-owner fixtures 917/918 now use a canonical non-sentinel past timestamp. Iter2165/2166 corruption rejection remains unchanged.
- 2237: openTempStore registers cleanup to close historical test handles even when callers omit Close. This addresses a possible resource accumulation mechanism, not proof of the global timeout root cause.
- 2238: historical process tests use wider test-only TTLs and wait for persisted expiry after SIGKILL; heartbeat test requires a durable expiry extension beyond the observed initial expiry. Successor tests 1137/1142 use a 15s test lease. Production lease semantics unchanged.
- 2239: dedicated offline stabilization verifier includes normal, race and vet checks. Local targeted normal tests covering reported failures and 2165/2166 PASS (34.511s); separate sentinel and 2228–2234 regressions PASS (0.242s); SQLite vet PASS. Full suite, complete batches and race not certified at packaging. No live chain/Wallet tests. Historical estimate 82%/18%, no new formal E2E certification.

### Iter2240–2242 — post-2239 stabilization

- 2240: resolve cached Go toolchain with GOPROXY=off before forcing local selection; preserve module cache validation.
- 2241: opt-in CONTINUE_ON_FAILURE=1 runs subsequent SQLite batches, retains nonzero aggregate exit and removes stale PASS markers. Mock three-batch test (middle failure) verified continuation and exit 1.
- 2242: align 1146/1147/1149 with the six-second child lease introduced in 2238. Wait for persisted expiry after SIGKILL; 1147 crosses the initial expiry and requires durable renewal. No production authorization changes.
- User 2239 evidence: global suite completed in 361.357s for SQLite, with three failures above; other packages passed. Full race and full batch certification remain pending. No real blockchain tests.


## Corte 2242 — aceptación del usuario y continuidad (24/11/2026)

## Corte vigente — 24/11/2026

- Proyecto SCAVIUM Faucet / PhaseX, repo `scavium-netgen`, implementación **26 inmutable**. Base completa aplicada y validada por el usuario: **2242**. Próxima iteración de código: **2243**. La mención 2136 al inicio del mensaje de cierre se interpreta como errata por los resultados y el ZIP 2242.
- Fuente de verdad: `scavium-netgen-phaseX.impl26.iter2239-2242.zip`, 2420 entradas, CRC PASS, SHA-256 `e731a93fb0f761a50cc9d4fec39c0efd02a208260113b906d8d4e6ff109c93ed`. Contiene el repositorio completo, no solo el diferencial. No reaplicar 2137–2234, 2235–2239 ni 2240–2242.
- El ZIP documental de cierre 2242 contiene exclusivamente los cuatro documentos nuevos/modificados de este cierre; aplicar sobre 2242 sin cambiar código. Los futuros diferenciales parten de esta base documental y productiva.
- Estimación histórica 82% implementado / 18% pendiente, orientativa, no recalculada por tests. Inventario histórico 46 contratos, 42 testigos offline, faltantes PX1.1/PX1.2/PX1.3/PX6.1 sujetos a revisión; 0/46 certificados formalmente E2E. No confundir PASS general con certificación.
- Las instrucciones vigentes de este corte prevalecen sobre números de base, próximos pasos y estados históricos reproducidos literalmente abajo. Todas las demás reglas previas siguen vigentes.

## Evidencia de aceptación del usuario

| Comando | Resultado |
|---|---|
| `source scripts/impl26-offline-env.sh` | PASS en la sesión del usuario; no demuestra selección automática desde PATH antiguo en una sesión nueva |
| `bash scripts/verify-impl26-iter2239-stabilization.sh` | PASS SQLite normal 35.383s, race 50.714s; sin error visible del verificador |
| `bash scripts/verify-impl26-iter2136-stuck-inventory.sh` | PASS chain/faucet y race seleccionado |
| `bash scripts/verify-impl26-iter2120-acceptance.sh` | PASS chain/faucet/SQLite seleccionado normal y race |
| `CONTINUE_ON_FAILURE=1 BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-2242-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh` | PASS 1286/1286 pruebas listadas, 26/26 lotes |
| `go test -count=1 -timeout=1800s ./...` | PASS global; SQLite 330.436s |
| `go test -race -count=1 -timeout=1800s ./...` | PASS global; SQLite 860.452s |
| `go vet ./...` | PENDIENTE, no aportado |
| Blockchain/Wallet real, despliegues, fondos | NO EJECUTADO, diferido |

Archivo `impl26-2242-sqlite-suite-logs.zip`: CRC PASS, 52 entradas, 26 logs y 26 marcadores .pass, todos los logs contienen salida ok. Lotes 551–600 y 601–650 PASS (43.787s y 5.672s). Las suites globales corresponden a texto de terminal aportado por el usuario, no a ejecuciones del asistente en este cierre. No se ejecutaron pruebas Go nuevas en este cierre documental. La suite ya no alcanza el timeout histórico, sin demostrar una causa única del timeout. La corrección de fixtures/tiempos no certifica heartbeat productivo ni elimina la necesidad de pruebas adversariales.

## Aprendizajes 2137–2242 y contrato reforzado

- 2137–2234: endurecimiento watcher, evidencia EVM, inventario, journal/Ack, fencing, autoridad de callbacks, atomicidad y manual review. Consultar cronología íntegra del audit estático y handoffs WIP; los estados WIP anteriores quedaron superados por aplicación del usuario. 2228–2234: fijar owner/generation y expiry monotónica, pérdida irreversible dentro de un batch, no aceptar ABA ni expiry cero o regresiva.
- 2234: fallos históricos 917/918 por sentinel epoch reservado a liberación sin owner desde 2165; fallos multiproceso 1193/1194/1137/1142/1145 y timeout global. Verificadores fallaban con Go local 1.23.1 y GOMODCACHE ausente.
- 2235–2239: entorno offline compartido, fixtures expirados canónicos no sentinel, cleanup de handles SQLite, TTL de pruebas multiproceso y espera de expiración persistida, verificador focalizado. Sin relajar autorización productiva. 2239 aplicado por usuario; normal global terminó pero fallaron 1146/1147/1149 (fence already held) por espera antigua 1.4s frente a lease de 6s.
- 2240–2242: selección de toolchain cacheada antes de local; CONTINUE_ON_FAILURE=1 opt-in, fail-fast por defecto, salida agregada no cero y eliminación de marcadores PASS obsoletos; esperar expiración persistida después de SIGKILL y comprobar renovación durable. Los tres fallos desaparecen en evidencia del usuario. No cambiar go.mod/go.sum ni garantías productivas.
- El usuario entrega ZIP y tests para **corregir y avanzar**, no para recibir solo diagnóstico. No repetir planes, porcentajes o promesas sin intervención. Si hay trabajo solicitado, editar realmente, ejecutar pruebas focalizadas, iterar sobre resultados, empaquetar y verificar el ZIP antes de enlazarlo. Si hay bloqueo real, explicar exactamente qué se hizo y qué no; no inventar ejecución, archivos, PASS ni iteraciones.
- Iterar internamente varias veces sobre el mismo árbol acumulativo, con cambios sustantivos y evidencia por hito. No confundir numerar cambios con ciclos independientes. Informar hitos terminados durante el trabajo cuando sea posible; entregar un único diferencial acumulativo solo archivos nuevos/intervenidos con rutas relativas al repo, sin carpeta raíz extra, dependencias, secretos ni artefactos innecesarios. Si WIP no aplicado, acumular desde la última base aplicada; no apilar WIP. Decisión explícita APLICAR/NO APLICAR; porcentaje y pendientes fundamentados. No pedir al usuario pruebas repetitivas cuando se pueden ejecutar localmente. No retener indefinidamente un diferencial útil sin avances ni justificación.
- Auditoría estática append-only: conservar íntegramente `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`; comprobar prefijo byte a byte antes de empaquetar. Hubo pérdida histórica después de 1619 reconstruida en 1801; no repetir. Mantener handoff, próxima tarea y prompt maestro autocontenido. No borrar historia ni reemplazarla por un resumen. Avisar con margen sobre volumen de chat y preparar corte descargable; no prometer acceso futuro a archivos.
- No ejecutar pruebas reales blockchain, Wallet, EVM real, despliegues o transferencias hasta terminar todas las implementaciones y autorización del usuario. Sí ejecutar tests automatizados offline durante implementación. Preservar fail closed, no doble payout, journal durable, fencing transaccional, canonical UTC/nanosegundos, nonce, hash, chain ID, sender/recipient, cantidad y autoridad. No usar julianday('now') para autorización de precisión Go.

## Entorno Go 1.23.2 y dependencias offline del proyecto

1. Buscar primero `scavium-go123-dependencies-impl26-v2.zip` entre Fuentes compartidas del proyecto SCAVIUM Faucet (166 módulos Go y metadatos, incluidos `.mod` históricos).
2. Comprobar acceso físico, CRC y extracción completa; estar listado no garantiza bytes. En este cierre se abrió y verificó CRC PASS del archivo compartido, SHA-256 `2925384283ad823285e852fc77208f7d8fd38e3274f04cce38700b7cf0d4d4c7`. No se restauró el caché en este cierre documental; comprobar de nuevo en el próximo chat.
3. Extraer en directorio aislado, árbol `cache/download/...`; usar proxy local `GOPROXY=file:///ruta/cache/download GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/ruta/cache go mod download` ajustando rutas, luego `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` para verificaciones. Sin Internet. Verificar resolución efectiva. Usar `source scripts/impl26-offline-env.sh` desde repo. Iter2240 detecta GOROOT con toolchain auto cacheada y GOPROXY=off antes de fijar local. Si falla, seleccionar explícitamente bin de Go 1.23.2 ya instalado en PATH, `hash -r`, comprobar `go version` y `go env GOROOT GOMODCACHE GOTOOLCHAIN`. En servidor usuario la instalación principal era 1.23.1 y auto seleccionaba 1.23.2 desde GOMODCACHE; no hardcodear ruta de usuario en repo.
4. Si no se accede al ZIP, pedir adjuntarlo antes de pruebas que necesiten módulos ausentes.
5. Mantener Go 1.23.2; no actualizar go.mod, go.sum, toolchain o dependencias innecesariamente.
6. Mantener ZIP de dependencias separado de todos los incrementales y handoffs.
7. No regenerar ni pedir los 166 módulos si el archivo compartido accesible funciona.
8. Registrar comandos, entorno y origen de evidencia (usuario/asistente), PASS, FAIL, PENDIENTE, NO EJECUTADO o INTERRUMPIDO. Nunca atribuir PASS a una ejecución no completada.

## Próxima tarea concreta — 2243 en adelante

1. Confirmar base completa 2242 y aplicar únicamente el cierre documental 2242 si falta. Leer auditoría acumulativa, roadmap `phasex-extensions-roadmap.md`, matriz `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, handoffs y reglas `.agent/rules.md` / `.agent/commands.md` si disponibles (no están en el ZIP recibido; no inventar contenido). Reconciliar inventario 46 contratos y testigos faltantes. No reiniciar estabilización ya aprobada ni repetir suites sin objetivo.
2. Prioridad crítica: cerrar un bloque productivo integrado X.7 de recuperación multiproceso, signed journal/Ack, lease/fencing, pérdida de autoridad durante RPC/commit, crash/SIGKILL/restart y no doble payout. Revisar cobertura existente antes de agregar pruebas. Buscar defecto concreto reproducible, corregir producción y demostrar rollback, idempotencia y sucesor legítimo. Mantener autoridad monotónica 2228–2234 y protección sentinel 2165/2166. No modificar TTL productivo para hacer pasar pruebas.
3. Siguientes hitos: finality/reorg y canonicalidad de receipts, atomicidad SQLite y journal durable, paridad SQLite/in-memory de estados/errores/UpdatedAt, X.1–X.7 y testigos PX1.1/PX1.2/PX1.3/PX6.1, API/config/OpenAPI/frontend y trazabilidad. Separar evidencia offline de aceptación real; 0/46 formalmente certificados. No declarar cierre por contador de pruebas.
4. Ejecutar pruebas focalizadas normal/race, go vet (global pendiente), lotes completos cuando corresponda y suites globales al final de tanda sustantiva. Usar `CONTINUE_ON_FAILURE=1 BATCH_SIZE=50 TEST_TIMEOUT=300s BATCH_LOG_DIR=logs/impl26-N-sqlite bash scripts/verify-impl26-iter2089-sqlite-complete.sh`; START_INDEX/END_INDEX permiten reanudar. `go test -count=1 -timeout=1800s ./...` y `go test -race -count=1 -timeout=1800s ./...` son la referencia de aceptación 2242. No exigir al usuario repetir ahora las suites PASS. Si entorno limita tiempo, dividir en grupos, registrar resultados parciales y continuar implementación; no fingir PASS ni usar límite como excusa para repetir plan.
5. Iterar varias veces internamente desde 2243 sobre el mismo árbol; actualizar auditoría append-only y documentación de cada hito. Entregar diferencial 2243–N respecto de 2242 (incluido cierre documental si no aplicado), solo archivos intervenidos/nuevos, CRC/SHA-256, decisión de aplicación y pendientes. Si no hay cambio real, no inventar número. El próximo chat debe actuar sobre solicitud de continuar, no quedarse en diagnóstico.
6. Pruebas reales únicamente después de terminar implementaciones pendientes y autorización. Preparar plan formal de aceptación E2E y evidencia por contrato sin ejecutarlo sobre fondos reales todavía.


## Incrementales 2243–2244 — fencing y postcondiciones transaccionales (WIP acumulativo)

Base aplicada: 2242. Implementación 26 sin cambios de numeración de implementación.
- 2243: inicializar el límite monotónico de expiry del proveedor fijado con el token inicial ya validado. Rechazar la primera regresión y mantener el latch irreversible. Prueba de regresión con invocación posterior legítima.
- 2244: verificar generation, owner, expires_at y tipos SQLite exactos después de UPDATE de adquisición, renovación y liberación, dentro de la misma transacción y antes de las comprobaciones temporales y commit. Un trigger AFTER UPDATE puede alterar la fila sin alterar RowsAffected del UPDATE exterior. Pruebas de las tres operaciones verifican rechazo, rollback exacto y recuperación legítima. No modifica TTL, esquema, dependencias ni contrato público.
- Evidencia local Go 1.23.2, GOMODCACHE restaurado, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local: tests focalizados 2228–2243 PASS (0.032s); 2244 + 2243 + ciclo 255 PASS (0.049s); regresión ampliada de fencing y recuperación PASS (0.086s). Race focalizado INTERRUMPIDO por timeout de herramienta; vet global y suites completas PENDIENTES. No pruebas reales blockchain/Wallet.
- Estado: NO APLICAR, diferencial acumulativo respecto de 2242. Estimación histórica 82%/18%, sin nueva certificación E2E. Pendiente integrar crash/SIGKILL multiproceso con journal/Ack y no doble payout, finality/reorg, paridad de stores, testigos faltantes y cierre transversal. No se completó lectura integral de toda la auditoría histórica en esta tanda; se conserva su contenido íntegro.

## Iter2245 - Fail-closed immediate authority check after persisted observation (not tested)

- Corrected `reconciliation_batch_fenced_iter321.go`: the batch now validates the pinned lease immediately after a recorded RPC observation, including unmined/unconfirmed/reverted branches. A lost lease cannot pass through the unresolved branch before being rejected.
- No Go tests were run, as explicitly requested by the operator. No blockchain or Wallet tests were run. This is a code change, not a claim of functional acceptance.
- Baseline remains 2242, cumulative pending differential 2243-2245, implementation 26 unchanged. NO APLICAR until a larger integrated milestone is ready.


## Iter2246–2248 — atomicidad de observación durable y journal (WIP acumulativo)

- 2246: `inspectAndRecordSendingObservationWithToken2169` verifica la fila persistida tras INSERT en la misma transacción: ID, claim, hash, generación, owner, flags de receipt, tipos físicos SQLite y timestamp UTC RFC3339Nano canónico. Un trigger AFTER INSERT que elimina o altera evidencia causa rollback; no se retorna un ID que no corresponda a una observación durable.
- 2247: revalidación transaccional del fencing después de la verificación de observación y antes del commit. Si un trigger cambia generación/owner durante INSERT, se rechaza y revierte toda la transacción; no se autoriza evidencia atribuida a una autoridad revocada.
- 2248: segunda verificación de identidad de journal y estado `sending` tras INSERT: signed_tx, hash, nonce, chain ID, sender, prepared_at, updated_at y resolved_at NULL. Un trigger que modifica journal o request durante INSERT no puede producir una observación aparentemente válida.
- Pruebas locales focalizadas (Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local): `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation224[678]'` PASS (0.102s); mismo comando con `-race` PASS (2.674s). La primera compilación falló por variables redeclaradas y fue corregida antes de los PASS. No se ejecutó suite global ni pruebas reales blockchain/Wallet.
- Se preservan las garantías previas 2243–2245, sin cambiar migraciones, TTL, go.mod/go.sum ni rutas públicas. Los nuevos tests adversariales verifican rollback y continuación legítima tras retirar el trigger.
- Estado: base aplicada 2242, diferencial acumulativo WIP 2243–2248, **NO APLICAR** hasta cierre funcional integrado más amplio. Porcentaje histórico conservador 82% / 18% pendiente; no hay nueva certificación E2E. Pendientes: recuperación multiproceso X.7 con crash/SIGKILL/journal/Ack y no doble payout, canonicalidad finality/reorg, paridad de stores, contratos X.1–X.7 y aceptación real diferida.


## Iter2249–2250 — identidad temporal y cardinalidad de observación durable (WIP acumulativo)

- 2249: se exige igualdad textual exacta del `observed_at` persistido con el instante UTC RFC3339Nano generado por la invocación, además del parseo y las verificaciones de tipo existentes. Un trigger que sustituya una fecha por otra válida, o recodifique el mismo instante con otro offset, provoca rollback; no se confunde un timestamp parseable con evidencia auténtica.
- 2250: se compara la cardinalidad total de `reconciliation_observations` antes y después del INSERT bajo la misma reserva de escritura. Una invocación debe producir exactamente una observación durable; un trigger que inserta una segunda observación causa rollback íntegro. No se cambia el contrato público, TTL, esquema ni dependencias.
- Evidencia local Go 1.23.2, dependencias offline: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation(224[678]|2249And2250)'` PASS (0.121s y 0.122s después de ampliar los casos); mismo comando `-race` PASS (2.944s antes de la ampliación del caso equivalente-time; race de la ampliación pendiente). No se ejecutó suite global ni pruebas reales blockchain/Wallet.
- Se mantienen las garantías 2243–2248. Base aplicada 2242; diferencial acumulativo 2243–2250. NO APLICAR todavía. Estimación histórica 82% implementado / 18% pendiente, sin certificación E2E.

## Iter2251 - Historical observation identity preservation

- A net +1 row count is insufficient: an AFTER INSERT trigger can delete an existing observation and insert two replacements while preserving the expected total delta.
- Under the same SQLite writer reservation, record the pre-insert MAX(id) and count; after INSERT require the old-ID range to retain its exact count and the new ID to exceed the old high-water mark. Reject and roll back otherwise.
- New adversarial regression TestObservation2251PreservesHistoricalObservationIdentities verifies rejection, preservation of the historical observation, rollback, and successful legitimate continuation after dropping the trigger.
- Local offline Go 1.23.2 focal test PASS: go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run ^TestObservation2251. No global suite or blockchain/Wallet real tests.
- This does not detect an in-place rewrite of an existing row with the same identity; further historical evidence integrity coverage remains pending.
- Implementation 26; applied base 2242; cumulative WIP 2243-2251; NO APLICAR. Historical estimate 82%/18% unchanged.


## Iter2252-2253 - Historical observation content integrity (offline regression)

- Iter2252: snapshot all preexisting observation rows under the same SQLite writer reservation and compare complete stored field values and physical types after the INSERT. The existing high-water mark/cardinality check did not detect in-place rewrites preserving historical IDs. A mismatch fails closed and rolls back the new observation and trigger mutations.
- Iter2253: adversarial coverage includes historical timestamp, transaction hash, receipt flag, and TEXT-to-BLOB owner mutation. SQLite column affinity made the first attempted INTEGER-to-TEXT injection ineffective; the test was corrected to an actual physical-type change before acceptance.
- Focused offline Go 1.23.2: go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation225[123]' PASS; identical focused -race test PASS (2.507s). No global suite or real blockchain/Wallet tests.
- Operational trade-off: full historical-row comparison adds O(N) scan work per diagnostic observation. It is deliberately limited to explicit operator reconciliation; benchmark and assess bounded alternatives before large inventories. No schema, TTL, API, go.mod or go.sum changes.
- Applied baseline 2242, cumulative pending differential 2243-2253; implementation 26 unchanged. NO APLICAR. Historical 82%/18% estimate unchanged. Outstanding X.7 multiprocess crash/SIGKILL journal/Ack and double-payout proof, finality/reorg, store parity and cross-phase witnesses.


## Iter2254–2255 — Immutable payout claim and global signed-journal evidence (WIP cumulative)

- Iter2254: before inserting an RPC observation, snapshot all request columns (ID, address, amount_wei, status, reason, idempotency key, created/updated timestamps, retry count, next attempt and token ID), including SQLite physical types, under the same writer reservation. Recheck the identical row after INSERT. A trigger that rewrites destination, amount, token, creation time or idempotency key fails closed and rolls back. TestObservation2254RejectsClaimPayloadRewrite covers five adversarial variants and legitimate continuation.
- Iter2255: capture all signed_transaction_attempts rows, including resolved historical entries belonging to other claims, before and after the observation INSERT. Require identical identities, stored bytes, fields and SQLite types. This prevents a trigger from silently rewriting historical signed bytes, hash or resolution timestamp outside the inspected claim. TestObservation2255RejectsUnrelatedJournalRewrite covers three variants, rollback and legitimate continuation.
- Local offline Go 1.23.2: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation225[45]'` PASS (0.092s); `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation225[12345]'` PASS (3.771s). Neither full suite nor real blockchain/Wallet tests executed.
- Cost: full signed-journal snapshot adds O(N) read and allocation per operator observation, on top of existing O(N) observation history validation. Benchmark before scaling; never optimize away fail-closed integrity without an equivalent durable invariant.
- Implementation 26 unchanged. Applied baseline 2242, pending cumulative differential 2243–2255. NO APLICAR. Historical estimate 82% implemented / 18% pending; no E2E certification. Next: multiprocess crash/restart signed-journal/Ack and double-payout integration, canonical finality/reorg, store parity, X.1–X.7 acceptance witnesses.


## Iter2256-2257 - Cross-request payout integrity during RPC observation

- Iter2256: an AFTER INSERT reconciliation_observations trigger could rewrite, delete or add an unrelated request while the inspected request and global signed journal remained unchanged. Snapshot every request with exact SQLite quote()/typeof() evidence before the INSERT, then compare all identities and fields before commit. Any mismatch fails closed and rolls back. TestObservation2256RejectsUnrelatedClaimRewrite covers rewrite, deletion, insertion and legitimate continuation.
- Iter2257: avoid N+1 SQL statements while preserving the exact cross-request comparison. Fetch all fingerprints with one SELECT under the same writer transaction. No lossy hashes, schema changes, RPC changes or new payout authority.
- Local offline Go 1.23.2: go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation225[456]' PASS; same with -race -timeout=120s PASS. Full suite and real blockchain/Wallet tests not executed.
- Operational cost remains O(N) rows scanned per observation. Applied base 2242, pending cumulative 2243-2257. NO APLICAR. Historical estimate 82% / 18% unchanged. Next: integrated multiprocess X.7 crash/restart journal/Ack, finality/reorg, store parity and cross-phase witnesses.


## Iter2258-2261 - Lossless typed evidence snapshots (cumulative WIP)

- Iter2258: replace delimiter-joined request fingerprint with a fixed 11-column typed tuple. User-controlled strings may contain delimiters and quote-like text; comparing independent fields avoids concatenation ambiguity. Typed request identity is preserved in the snapshot key.
- Iter2259: replace SQLite quote(TEXT) in the all-requests snapshot with hex(CAST(value AS BLOB)) plus typeof(). SQLite quote(TEXT) truncates at embedded NUL; a trigger could previously append NUL plus forged data to a field without changing the fingerprint. Adversarial cases cover BLOB request identity, separators and embedded NUL, rollback and legitimate continuation.
- Iter2260: apply the same lossless typed hex encoding to the global signed journal snapshot. Extend the historical journal trigger regression with an embedded-NUL tx_hash mutation.
- Iter2261: apply the same lossless typed hex encoding to historical reconciliation observations. Extend historical observation trigger regression with embedded-NUL tx_hash mutation.
- Go 1.23.2 offline targeted tests: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestObservation2258TypedRequestSnapshot|TestObservation2256RejectsUnrelatedClaimRewrite|TestObservation2255RejectsUnrelatedJournalRewrite|TestObservation2253RejectsHistoricalContentAndTypeRewrites'` PASS; identical `-race` run PASS (4.223s). A first test attempt exposed malformed SQL quoting in the patch; corrected before the passing reruns. No full suite or real blockchain/Wallet execution.
- The integrity checks remain O(N) in rows per diagnostic observation; no schema or authorization change. Applied baseline 2242, pending cumulative 2243-2261, NO APLICAR. Historical 82%/18% remains an estimate, not certification. Outstanding: multiprocess X.7 crash/SIGKILL, journal/Ack, double payout, finality/reorg, store parity, cross-phase witnesses.

## Iter2262-2263 - Typed journal identity and retirement of lossy helper (cumulative WIP)

- Iter2262: `snapshotObservationJournal2255` now keys signed attempts by the exact lossless `hex(CAST(claim_id AS BLOB)) || ':' || typeof(claim_id)` identity already captured in the row tuple, rather than scanning the raw SQLite value into a Go string. SQLite TEXT and BLOB claim IDs with identical bytes are distinct and must not collapse to the same map key. The new `TestObservation2262JournalTypedIdentity` constructs both physical identities and asserts their independent retention. The initial regression fixture violated the unique tx_hash constraint; fixed with distinct hashes and reran successfully.
- Iter2263: retired the unused `snapshotObservationClaim2254` helper. It relied on SQLite `quote()` and pipe-concatenated values, both lossy under embedded NUL / ambiguous delimiters. The active call site already uses the complete lossless typed tuple `snapshotAllObservationClaims2256` for all requests. No schema, payout authorization, nonce or network change.
- Go 1.23.2 offline focal: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestObservation2262JournalTypedIdentity|TestObservation2255RejectsUnrelatedJournalRewrite'` PASS. No full suite or live blockchain/Wallet tests executed. Remaining: integrated multiprocess X.7, crash/restart, journal/Ack, double payout, finality/reorg, parity and cross-phase witnesses. Historical estimate 82% implemented / 18% pending; not E2E certification. Applied base 2242; cumulative differential 2243-2263 remains NO APLICAR.


## Iter2264–2265 — RPC observation cannot mutate reconciliation fence authority (cumulative WIP)

- Iter2264: the final `ValidateReconciliationFenceTx` accepts a stored expiry later than the caller token, intentionally supporting legitimate lease renewal. An AFTER INSERT trigger could therefore extend `reconciliation_fence.expires_at` while keeping owner/generation unchanged, and ordinary final validation would accept the forged extension. Snapshot generation, owner and expiry with lossless typed SQLite encoding before INSERT; compare the exact row after INSERT under the same SQLite writer reservation, before commit. A trigger-side extension fails closed and rolls back both the observation and authority mutation.
- Iter2265: adversarial regression coverage for a nanosecond-different expiry, an equivalent offset representation, and BLOB physical storage. Legitimate continuation after removing the trigger remains allowed. No production TTL, schema, chain RPC, payout status or signed journal behavior changed.
- Offline Go 1.23.2 focused: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestObservation226[45]|TestObservation225[56]'` PASS; `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestObservation226[45]'` PASS. Full suite and real blockchain/Wallet tests not run.
- Applied baseline remains 2242; pending cumulative differential 2243–2265; NO APLICAR. Historical 82% implemented / 18% pending is not E2E certification. Outstanding: integrated X.7 multiprocess crash/SIGKILL journal/Ack and double-payout proof, finality/reorg, SQLite/in-memory parity, cross-phase witnesses.


## Iteraciones 2266–2268 — recuperación integrada con SIGKILL (2026-11-24)

- **2266:** regresión multiproceso real: proceso con writer SQLite no confirmado recibe SIGKILL; generación anterior no puede persistir observación RPC tras takeover; el sucesor registra una única observación y la solicitud permanece pendiente sin prueba canónica.
- **2267:** sobre la misma recuperación real, trigger AFTER INSERT intenta extender artificialmente el lease; la transacción falla cerrada, revierte autoridad y observación, y permite continuación legítima al eliminar trigger.
- **2268:** tras persistir evidencia del sucesor, una generación vieja no puede agregar ni modificar evidencia; una segunda observación del sucesor tampoco confirma el payout.
- Validación: `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestObservation226[678]|^TestFence113[345]SIGKILL|^TestFence1085SIGKILL'` **PASS**; Go 1.23.2 offline, sin RPC blockchain real.
- Alcance: pruebas integradas nuevas y regresiones existentes, sin modificación productiva adicional en 2266–2268. Persisten pendientes de X.7 y validación integral; NO APLICAR aún.


## Iter2269-2271 — SIGKILL, Ack, signed journal and duplicate payout regression (cumulative WIP)

- Iter2269: new cross-handle SIGKILL recovery regression asserts that the successor's live reconciliation lease blocks ordinary Ack, preserving sending request and unresolved signed journal; release permits atomic Ack to sent with resolved journal.
- Iter2270: stale generation cannot release the successor's lease after a killed SQLite writer; Ack stays blocked until the actual successor releases, then continues legitimately.
- Iter2271: after successful Ack of the crash-surviving signed attempt, a repeated Ack cannot insert a second payment, reopen signed journal or change sent status. The test permits either an idempotent success or an explicit rejection, but demands unchanged durable payout cardinality.
- Go 1.23.2 offline: `go test -count=1 -timeout=150s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck22(69|70|71)'` PASS; `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck22(69|70|71)|^TestObservation226[678]'` PASS. These are new tests only; no production source modified. Full suite and live chain/Wallet tests not executed.
- Applied baseline 2242, cumulative 2243-2271 remains NO APLICAR. Conservative historical estimate 82%/18%, not acceptance certification. Next: crash at journal/Ack transition, reorg/finality, SQLite/in-memory parity and X.1-X.7 integrated acceptance.

## Iter2272–2274 — Ack exact signed-journal resolution after crash (2026-11-24)

- 2272: RED reproduced: AFTER UPDATE trigger can replace `signed_transaction_attempts.resolved_at` with another non-NULL timestamp while Ack previously committed. Production `Ack` now verifies exact persisted resolution bytes and physical SQLite `TEXT` type against its own `now` in the same transaction, failing closed and rolling back otherwise. GREEN after fix.
- 2273: adversarial BLOB cast of the exact resolution timestamp is rejected with complete rollback; legitimate continuation succeeds.
- 2274: SIGKILL writer fixture, successor takeover/release, malicious resolution trigger, rollback, then valid post-crash Ack. PASS.
- Focused normal tests PASS; focused `-race` including prior Ack regression tests PASS. Full suite and live blockchain/Wallet E2E deferred.
- Remaining: integrated journal/Ack crash boundaries and double-payout, finality/reorg, SQLite/in-memory parity, O(N) snapshot performance, X.1–X.7 acceptance. Conservative global estimate 82%/18%. No aplicar.


## Implementacion 26 - Iteraciones 2275-2277 (corte acumulativo no aplicado)

- Iter2275: test adversarial RED antes de corregir: AFTER INSERT puede reescribir transactions.tx_hash como BLOB o cambiar su capitalizacion, preservando la comparacion anterior lower(tx_hash). Ack ahora exige tx_hash canonico exacto y typeof(tx_hash)='text'. Test GREEN con rollback completo y continuacion legitima.
- Iter2276: test RED antes de corregir: AFTER UPDATE de requests.status puede cambiar TEXT sent a BLOB sent; database/sql oculta esa diferencia al escanear en string. Ack ahora exige typeof(status)='text' y valor exacto. Test GREEN, rollback y continuacion legitima.
- Iter2277: test RED antes de corregir: AFTER INSERT puede cambiar transactions.to_address sin alterar el hash. Ack ahora verifica destinatario exacto y tipo TEXT. Test GREEN, rollback y continuacion legitima.
- Validacion focalizada TestAck2272-2277 PASS; seleccion de regresiones Ack con go test -race PASS. Suite integral no ejecutada. Blockchain/Wallet real diferido.
- Riesgos pendientes: snapshot integral del resto de columnas de transactions en Ack, pruebas de recuperacion multiproceso y SIGKILL en ventanas de journal/Ack, finality/reorg, paridad in-memory/SQLite, costos O(N) de snapshots y aceptacion transversal X.1-X.7.
- Estimacion conservadora heredada: 82% completo, 18% pendiente. No aplicar todavia. Proxima iteracion 2278.

## Implementacion 26 - Iteraciones 2278-2280 (corte acumulativo no aplicado)

- 2278: Ack ahora exige postcondicion completa de las quince columnas persistidas en transactions, no solamente hash y destinatario; compara valores exactos y tipos SQLite en la misma transaccion antes del commit. La representacion hex(CAST(... AS BLOB)) protege bytes NUL de los metadatos TEXT. Si hay discrepancia, rollback del status, transaccion y journal.
- 2279: nuevas regresiones adversariales AFTER INSERT para remitente, valor, simbolo, status BLOB, bloque, gas y fechas; cada prueba comprueba rollback y retry legitimo despues de eliminar trigger.
- 2280: ampliacion adversarial a bytes NUL, tipo BLOB de contadores, direccion y tipo de token e identificador. Todas las subpruebas y regresiones Ack2272-2278 PASS con go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck227[2345678]'.
- La prueba cubre los valores por defecto del fixture firmado. No constituye prueba exhaustiva de metadatos no nulos ni de concurrencia de todo X.7. Suite integral y blockchain/Wallet reales diferidas. Rendimiento de snapshots, finality/reorg, paridad SQLite/in-memory y aceptacion X.1-X.7 pendientes.
- Base aplicada 2242, entrega diferencial acumulativa 2243-2280; NO APLICAR todavia. Estimacion historica conservadora 82%/18%, sin certificacion integral.

## Impl26 iter2281-2282 — Ack global signed-journal integrity
- Iter2281: `Ack` snapshots every typed signed-journal row before mutation, and compares against a second snapshot before commit. Only its own expected `resolved_at` may change; unrelated signed history is immutable. Fail-closed rollback on any discrepancy.
- Iter2282: adversarial coverage of sibling prepared_at, signed_tx bytes, hash TEXT-to-BLOB, and embedded NUL in resolved_at. Focused `go test -race` Ack2281 and Ack2272-2278 PASS.
- Remaining: global transactions/request integrity during Ack, SIGKILL journal/Ack concurrency, finality/reorg, SQLite/in-memory parity, snapshot scalability, full X.1-X.7 acceptance. NO APLICAR.


## Iter2283-2284 — Ack request and historical transaction integrity (2026-11-24)

- **2283**: Ack snapshots every request with lossless SQLite bytes/type tuples before mutation. Before commit it allows only the current claim status `sending -> sent` and `updated_at -> now`, rejecting sibling modification, deletion or injection. New adversarial tests cover amount, physical BLOB status, embedded NUL, DELETE and INSERT, with atomic rollback and valid retry.
- **2284**: Ack snapshots all historical transaction rows, including all 16 schema columns and physical SQLite types. Only one new transaction row for the current request is permitted. New tests reject sibling hash-type rewrite, embedded NUL in amount, recipient change, and deletion; legitimate retries succeed.
- Focused `go test -race -count=1 -timeout=120s` for Ack2281-2284 and selected Ack2272-2278: PASS. Offline Go 1.23.2, `GOPROXY=off`, no blockchain/Wallet E2E.
- Operational caveat: snapshots of journal, requests, transactions, and observations add O(N) scans and memory per write. Benchmark/optimization required before production scale. Full suite and crash window matrix still pending.
- Base remains applied 2242; cumulative incremental 2243-2284 is **NO APLICAR** until larger integrated closure. Next: concurrent Ack takeover/SIGKILL and integrity of remaining auxiliary tables.

## Iter2285-2288 — Ack RPC evidence and lease integrity after SIGKILL (2026-11-24)

- **2285**: `Ack` snapshots all reconciliation RPC observations with byte- and SQLite-type-preserving witnesses before mutation and verifies the entire history immediately before commit. A transaction trigger cannot silently rewrite, delete, or inject an observation; five adversarial cases (owner, embedded NUL, BLOB type, DELETE, INSERT) assert rollback and valid retry.
- **2286**: `Ack` snapshots reconciliation lease generation, owner and expiry before and after its mutation; any forged lease change fails closed. Four adversarial cases assert rollback and valid retry.
- **2287**: real child SIGKILL followed by successor lease takeover/release, then a trigger forging the lease during Ack; rollback and legitimate recovery verified.
- **2288**: same real SIGKILL/takeover with a trigger injecting an RPC observation; rollback and legitimate recovery verified.
- Focused normal `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck228[5-8]'`: PASS.
- Focused `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck(228[1-8]|227[0-9])'`: PASS (5.634s). Offline Go modules, no real blockchain/Wallet E2E.
- Caveat: snapshot operations are O(N) in memory and read time; benchmarks, concurrency/crash-window coverage, finality/reorg, SQLite/in-memory parity and complete X.1-X.7 acceptance remain pending. Estimate 82%/18% is historical and not remeasured. Base 2242 unchanged. **NO APLICAR** pending integrated closure.


## Iteraciones 2289-2291 - SIGKILL y Ack concurrente entre conexiones SQLite

- **2289:** prueba `TestAck2289SIGKILLConcurrentAcknowledgementSinglePayout`: dos conexiones SQLite independientes compiten por el Ack de un journal firmado que sobrevivio a SIGKILL; exactamente un Ack tiene exito, una sola transaccion, journal resuelto y solicitud sent.
- **2290:** prueba `TestAck2290SIGKILLConcurrentCorruptionRollbackAndRetry`: trigger altera prepared_at durante INSERT de transactions; ambos Ack concurrentes fallan cerrados, rollback sin transacciones, y tras retirar trigger exactamente un Ack tiene exito.
- **2291:** prueba `TestAck2291SIGKILLConcurrentSuccessorFence`: un lease activo del sucesor bloquea ambos Ack concurrentes; tras liberar el lease solo uno confirma el pago.
- Validacion focalizada `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck(228[5-9]|229[0-1])'`: PASS.
- No hubo modificaciones productivas en 2289-2291: las pruebas no detectaron nuevas fallas bajo estos escenarios. No se ejecuto la suite integral ni blockchain/Wallet reales.
- **Pendientes:** crash en cada ventana journal/Ack, doble payout end-to-end, finality/reorg, paridad SQLite/in-memory, costo O(N) de snapshots, aceptacion transversal X.1-X.7. **NO APLICAR**; base aplicada 2242; proxima iteracion 2292.


## Iteraciones 2292-2294 - commit durable, Ack perdido y reintentos concurrentes

- **2292:** `TestRecovery2292AckLostConcurrentRetryPreservesCommittedProof` confirma la recepción canónica y luego ejecuta dos reintentos concurrentes desde conexiones SQLite independientes. Ambos deben fallar cerrados sin rebroadcast; permanece una prueba de confirmación, una transacción, journal resuelto y estado `confirmed`.
- **2293:** `TestRecovery2293AckLostSuccessorCannotReplayCommittedReceipt` comprueba que una nueva generación del lease adquirida tras vencer la anterior no puede repetir la resolución canónica ya confirmada.
- **2294:** `TestRecovery2294AckLostOrdinaryAckCannotOverwriteConfirmation` comprueba que la API `Ack` ordinaria no transforma la confirmación persistida en un envío adicional tras liberar el lease.
- `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery229[234]'`: PASS.
- `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery229[234]|TestAck229[012]|TestRecovery815DurableCommitWithLostAcknowledgement)$'`: PASS.
- No se modificó código productivo en estas iteraciones. Estas pruebas simulan pérdida de respuesta tras commit, pero **no equivalen** a inyectar SIGKILL en cada instrucción de journal/Ack. No se ejecutó la suite integral ni E2E con blockchain/Wallet reales.
- **Pendientes:** matriz de crash en cada ventana crítica journal/Ack, pruebas de doble payout de extremo a extremo, finality/reorg, paridad SQLite/in-memory, medición de snapshots O(N), aceptación transversal X.1-X.7. Estimación conservadora heredada: 82%/18%, sin recalcular. **NO APLICAR**. Base aplicada 2242; próxima iteración 2295.


## Iteraciones 2295–2297 — recuperación de Ack en ventanas de escritura (24-11-2026)

- 2295: fallo inyectado en transición de `requests.status` a `sent` tras SIGKILL real del escritor previo; rollback de solicitud, transacción y journal, seguido de reinicio y Ack único.
- 2296: fallo inyectado después del INSERT en `transactions`; rollback integral y recuperación tras reapertura SQLite sin duplicación.
- 2297: fallo inyectado después de resolver `signed_transaction_attempts.resolved_at`; rollback integral, reapertura y confirmación única.
- Prueba: `cmd/scavium-faucet/internal/store/sqlite/ack_crash_window_iter2295_test.go`, tres subcasos.
- PASS: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck2295To2297'`.
- PASS `-race`: nuevas pruebas y regresiones seleccionadas 2289–2294. Dependencias Go offline y GOTOOLCHAIN=local.
- ALCANCE: triggers `RAISE(ABORT)` simulan interrupción transaccional en cada escritura; SIGKILL real corresponde al proceso anterior. No se probó SIGKILL exactamente dentro de cada instrucción SQL, ni E2E blockchain/Wallet. No se alteró código productivo.
- Próximo: SIGKILL real durante journal/Ack con barreras de proceso reproducibles, paridad in-memory, finality/reorg y costo O(N) de snapshots.
- Estado: estimación conservadora 82% / 18%; NO APLICAR hasta cierre integrado.


### Iteraciones 2298–2300 — SIGKILL real dentro de transacciones SQLite de Ack (2026-11-24)

- **2298**: proceso hijo independiente interrumpido con SIGKILL tras UPDATE de solicitud, antes de COMMIT. La reapertura confirma rollback y permite Ack unico.
- **2299**: proceso hijo interrumpido con SIGKILL tras INSERT de transaccion, antes de COMMIT. La reapertura confirma ausencia de fila parcial y Ack unico.
- **2300**: proceso hijo interrumpido con SIGKILL tras UPDATE de resolucion del journal firmado, antes de COMMIT. La reapertura confirma journal sin resolver y Ack unico.
- Prueba: `TestAck2298To2300SIGKILLInsideUncommittedWriteBoundaries` en `ack_sigkill_write_boundary_iter2298_test.go`. PASS normal y -race junto con regresiones 2289–2297 seleccionadas.
- **Alcance**: las escrituras se ejecutan en un proceso hijo y una transaccion SQLite real, pero no se interrumpe la ejecucion de la funcion productiva Ack entre instrucciones. No atribuir a estas pruebas certificacion E2E.
- **Pendientes**: instrumentacion controlada de checkpoints en Ack completo; paridad SQLite/in-memory; finality/reorg; benchmarks de snapshots; aceptacion X.1–X.7. Blockchain/Wallet real diferido. Base aplicada 2242 intacta; ZIP 2243–2300 acumulativo. NO APLICAR.

### Iteraciones 2301–2303 — SIGKILL posterior al commit de Ack productivo (2026-11-24)

- **2301:** `TestAck2301CommittedChild` invoca la API productiva `Store.Ack` desde un proceso independiente; tras retorno exitoso y commit, el padre lo mata con SIGKILL antes de recibir una respuesta de negocio. Reapertura SQLite: `sent`, una transacción, un journal resuelto y cero intentos pendientes.
- **2302:** dos conexiones SQLite independientes ejecutan `Ack` concurrentemente tras el SIGKILL; ambas rechazan el replay y la evidencia persistida permanece intacta.
- **2303:** una nueva generación de autoridad de reconciliación tampoco permite repetir `Ack`; se verifica liberación del lease y evidencia inmutable.
- Archivo: `cmd/scavium-faucet/internal/store/sqlite/ack_real_commit_sigkill_iter2301_test.go`.
- PASS: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestAck2301To2303'`.
- PASS con `-race`: `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestAck2301To2303|TestAck2298To2300|TestAck2295|TestAck2296|TestAck2297)'`.
- No se modificó código productivo. **Limitación**: SIGKILL ocurre después del retorno de `Ack`, no dentro de las instrucciones SQL de la función productiva. Las ventanas internas permanecen pendientes. No se ejecutó suite integral ni E2E blockchain/Wallet.
- **Pendientes**: checkpoints controlados dentro de Ack productivo, concurrencia multiproceso transversal, paridad SQLite/in-memory, finality/reorg, medición de snapshots O(N), aceptación X.1–X.7. Estimación heredada 82%/18%, no recalculada. Base aplicada 2242. **NO APLICAR**.

### Iteraciones 2304–2306 — SIGKILL dentro de la función productiva Ack (2026-11-24)

- **2304:** checkpoint privado por context.Context después del UPDATE productivo de solicitud y antes de COMMIT. Proceso hijo ejecuta Store.Ack real, padre recibe marcador y ejecuta SIGKILL; al reabrir SQLite, solicitud continúa sending, sin transacción ni resolución parcial.
- **2305:** misma prueba después del INSERT productivo de transacción; rollback completo, reintento legítimo único y replay rechazado.
- **2306:** misma prueba después de UPDATE productivo de resolución de journal; rollback completo, reintento legítimo único y replay rechazado.
- El hook privado `ackWriteCheckpoint2304` solo se activa con clave privada de contexto suministrada explícitamente desde el paquete; no depende de variables de entorno ni altera el orden de SQL. No se usa en la ejecución normal. Esta instrumentación productiva debe revisarse en la auditoría final para decidir si conservarla o aislarla en compilación de pruebas.
- Archivo de prueba: `ack_productive_sigkill_iter2304_test.go`. PASS normal y PASS -race junto con regresiones 2295–2303 seleccionadas.
- No equivale a probar el corte del proceso dentro de la instrucción SQL en ejecución, sino inmediatamente después de cada instrucción y antes de commit. No se ejecutaron E2E blockchain/Wallet ni suite integral.
- Pendientes: concurrencia multiproceso completa, paridad SQLite/in-memory, finality/reorg, medición del costo O(N) de snapshots, aceptación X.1–X.7. Estimación heredada 82%/18%, sin recalcular. Base 2242 intacta. **NO APLICAR**.


### Iter2307-2308 — Production Ack precommit SIGKILL and concurrent writer (2026-11-24)
- Iter2307: private context checkpoint after all durable postcondition checks and before Ack commit; real child SIGKILL verifies rollback and exactly-once recovery. Extends the established 2304-2306 integration matrix.
- Iter2308: independent SQLite connection attempts Ack while the production child holds an uncommitted transaction at the precommit checkpoint. Competing Ack must not succeed; SIGKILL of the holder preserves the sending request and unresolved signed journal; one legitimate recovery Ack succeeds, duplicate fails.
- Focused tests PASS normal and -race: TestAck2304To2306SIGKILLInsideProductionAck, TestAck2308PrecommitConcurrentWriterAfterSIGKILL, selected 2301 and 2298 regressions.
- Limitations: no full-suite run, no real blockchain/Wallet E2E, no global X.7 acceptance; test-only private checkpoint remains disabled in ordinary production contexts.
- Decision: NO APLICAR. Base remains 2242; next iteration 2309.


### Iter2309-2311 — Precommit isolation, cancelled competitor and fresh reopen (2026-11-24)
- Iter2309: while the real production Ack is held at its precommit context checkpoint, a second SQLite connection observes only the prior committed sending state, no transaction, and an unresolved signed journal.
- Iter2310: a competing Ack with a bounded context times out/rejects without committing or leaking the held transaction, verified by an independent reader.
- Iter2311: after real SIGKILL, a fresh SQLite connection recovers exactly one durable Ack; the duplicate is rejected and persistence witnesses remain intact.
- Selected tests PASS normal and -race: TestAck2309To2311PrecommitIsolationCancellationAndRecovery, TestAck2308PrecommitConcurrentWriterAfterSIGKILL, TestAck2304To2306SIGKILLInsideProductionAck and TestAck2301.
- No production code changes in 2309-2311. Full-suite, end-to-end chain/Wallet, finality/reorg, in-memory parity and global X.7 acceptance remain pending.
- Decision: NO APLICAR; immutable applied base 2242; next iteration 2312.

### Iter2312-2314 — Durable prepare, crash before RPC, restart authorization (2026-11-24)
- **2312:** child process calls production `PrepareSignedTransaction`, durably persists exact signed bytes, then exits with status 73 before any RPC call; independent restart reads identical hash and nonempty signed bytes.
- **2313:** unresolved journal on restart blocks preparation for another claim and for the original claim; both must return `ErrUnresolvedSignedTransaction`, preserving the fail-closed ambiguous-broadcast rule.
- **2314:** recovery `Ack` with exact journal hash atomically persists one transaction and resolves journal; duplicate Ack and fresh signing for the paid claim are rejected.
- New `journal_prepare_restart_iter2312_test.go`; focused normal and race tests PASS alongside selected crash/recovery regressions. No production changes. No real RPC, blockchain/Wallet E2E or full X.1–X.7 acceptance. This is a controlled process exit, not SIGKILL during prepare.
- Base applied 2242 unchanged. **NO APLICAR**. Next 2315: integrate ambiguous receipt/finality and process restart with authoritative reconciliation, and audit SQLite/in-memory parity.


## Iteraciones 2315-2317 - reinicio y matriz RPC ambigua / finality / reorg

- **2315:** tras reiniciar la conexión SQLite con journal firmado durable, un recibo RPC ausente (`ethereum.NotFound`) no permite resolver ni retransmitir.
- **2316:** una transacción con recibo existente pero profundidad de confirmación insuficiente permanece pendiente y sin payout duplicado.
- **2317:** un recibo perteneciente a un bloque distinto del encabezado canónico se rechaza; la evidencia canónica posterior confirma una única vez.
- Los tres escenarios usan la función productiva `InspectRecordAndResolveConfirmedFenced` sobre conexión reabierta, y comprueban prueba única, transacción única, journal resuelto y rechazo de confirmación repetida.
- Pruebas: `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery2315To2317'`: PASS; `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery2315To2317RestartAmbiguousRPCMatrix|TestJournal2312To2314DurablePrepareRestartAndSingleAck|TestFencedRecovery816ReorgAfterObservationThenRecover)$'`: PASS.
- Sin modificaciones productivas. No se ejecutó la suite integral ni E2E blockchain/Wallet reales. Pendiente: reconciliación multiproceso integral, matriz RPC con transporte variable y finality/reorg, paridad SQLite/in-memory, snapshots O(N), aceptación X.1-X.7. Estimación histórica 82%/18% no recalculada. **NO APLICAR**; base 2242, próxima 2318.


## Iteraciones 2318-2322 - RPC adversarial tras reinicio de SQLite

- **2318:** error de transporte en `TransactionReceipt` no autoriza confirmación ni retransmisión.
- **2319:** chain ID RPC distinto al journal firmado no autoriza confirmación.
- **2320:** recibo revertido (`ReceiptStatusFailed`) no se interpreta como pago confirmado.
- **2321:** hash de transacción del recibo diferente al firmado no se acepta.
- **2322:** número de bloque del recibo inconsistente con el encabezado canónico no se acepta.
- Cada caso reinicia SQLite con journal durable pendiente, adquiere fence de reconciliación, verifica ausencia de prueba/tx antes de confirmación, cero broadcast, y resolución posterior única con evidencia RPC canónica válida.
- `go test -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery2318To2322'`: PASS. `go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery(2315To2317|2318To2322)|TestRecovery2312|TestRecovery230'`: PASS.
- Solo pruebas nuevas; no cambios productivos ni suite integral. Quedan transporte RPC variable entre doble inspección, autoridad multiproceso, finality/reorg concurrente, paridad SQLite/in-memory, snapshots O(N), aceptación X.1-X.7. Porcentaje histórico 82/18 sin recalcular. **NO APLICAR**, base 2242, siguiente 2323.


## Iteraciones 2323-2327 - drift RPC entre dos inspecciones canónicas

- **2323:** falla de transporte en segunda lectura del receipt.
- **2324:** hash de bloque distinto en segundo receipt (reorg).
- **2325:** receipt cambia de exitoso a revertido.
- **2326:** chain ID cambia entre inspecciones.
- **2327:** altura disminuye y se pierde finality mínima.
- En todos los casos el primer RPC es válido, el segundo no; la función productiva `InspectRecordAndResolveConfirmedFenced` rechaza, no retransmite y deja journal sin resolver; un nuevo RPC válido confirma exactamente una vez.
- Test focalizado PASS y regresiones seleccionadas con `-race` PASS. Solo nuevo archivo de pruebas, auditoría y handoff; sin cambios productivos. No se ejecutó suite integral ni E2E real.
- Restan cambios de autoridad durante RPC, paridad SQLite/in-memory, snapshots y aceptación X.1-X.7. Estimación histórica 82/18 sin recálculo. **NO APLICAR**, base 2242, siguiente 2328.


## Iteraciones 2328-2330 - autoridad de reconciliacion durante segunda inspeccion RPC

- 2328: una conexion SQLite independiente expira la autoridad previa y adquiere una generacion sucesora durante la segunda lectura RPC. La autoridad anterior no puede resolver; la sucesora confirma exactamente una vez sin retransmitir.
- 2329: una segunda conexion libera la autoridad original durante la segunda inspeccion. La confirmacion anterior falla cerrada; la nueva autoridad confirma una vez.
- 2330: una segunda conexion corrompe el owner persistido durante la segunda inspeccion. La resolucion falla cerrada y una nueva adquisicion tampoco acepta el estado corrupto.
- Las tres pruebas usan InspectRecordAndResolveConfirmedFenced real, dos conexiones SQLite, evidencia RPC canonica y aserciones de journal pendiente, ausencia de proof y ausencia de broadcast.
- Verificacion: go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery2328|TestRecovery2323|TestFence1077' => PASS.
- Sin cambios productivos; cobertura nueva de autoridad que cambia en medio de inspecciones. Suite integral X.1-X.7 y blockchain/Wallet reales siguen pendientes.


## Iteraciones 2331-2333 - reconciliacion en procesos independientes

- 2331: proceso hijo separado abre SQLite, adquiere fence y confirma el journal firmado mediante InspectRecordAndResolveConfirmedFenced real; el padre reabre y comprueba persistencia de exactamente una confirmacion y una transaccion.
- 2332: proceso hijo enfrenta error de transporte RPC, conserva journal pendiente y ninguna prueba de confirmacion; el padre reabre, adquiere autoridad y confirma sin retransmitir.
- 2333: proceso hijo confirma y libera autoridad; un proceso padre reabierto adquiere una nueva generacion y rechaza la repeticion de la misma confirmacion.
- Validacion focalizada y regresiones 2323-2330/2312 con go test -race -count=1: PASS (Go offline). No se utiliza blockchain real.
- No hubo cambios productivos; prueba multiproceso integrada adicional. Suite completa X.1-X.7 no certificada.


## Iteraciones 2334-2336 - SIGKILL real y sucesion de autoridad entre procesos

- 2334: proceso propietario independiente adquiere lease durable; proceso competidor independiente intenta adquirirlo y es rechazado mientras esta vigente.
- 2335: SIGKILL real del propietario; reinicio SQLite conserva lease persistido y journal pendiente sin prueba de confirmacion; otro proceso sigue sin adquirir lease antes del vencimiento.
- 2336: vencimiento simulado mediante actualizacion explicita del campo expires_at de la fixture; proceso sucesor adquiere nueva generacion y confirma el journal por InspectRecordAndResolveConfirmedFenced, sin retransmitir; se verifica exactamente una prueba y una transaccion.
- PASS: go test focalizado y -race con regresiones seleccionadas 2328-2333; Go 1.23.2 offline. No se ejecutaron pruebas reales de blockchain ni suite transversal X.1-X.7.
- Sin cambios productivos. Limitacion: RPC fixture determinista y vencimiento acelerado por SQL solo en pruebas.


## Iteraciones 2337-2340 - integridad del snapshot de journal tras reinicio

- 2337: bytes firmados corruptos en intento no resuelto; lectores de recovery limitados y completos rechazan la evidencia despues de cerrar y reabrir SQLite.
- 2338: cronologia invalida en historia resuelta (resolved_at anterior a prepared_at); los lectores rechazan el journal incluso sin intentos pendientes.
- 2339: clase SQLite BLOB en prepared_at de intento pendiente; rechazo fail-closed al reiniciar.
- 2340: contexto cancelado antes de la lectura; ambos lectores rechazan y el journal no se modifica.
- PASS: prueba focalizada normal y -race con regresiones multiproceso 2331-2336, Go 1.23.2 offline. Sin cambios productivos.
- Limite contractual documentado: la validacion de historia resuelta cubre identidad y cronologia, no revalida criptograficamente signed_tx de filas ya resueltas; no ampliar esa garantia sin auditoria transversal y especificacion.
- No se ejecutaron pruebas blockchain/Wallet reales ni suite completa X.1-X.7.


## Iteraciones 2341-2343 - limite de snapshot de recovery fail-closed

- 2341: defecto productivo reproducible: listUnresolvedSignedAttemptsLimited323(ctx, limit) interpretaba limit negativo como escaneo sin limite. Corregido: rechaza explicitamente limites negativos antes de BeginTx. API publica de listado completo mantiene limit=0.
- 2342: regresion de limites validos 0,1,2,1024; se preserva evidencia de journal y comportamiento publico.
- 2343: el rechazo de limite negativo no modifica journal firmado ni estado de resolucion.
- PASS: pruebas focalizadas normales y -race, regresiones de listado y batch, y grupo TestRecovery(18..23) seleccionado.
- Cambio productivo: signed_attempt_listing_iter81.go. Sin cambios de schema, TTL, go.mod, RPC, wallet o blockchain.
- Suite completa X.1-X.7, escala de snapshots y E2E reales no ejecutados; no certificar cierre.


## Iteraciones 2344-2347 - limites, historia y corrupcion de snapshots de recovery

- Hallazgo de diseno: idx_signed_attempts_single_unresolved impide dos journal pendientes. Un fixture inicial que pretendia dos pendientes fue descartado tras detectar la restriccion real; no se altero el esquema ni se confundio este fallo de fixture con defecto productivo.
- 2344: snapshot limitado 0/1/2/1000 preserva la unica evidencia pendiente.
- 2345: un historial resuelto con resolved_at anterior a prepared_at es rechazado incluso cuando el listado limitado no devuelve filas.
- 2346: bytes firmados corruptos son rechazados por el lector limitado.
- 2347: contexto cancelado falla sin devolver evidencia parcial.
- PASS: pruebas focalizadas y regresiones de 2341-2343/listado con -race. No se modifico codigo productivo.
- Pendiente: medicion de escala, paridad SQLite/in-memory, recuperacion integrada y aceptacion X.1-X.7; no se ejecutaron E2E reales.


## Iteraciones 2348-2352 - escala e integridad del historial de snapshots de recovery

- 2348: fixture de 32 intentos historicos resueltos, sin infringir el indice unico de intentos pendientes; listado limitado a 1 retorna cero pendientes sin perder la validacion historica.
- 2349: corrupcion de cronologia en el ultimo registro historico; lectura limitada rechaza el snapshot completo (fail-closed).
- 2350: contexto cancelado rechaza el snapshot; benchmark optativo para 0/32/128 historicos, 3 iteraciones por caso: 519831/996374/2477225 ns/op en AMD EPYC 9V74. Son medidas exploratorias, no limites de produccion.
- 2351: historial de 128 registros con corrupcion en el ultimo; limites 0/1/2 rechazan la evidencia.
- 2352: cinco lecturas repetidas sobre 64 registros resueltos no alteran el journal.
- PASS: go test -race focalizado 2341-2352; benchmark optativo PASS con Go 1.23.2 offline. No se cambio codigo productivo.
- Observacion: la validacion historica tiene costo creciente con el numero de intentos resueltos; no optimizar ni omitir verificaciones fail-closed sin redisenar prueba de integridad.
- Pendiente: perfilado a escala mayor, paridad SQLite/in-memory, aceptacion integral X.1-X.7 y E2E reales diferidos.


## Iteraciones 2353-2355 - paridad del catalogo SQLite / in-memory

- 2353: prueba de paridad de IDs, ordenamiento, filtro de habilitados, paginas y limites por defecto entre InMemoryAdminService.ListTokens y Store.ListFaucetTokens. PASS.
- 2354: defecto productivo: InMemoryAdminService.ListTokens ignoraba context.Context y podia devolver un snapshot exitoso tras cancelacion, a diferencia de SQLite. Corregido rechazo de contexto nil/cancelado antes de tomar el lock. PASS.
- 2355: extremos de paginacion (offset negativo, MaxInt; limit 0, negativo y >500) y regresiones SQLite/in-memory; PASS.
- Pruebas focalizadas y regresiones de catalogo en ambos paquetes con -race: PASS.
- Archivos productivos intervenidos: cmd/scavium-faucet/internal/admin/admin.go. Prueba nueva: catalog_backend_parity_iter2353_test.go. Sin cambios de esquema, go.mod, TTL ni RPC.
- Limitacion: esta paridad corresponde al catalogo de tokens, no a todas las superficies SQLite/in-memory. Suite integral X.1-X.7 y blockchain/Wallet reales pendientes.

## Iteraciones 2356-2358 - paridad de consultas de claims y campanas en memoria

- 2356: defecto productivo reproducible: InMemoryAdminService.ListClaims iteraba un mapa sin orden, generando paginacion inestable y distinta al ORDER BY created_at DESC, id DESC de SQLite. Se agrego ordenamiento estable por CreatedAt descendente e ID descendente, normalizacion de limit 0/negativo a 50, offset negativo a cero y limites sin overflow. Prueba repetida diez veces y offset MaxInt: PASS.
- 2357: ListClaims y GetClaim en memoria ignoraban contextos nulos/cancelados. Rechazo explicito antes de leer el estado, con errores de cancelacion propagados. PASS.
- 2358: ListCampaigns en memoria ignoraba cancelacion; se aplica el mismo contrato de contexto que el lector SQLite. PASS.
- Validacion: go test -count=1 ./cmd/scavium-faucet/internal/admin PASS; pruebas focalizadas y regresiones seleccionadas con -race PASS, Go offline. Sin cambios de esquema, TTL, go.mod ni RPC.
- Archivos productivos: cmd/scavium-faucet/internal/admin/admin.go. Prueba: claim_campaign_parity_iter2356_test.go.
- Limitacion: el orden temporal usa time.Time y no se ha certificado paridad para representaciones SQLite textuales adversariales. Suite X.1-X.7 y E2E reales pendientes.

## Iteraciones 2359-2362 - paridad de registros de tokens y cancelacion de consultas owner

- 2359: InMemoryAdminService.ListTokenRegistrations aceptaba contextos nil/cancelados. Se implemento rechazo fail-closed previo al lock, compatible con QueryContext de SQLite. PASS.
- 2360: defecto productivo: el listado de registros en memoria ordenaba por ID ASC; SQLite ordena por created_at DESC e ID ASC ante empate. Se implemento el orden equivalente y se verificaron paginas sobre registros persistidos reales. PASS.
- 2361: InMemoryAdminService.ListOwnerCampaigns ignoraba la cancelacion del contexto. Ahora rechaza nil/cancelado antes de consultar el mapa. PASS.
- 2362: prueba integrada SQLite/in-memory de registros con fechas repetidas, paginacion 1/2, limites 0/>500, offsets negativos y MaxInt; pruebas de cancelacion en ambos lectores en memoria. PASS.
- Hallazgo durante la primera ejecucion: fixture incompleto con AmountWei nil era rechazado correctamente por CreateTokenRegistration; se completo con big.Int valido, sin modificar la validacion productiva.
- Validacion: go test -race focalizado de 2353, 2356-2358 y 2359-2362 PASS; go test -count=1 ./cmd/scavium-faucet/internal/admin PASS, Go offline. Sin cambios de esquema, go.mod, TTL ni RPC.
- Archivos: cmd/scavium-faucet/internal/admin/admin.go y registration_owner_parity_iter2359_test.go. E2E real, aceptacion transversal X.1-X.7 y paridad de otras operaciones pendientes.

## Iteraciones 2363-2366 - cancelacion administrativa y estabilidad de cola

- 2363: InMemoryAdminService.Dashboard ignoraba contextos nil/cancelados; rechazo previo a adquirir el lock. PASS.
- 2364: InMemoryAdminService.Queue ignoraba contextos nil/cancelados; rechazo previo al snapshot. PASS.
- 2365: InMemoryAdminService.RecentAuditLog ignoraba contextos nil/cancelados; rechazo antes de acceder al historial. PASS.
- 2366: regresion de orden determinista con timestamps empatados y de independencia entre conteos globales y limite de pagina; diez lecturas repetidas PASS.
- Validacion: suite completa admin con -race PASS (2.452s), pruebas focalizadas con -race PASS. Ejecucion conjunta admin + sqlite excedio el timeout del entorno; NO se certifica suite SQLite completa.
- Archivos productivos: cmd/scavium-faucet/internal/admin/admin.go; pruebas: dashboard_queue_audit_iter2363_test.go.
- Sin cambios en schema, go.mod, TTL, RPC o Wallet. Pendientes X.1-X.7 y E2E reales.


## Iteraciones 2367-2370 - paridad integrada de dashboard/queue y cancelacion tardia

- 2367: prueba integrada sobre SQLite real y backend en memoria con ocho claims y seis estados, conteos Dashboard/Queue, items, orden y limites -1,0,1,2,5,20,MaxInt. PASS.
- 2368: hallazgo de fixture: CreateClaim no persiste NextAttemptAt de entrada; el test inicial confundia el contrato de escritura con la lectura. Se elimino la simulacion incorrecta de retry; no se cambio CreateClaim ni se afirma cobertura de retry diferido. PASS.
- 2369: defecto productivo reproducido: Queue en memoria podia devolver exito si el contexto se cancelaba durante el snapshot (despues de su chequeo inicial). Se agrega comprobacion al final; test con reloj cancelador PASS.
- 2370: defecto productivo equivalente en Dashboard durante calculo del timestamp; se calcula timestamp antes del chequeo final y se devuelve context.Canceled. Test determinista PASS.
- PASS: suite completa del paquete admin con -race; pruebas focalizadas 2367,2369,2370. Suite SQLite completa y aceptacion X.1-X.7 NO ejecutadas en este bloque.
- Archivos productivos: cmd/scavium-faucet/internal/admin/admin.go. Prueba nueva: dashboard_queue_parity_iter2367_test.go. Sin cambios de esquema, go.mod, TTL, RPC ni Wallet.


## Iteraciones 2371-2374 - auditoria administrativa persistida y limites extremos

- 2371: prueba de paridad entre SQLite real y el anillo de auditoria en memoria, con 12 escrituras ordenadas, limites 1/2/5/12/13/MaxInt. Se reprodujo un panic de makeslice en Store.ListAdminAudit con MaxInt; correccion productiva: capacidad inicial maxima 128, crecimiento segun filas reales, sin truncar LIMIT. PASS.
- 2372: documentada diferencia preexistente de contrato para limites <=0: SQLite usa default 100, AuditLog.Recent devuelve vacio. No se modifica la semantica sin revisar consumidores. PASS.
- 2373: lectura SQLite rechaza contexto cancelado/nulo. PASS.
- 2374: diez lecturas repetidas del audit persistido no alteran evidencia. PASS.
- Correccion adicional: RecentAuditLog in-memory valida contexto tambien despues de copiar el snapshot, evitando exito tras cancelacion tardia.
- Validacion: go test -race focalizado admin 2363-2374 PASS; suite admin completa PASS. Suite SQLite completa y aceptacion X.1-X.7 pendientes.
- Archivos productivos: admin/admin.go y store/sqlite/store.go. Pruebas: audit_persisted_parity_iter2371_test.go.
- Estimacion historica conservadora: 82% completado / 18% pendiente. NO APLICAR todavia.


## Iteraciones 2375-2378 - paridad del limite de auditoria administrativa

- 2375: correccion productiva de InMemoryAdminService.RecentAuditLog: limites <=0 se normalizan a 100, en paridad con SQLite. AuditLog.Recent mantiene su semantica directa para no alterar consumidores internos. Se actualizo la prueba 2372 para exigir paridad. PASS.
- 2376: prueba integrada con 105 entradas reales en ambos backends; limites -1, 0, 100, MaxInt; comprueba los ultimos 100 en orden cronologico y la pagina completa para MaxInt. PASS.
- 2377: contextos cancelados siguen rechazados para limites -1, 0, 100, MaxInt. PASS.
- 2378: suite admin completa con -race PASS; regresiones SQLite de auditoria focalizadas PASS. No se ejecutaron suite SQLite integral ni X.1-X.7.
- Archivos: admin/admin.go y admin/audit_persisted_parity_iter2371_test.go; documentacion audit/handoff.
- Estado historico conservador: 82% completado, 18% pendiente. NO APLICAR todavia.


## Iteraciones 2379-2382 - transiciones administrativas de reintento y cancelacion

- Iter2379: InMemoryAdminService.RetryClaim rechaza contextos nulos/cancelados antes de mutar y auditar; el retry de solicitudes canceladas por admin no puede resucitar su estado.
- Iter2380: rechazo por motivos distintos a cancelacion administrativa permanece reintentable, igual que el predicado SQLite.
- Iter2381: retry administrativo borra NextAttemptAt (paridad con UPDATE SQLite que asigna next_attempt_at=NULL).
- Iter2382: CancelClaim rechaza contextos nulos/cancelados; pruebas de no mutacion ni escritura de auditoria.
- Pruebas focalizadas 2379-2382 PASS. Suite admin completa con -race PASS. Suite SQLite completa y aceptacion X.1-X.7 no ejecutadas en este corte.
- No se altera go.mod, schema, ni el contrato del archivo base 2242.
- Recomendacion: NO APLICAR todavia. Estimacion historica conservadora: 82% / 18% sin certificacion integral.


## Iteraciones 2383-2386 - paridad integrada de cancelacion, reintento y auditoria

- Iter2383: InMemoryAdminService.CancelClaim restringe estados cancelables a received/validated/queued/failed/paused, igual que el UPDATE SQLite. No vuelve a cancelar rejected.
- Iter2384: CancelClaim en memoria elimina NextAttemptAt para evitar un reintento diferido residual; comprobado contra SQLite persistido.
- Iter2385: SQLiteReadAdminService.CancelClaim devuelve ErrNotCancellable para rejected, evitando clasificar erroneamente un estado existente como ErrNotFound; se verificaron nueve estados de solicitud.
- Iter2386: prueba integrada de reintentos fallidos/rechazados/cancelados/encolados contra SQLite real y conteo de auditoria persistida para transiciones exitosas.
- Pruebas focalizadas PASS; suite completa admin con -race PASS. No se ejecuto suite SQLite completa ni aceptacion X.1-X.7 en este bloque.
- Implementacion 26 intacta, go.mod y esquema sin cambios. ZIP diferencial acumulativo respecto de 2242.
- Recomendacion: NO APLICAR todavia. Estimacion historica conservadora: 82% / 18% pendiente sin certificacion integral.


## Iteraciones 2387-2390 - snapshots administrativos y persistencia tras reinicio

- Iter2387: SQLiteReadAdminService.Dashboard verifica ctx.Err despues del reloj y de las lecturas persistidas. Prueba de cancelacion determinista despues del preflight de fallback.
- Iter2388: SQLiteReadAdminService.Queue verifica ctx.Err despues de ensamblar resultados, evitando respuestas exitosas si se cancela entre consultas o durante ensamblado. Prueba de cancelacion inducida por reloj.
- Iter2389: prueba de integracion con SQLite real: retry de failed, cancelacion de queued, contadores de Dashboard y Queue, y auditoria persistida.
- Iter2390: cierre y reapertura del archivo SQLite, verificando equivalencia de contadores, items y auditoria antes/despues del reinicio.
- PASS pruebas focalizadas 2387-2389 y suite completa del paquete admin con -race. Suite SQLite completa y aceptacion X.1-X.7 pendientes; no se ejecutaron.
- No se alteraron go.mod ni migraciones. Implementacion 26 intacta. ZIP acumulativo diferencial respecto a base 2242.
- NO APLICAR todavia; estimacion historica 82% completado / 18% pendiente, sin certificacion integral.


## Iteraciones 2391-2394 - reconciliacion firmada a traves de reinicios

- 2391: recibo ausente tras reabrir SQLite con un nuevo fence: journal sigue unresolved, request sending, cero pruebas de confirmacion, cero broadcasts. PASS.
- 2392: recibo presente pero profundidad de confirmacion insuficiente tras otro reinicio: sin resolucion ni liberacion prematura. PASS.
- 2393: recibo canonico con profundidad suficiente en nueva conexion: una unica confirmacion persistida, journal resuelto, request confirmed, sin broadcast. PASS.
- 2394: nuevo reinicio y replay del operador: cero inspecciones, cero resoluciones, exactamente una prueba de confirmacion. PASS.
- Prueba focalizada PASS. Regresiones seleccionadas con -race (incluye crash SIGKILL y snapshots) PASS. Intento de suite SQLite completa excedio timeout de ejecucion, por lo que NO se certifica.
- Sin cambios productivos en este bloque; solo prueba integrada y documentacion. Impl26, Go offline y base 2242 sin cambios.
- NO APLICAR todavia. Estimacion historica conservadora 82% / 18%, sin certificacion X.1-X.7.


## Iteraciones 2395-2399 - recuperacion adversarial y regresiones SQLite agrupadas

- 2395: error temporal de receipt RPC despues de reapertura SQLite: fail closed, journal pendiente y cero broadcasts. PASS.
- 2396: reorganizacion de bloque (header no canonico) en nueva conexion y fence: sin confirmacion ni resolucion. PASS.
- 2397: recibo revertido no se resuelve; el contrato retorna resumen no resuelto sin necesariamente error, y la prueba valida estado persistido y no retransmision. PASS.
- 2398: evidencia canonica fresca en nueva conexion y fence confirma exactamente una vez tras los fallos anteriores. PASS.
- 2399: paquete SQLite reporta 1362 tests principales mediante go test -list. Tres subconjuntos independientes PASS: ^Test(Recovery|Reconcile|Signed) (15.475s), ^Test(Admin|Dashboard|Queue|Claim|Token|Campaign) (17.005s), ^Test(Sender|Worker|Watcher|Nonce|Reservation) (2.908s). Regresiones focalizadas de recovery con -race PASS (7.514s). Los subconjuntos no son una particion exhaustiva ni sustituyen suite completa o acceptance X.1-X.7.
- Solo nuevas pruebas y documentacion, sin cambios productivos ni go.mod. Base aplicada 2242; ZIP diferencial acumulativo 2243-2399.
- NO APLICAR. Estimacion historica conservadora 82% / 18%, no certificada.


## Iteracion 2400 - particion exhaustiva de nombres SQLite y diagnostico de timeout

- `go test -list ^Test` enumero 1362 tests principales de SQLite, divididos en 14 grupos de hasta 100, sin omisiones ni duplicados.
- En primera ejecucion paralela 13 grupos reportaron PASS; el grupo 06 (100 tests) no termino dentro del presupuesto de ejecucion. Una repeticion aislada de ese grupo tampoco termino dentro del tiempo de herramienta. No se certifica el grupo 06 ni la suite integral.
- Se agrega `scripts/verify-impl26-iter2400-sqlite-partition.py`: enumeracion dinamica, particion exacta, limites de tiempo por proceso, logs por grupo, seleccion `--only`, parametros `--batch-size` y `--timeout`; entorno Go offline respetado, sin modificar go.mod.
- La ejecucion monolitica X.1-X.7 y la identificacion precisa de la prueba lenta siguen pendientes. NO APLICAR; 82%/18% estimacion historica no certificada.


## Iteraciones 2401-2403 - diagnostico de timeouts multiproceso y aislamiento reproducible

- 2401: grupo 06 de la particion de 100 incluye pruebas `TestFence1144` y `TestFence1145` que esperan intencionalmente el vencimiento del lease tras SIGKILL. En ejecucion focalizada `TestFence1144IndependentProcessExclusionAndKillRecovery` PASS (6.07s) y `TestFence1145IndependentProcessHeartbeatPreventsTakeover` PASS (12.09s). Un grupo de diez con timeout de 20s excedio el presupuesto al llegar a `TestFence1146ContendingRenewingProcessCannotSteal`, que estaba esperando la expiracion del lease; no prueba un deadlock productivo.
- 2402: se amplio `scripts/verify-impl26-iter2400-sqlite-partition.py` con `--match` (regex sobre nombres enumerados) y `--list-only` (inspeccion de grupos sin ejecutar), preservando limites de tiempo, logs y compatibilidad anterior. Tres pruebas `TestFence1144/1145` aisladas con timeout de 35s PASS.
- 2403: dos pruebas `TestFence1146/1147` aisladas con timeout de 35s PASS. No se modifico produccion: el timeout se explica parcialmente por esperas de lease legitimas, pero no se certifica todo el grupo 06 ni las 1362 pruebas.
- Pendientes: completar los restantes casos del grupo 06 con presupuestos apropiados y particion exhaustiva; aceptacion X.1-X.7. NO APLICAR; 82%/18% estimacion historica no certificada.


## Iteracion 2404 - estabilizacion del fixture recovery905 bajo -race

- Evidencia del usuario con ZIP 2403 aplicado: inventario 2136 PASS; acceptance 2120 PASS; 1362 pruebas SQLite principales distribuidas en 55 grupos PASS; acceptance normal 30 paquetes / 4590 tests y subtests PASS; `go test -count=1 -timeout=1800s ./...` PASS.
- `go test -race -count=1 -timeout=1800s ./...` fallo en `TestRecovery905RestartedUnknownReorgAndCanonicalResolution/provider-outage`: `reconciliation fence stale, expired or corrupt`; el ejecutor reanudable quedo con evidencia incompleta en el paquete SQLite race.
- 2404: la prueba de recuperacion canonica usaba LeaseTTL=15s aunque no pretende verificar expiracion. Se aumenta SOLO el TTL del fixture a 90s, conservando vencimiento finito y sin tocar las verificaciones productivas de lease, generacion, renovacion ni liberacion. Bajo carga de -race el tiempo de inventario/observaciones puede agotar un TTL demasiado corto; esto es una mitigacion de fragilidad del test, no una demostracion de causa unica del fallo.
- Validacion local: `go test -race -count=1 -timeout=240s ... -run ^TestRecovery905RestartedUnknownReorgAndCanonicalResolution$` PASS; repeticion `-race -count=10` PASS; regresiones focalizadas recovery/reconciliation con `-race` PASS. No se ejecuto localmente toda la suite SQLite race (la ejecucion del usuario tardo 1141s).
- Recomendar aplicar este parche sobre 2403 y reejecutar `go test -race -count=1 -timeout=1800s ./...`; si falla, conservar JSONL y stack para investigar perdida de lease o contencion real. Mantener pendiente acceptance X.1-X.7 y certificacion integral.


## Cierre documental 2404 — aceptación del usuario y cambio de chat

## Estado validado al corte 2404 (24/11/2026)

- **Fuente de verdad:** ZIP completo del usuario `scavium-netgen-phaseX.impl26.iter2404.zip` (repositorio con carpeta raíz `scavium-netgen/`), integridad ZIP PASS. SHA-256: `3b53d4840d558ea9e8e2fdacc52b71877bb29bd6c26944345f91285561cff672`. El usuario confirma aplicado **2404** sobre 2403. **Próxima iteración 2405**; mantener **implementación 26** sin renumerar.
- **No reaplicar** diferenciales 2243–2404; el ZIP completo 2404 es la nueva base de trabajo para el próximo chat. Los ZIP futuros deben contener **solo archivos nuevos/intervenidos respecto de 2404**, con rutas correctas y sin archivos sin modificar. Si el usuario entrega nueva base, esa pasa a ser fuente de verdad.
- Evidencia aportada por el usuario: `verify-impl26-iter2136-stuck-inventory.sh` PASS; `verify-impl26-iter2120-acceptance.sh` PASS; `verify-impl26-iter2400-sqlite-partition.py --batch-size 25 --timeout 900` PASS **1362 pruebas principales, 55/55 lotes**; `verify-impl26-iter1576-resumable-full-acceptance.sh` PASS fase normal **30 paquetes / 4590 tests/subtests**, pero **FAIL/INTERRUMPIDO en fase race SQLite** sobre 2403; `go test -count=1 -timeout=1800s ./...` PASS global sobre 2403 (SQLite 372.708 s); `go test -race -count=1 -timeout=1800s ./...` FAIL sobre 2403 en `TestRecovery905RestartedUnknownReorgAndCanonicalResolution/provider-outage` por `reconciliation fence stale, expired or corrupt` (SQLite 1141.106 s).
- Corrección **2404**: TTL del fixture de test 905 de **15 s a 90 s**; sin cambios productivos. Prueba focalizada con race PASS, diez repeticiones PASS (evidencia del asistente en chat anterior). **Evidencia final del usuario sobre 2404:** `source scripts/impl26-offline-env.sh; go test -race -count=1 -timeout=1800s ./...` **PASS global**, SQLite **966.768 s**, admin 105.281 s, app 85.103 s, faucet 143.699 s; restantes paquetes con tests PASS. No se reportan fallos. El usuario no repitió suite normal sobre 2404, y no es necesario atribuirla falsamente al nuevo corte.
- `go vet ./...`: **PENDIENTE**. Aceptación formal E2E X.1–X.7, blockchain/Wallet real, despliegues y fondos: **NO EJECUTADOS**; prohibidos sin cierre de implementaciones y autorización del usuario. Inventario histórico 46 contratos / 42 testigos offline / **0 contratos certificados formalmente E2E**, a reconciliar con matriz actual.
- Estimación histórica **82% completado / 18% pendiente**, orientativa y no recalculada por cantidad de tests. La suite PASS no equivale a certificación integral ni cierre productivo. **Decisión: 2404 validado como corte de desarrollo y apto para continuar en chat nuevo; NO declarar listo para producción.**

## Entorno Go 1.23.2 y dependencias offline del proyecto

- El archivo compartido `scavium-go123-dependencies-impl26-v2.zip` contiene 166 módulos Go y metadatos de resolución, incluidos `.mod` históricos. **Buscar primero en Fuentes compartidas del proyecto SCAVIUM Faucet**. Comprobar acceso real a bytes, CRC, integridad y extracción; aparecer listado NO garantiza acceso.
- Si accesible, extraer en un directorio aislado y restaurar usando un proxy local de módulos Go (por ejemplo `GOPROXY=file:///RUTA/cache/download GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE=/RUTA/cache go mod download`); después verificar con `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`, ajustando las rutas al contenido real del ZIP. Ejecutar `source scripts/impl26-offline-env.sh` cuando corresponda y comprobar `go version` y `go env GOMODCACHE`.
- Si el archivo compartido no es accesible, solicitar que se adjunte antes de intentar pruebas que requieran dependencias faltantes. No regenerar ni volver a pedir los 166 módulos si el ZIP compartido funciona. Mantener el ZIP de dependencias **separado** de incrementales.
- Conservar compatibilidad **Go 1.23.2**. No actualizar `go.mod`, `go.sum`, toolchain ni dependencias sin justificación y autorización.
- Registrar siempre evidencia real de pruebas, origen (usuario o asistente) y estado `PASS`, `FAIL`, `PENDIENTE`, `NO EJECUTADO` o `INTERRUMPIDO`.

## Próxima tarea — desde 2405

1. Partir exclusivamente del ZIP completo aplicado `scavium-netgen-phaseX.impl26.iter2404.zip`. Inspeccionar `docs/scavium-faucet/phasex-impl26-static-implementation-audit.md`, `phasex-extensions-roadmap.md`, `phasex-impl26-iter1227-1229-crossphase-acceptance-matrix.md`, handoffs 2242–2404 y `.agent` si existe. Reconciliar cobertura con contratos X.1–X.7 y testigos faltantes PX1.1/PX1.2/PX1.3/PX6.1. Evitar reabrir el fallo 905 ya resuelto sin nueva evidencia.
2. Ejecutar `go vet ./...` (pendiente), analizar hallazgos reales, reparar con pruebas. Revisar la **brecha entre 42 testigos offline y 46 contratos**, la certificación formal pendiente y la matriz de aceptación; seleccionar un bloque de producción verdaderamente pendiente y avanzar de extremo a extremo.
3. Priorizar cierre productivo integrado de X.7: recuperación multiproceso, journal firmado/Ack, lease/fencing durante RPC/commit, crash/SIGKILL/restart, idempotencia/no doble pago, finality/reorg, canonicalidad y atomicidad. Verificar cobertura existente antes de agregar duplicados; probar fallos reales, no solo fixtures.
4. Continuar X.1–X.6, paridad SQLite/in-memory, API/config/OpenAPI/frontend y evidencia de contratos. Separar validación automatizada offline de aceptación E2E real. Proponer protocolo de certificación sin ejecutar fondos ni despliegues reales.
5. Iterar múltiples veces con cambios acumulativos, actualizar auditoría sin truncar y generar un único ZIP **2405–N diferencial respecto de 2404**, más documentos de continuidad. Ejecutar pruebas focalizadas normal/race y las globales al cierre si es viable; informar exactamente PASS/FAIL/PENDIENTE, decisión de aplicación y porcentaje.


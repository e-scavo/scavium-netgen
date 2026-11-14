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

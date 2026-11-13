# PhaseX impl26 — cumulative static implementation audit (iteration 2)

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

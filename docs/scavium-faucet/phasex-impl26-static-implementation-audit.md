# PhaseX impl26 — static implementation audit and reconciliation

**Source of truth:** `scavium-netgen-phaseX.impl26.zip`. **Scope:** implementation/code/documentation only. **Not an operational, RPC, Wallet or runtime test report.** PhaseX is a permanent extensions track; the finite scope here is the documented X.1–X.7 baseline.

## Code-backed observations

| Scope | Directly located implementation | Disposition |
| --- | --- | --- |
| X.1 roadmap | `docs/scavium-faucet/phasex-extensions-roadmap.md` | Present |
| X.2 admin frontend | `cmd/scavium-faucet/internal/frontend/admin/{index.html,admin.js}`, `internal/httpapi/handler.go` | Present; frontend does not currently expose `enable-verified` actions; not an explicit X.7 UI requirement |
| X.3 dynamic catalog | `migrations/010_phasex_dynamic_tokens.sql`, `internal/admin/admin.go`, `internal/store/sqlite/store.go` | Present |
| X.4 wallet registration | `internal/faucet/{wallet.go,persistent_service.go}`, `internal/httpapi/handler.go` | Present |
| X.5 owner campaigns | `internal/admin/admin.go`, `internal/httpapi/handler.go`, SQLite store | Present |
| X.6 hardening | HTTP middleware, SQLite transactional audit code, tests, docs | Present; not a proof that every negative branch is covered |
| X.7 authority | `internal/chain/token_authority.go`, `internal/app/app.go`, `internal/store/sqlite/authority_activation.go`, `internal/admin/admin.go`, HTTP `enable-verified` dispatch | Present and wired in source |

### Confirmed documentation defect corrected in this incremental bundle

The actual HTTP dispatcher implements both `POST /api/v1/admin/tokens/{id}/enable-verified` and `POST /api/v1/admin/campaigns/{id}/enable-verified` in `internal/httpapi/handler.go`. They were **absent** from `docs/scavium-faucet/openapi.yaml`, contrary to PhaseX.6's OpenAPI parity invariant. Both operations are now documented with bearer authentication and the response statuses actually returned by the handler. The roadmap's outdated X.7 heading was also reconciled with the impl26 source; historical checkpoints are retained and labeled historical.

### Copilot reports: evidence adjudication

- `phasex-impl25-copilot-audit.md` calls the absence of `config_change_logs` a critical missing implementation. The documented PhaseX requirements require durable audit of **runtime token, registration, campaign and critical state mutations**, but do **not** require an audit table for changes to externally managed process environment files or a live environment reload endpoint. This is **not a demonstrated missing PhaseX requirement**. Adding such an endpoint without a specification would enlarge scope and introduce risk.
- The same report references `migrations/010_phasex.sql`; the actual file is `migrations/010_phasex_dynamic_tokens.sql`. Its date and external-chain suggestions are unreliable. Do not treat its numerical PASS count as a source of truth.
- `phasex-impl25-copilot-independent-findings.md` describes code-level closure, but that conclusion cannot replace a line-by-line acceptance matrix; the two reports may have been exposed to the earlier ChatGPT audit, so their agreement is not independent evidence.

### Production configuration compatibility (operator-provided facts)

The active and candidate files have matching sets of 40 variable names. `SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE` and `SCAVIUM_FAUCET_TOKEN_AUTHORITY_ROLE` are not among them; `internal/config/config.go` parses both as optional. Absent auto-approval defaults to `false` in source (`FromEnv` starts with `Defaults()`); this is **source behavior**, not independent attestation of the effective deployed binary. No production environment change is proposed.

## Implementation closure boundary

This review identifies and corrects a concrete OpenAPI parity omission and reconciles a stale roadmap status. It does **not** establish that every path of X.1–X.7 is free of implementation defects: the full static requirement-to-code matrix and exhaustive branch review have not been independently completed. Do not label this bundle a 100% implementation certificate. Runtime tests and Wallet integration are deliberately out of scope, not reasons to call code incomplete.

## Modified files

- `docs/scavium-faucet/openapi.yaml` — two missing protected routes.
- `docs/scavium-faucet/phasex-extensions-roadmap.md` — current X.7 status versus historical checkpoints.
- This audit document.

# PhaseX — independent audit checkpoint (impl25, 2026-11-13)

## Scope and evidence

Source of truth: `scavium-netgen-phaseX.impl25(1).zip` supplied for this audit. This is an **interim evidence checkpoint, not a 100% acceptance certificate**. PhaseX is a permanent extensions track; close individual defined feature sets rather than claiming that all future PhaseX work is finished.

Reviewed: `docs/scavium-faucet/phasex-extensions-roadmap.md`, `phasex7-onchain-authority.md`, `deployment-phase30-migration.md`, `.agent/rules.md`, Go module, PhaseX authority-related source/test file inventory, verification script and production operator outputs supplied in the conversation.

## Production facts supplied by operator

- Phase 30/PhaseX executable deployed successfully to direct-binary systemd layout (`/opt/scavium-faucet/bin/scavium-faucet`). Pre-migration SQLite and binary backup recorded; rollback material exists per migration output. No production environment candidate was applied.
- Production environment and Phase 30 candidate contain identical **sets of 40 variable names**. Equality of names does not prove value compatibility, presence of optional new flags, or correct effective configuration.
- Active configuration values shown: `CHAIN_ID=1987374788`, `MODE=active`, `DRY_RUN=false`, `WORKER_ENABLED=true`, `WATCHER_ENABLED=true`, `ABUSE_ENFORCEMENT_ENABLED=true`, `ABUSE_HONEYPOT_ENABLED=false`, `CAPTCHA_PROVIDER=disabled`.
- HTTPS certificate renewed; public `/`, `/health`, `/ready`, `/api/v1/status` return 200; `/.env`, `/.env.local`, `/.git/config` return 404 after nginx rule change. Earlier 200s in Go logs preceded nginx filtering and were previously identified as HTML fallback, not proof of file exposure.
- SCAVIUM Wallet has not yet been updated to this Faucet API; wallet end-to-end acceptance is pending.

## Independent local verification

| Check | Result | Interpretation |
| --- | --- | --- |
| ZIP integrity (`unzip -t`) | PASS | Archive is readable |
| Go formatting (`gofmt -l cmd/scavium-faucet`) | PASS | No reported unformatted Go files |
| Shell parsing (`bash -n scripts/*.sh`) | PASS | Shell scripts parsed successfully |
| `go test ./cmd/scavium-faucet/...` | BLOCKED | Local Go 1.23.2 attempts Go 1.24 toolchain download; network DNS unavailable. **Not a test failure or test pass** |
| `go test -count=1 ./...` | NOT RUN | Requires Go 1.24 and dependencies |
| `go test -race -count=1 ./cmd/scavium-faucet/...` | NOT RUN | Requires Go 1.24 and dependencies |
| Trusted SCAVIUM RPC / real ERC20 contract acceptance | NOT VERIFIED | Requires controlled external chain test environment |
| Wallet ↔ Faucet end-to-end | BLOCKED | Wallet update outstanding |

## PhaseX scope and audit matrix

| Scope | Source evidence | Independent disposition |
| --- | --- | --- |
| X.1 roadmap | PhaseX roadmap present | Documentation present; historical implementation not independently re-executed |
| X.2 admin UI | Roadmap describes `/admin/`; frontend package/tests present | Source inventory present; runtime flows not independently accepted |
| X.3 dynamic catalog | `010_phasex_dynamic_tokens.sql`, admin/store code and tests present | Code/test inventory present; migration and rollback tests not independently run |
| X.4 wallet registration | HTTP/admin/SQLite authority paths and tests present | Code/test inventory present; wallet and live chain acceptance pending |
| X.5 owner campaigns | Roadmap and admin/HTTP test packages present | Authorization/concurrency tests not independently run |
| X.6 hardening | Security docs, audit tests, verification script present | Partial static checks passed; full suite pending |
| X.7 on-chain authority | Detailed 35+ iteration log; impl24 release gates explicitly listed | **Not closed**: trusted RPC scenarios, opt-in/rollback operator acceptance, and independent Go test reproduction missing |

## Critical policy and unresolved release gates

`phasex7-onchain-authority.md` explicitly requires leaving `SCAVIUM_FAUCET_TOKEN_AUTO_APPROVE=false` until trusted RPC and operational release gates are evidenced. The 40-name comparison does **not** include this flag; its effective value and default must be verified against the deployed binary before enabling any automatic authority path. Do not assume that a missing env declaration implies safe behavior without checking code and runtime.

Required before functional sign-off:

1. Run `bash scripts/verify-scavium-faucet-phasex7.sh` with Go 1.24+ in a trusted build environment; preserve full stdout/stderr and exit status.
2. Run live trusted-RPC acceptance for positive owner/role authority, wrong chain, stale evidence, RPC timeout, transfer/revocation, and verification/activation concurrency. Avoid exposing signing keys or real admin tokens in logs.
3. Validate default-off and explicit opt-in behavior, operator rollback, transactional SQLite/audit failure handling, and admin/owner authorization.
4. Cross-check the source implementation, API/OpenAPI, documentation, migration, config defaults and effective production settings; mark every requirement PASS/FAIL/BLOCKED with concrete path:line and test evidence.
5. After Wallet implementation, execute real wallet challenge/proof, registration, owner campaign and token claim flows against Testnet.

**Current decision:** deployed and smoke-tested, but PhaseX implementation completeness is **not independently certified**. No production config or automatic approval changes are authorized by this checkpoint.

# PhaseX / implementation 26 — iteration 830: status and acceptance gate

Date: 2026-11-17. Base: complete 827 plus cumulative 828–829. This file is an engineering status record, not a production certificate.

## Baseline and evidence

- Implementation remains **26**. Iteration 830 is a **cumulative partial patch** relative to the complete 827 ZIP; it includes 828 and 829.
- User-reported Go 1.24.13 full and race suites passed at 827. They do not validate new tests from 828–830.
- Local authoring environment provides Go 1.23.2; module declares Go 1.24.0. No Go 1.24 compile, race suite or chain-backed E2E was completed here.
- Historical progress estimates: PhaseX 82%, X.5 97%. These are not per-subphase acceptance scores; do not interpolate or increment without evidence.

## PhaseX status, scope and remaining acceptance

| Track | Existing baseline according to phasex-extensions-roadmap.md | Acceptance still open |
| --- | --- | --- |
| X.1 | Roadmap and docs cross-links | Trace requirement -> handler/store -> test -> API/docs; reconcile historical vs current claims |
| X.2 | Private `/admin/` UI and bearer-protected APIs | Auth/error/JSON/content-type matrix; secret exposure and browser session handling; operator UI acceptance |
| X.3 | Dynamic SQLite tokens and config-token precedence | Migration and rollback, collision handling, disabled-token enforcement, SQLite/fallback parity, concurrent mutations |
| X.4 | Wallet challenge-backed token registration and admin review | Challenge single-use/expiry/replay, identity and ownership claims, rate limiting, admin review consistency |
| X.5 | Wallet owner campaign APIs, budget and recovery hardening | Owner isolation, budgets, transactional rollback, EVM controlled-chain reorg/finality, crash/restart, fencing, multiprocess no-double-payout |
| X.6 | Audit durability and transactional corrections | OpenAPI/API docs parity, failure codes, cross-cutting rollback, metrics and runbook verification |
| X.7 | On-chain ERC20 authority checks described by implementation audit | Contract/proxy/role/EIP-1271 coverage, stale authority/revalidation, production RPC acceptance |

The permanent PhaseX track cannot be declared globally closed solely by closing the initial extension set.

## X.5 recovery acceptance matrix

| Risk | Mock coverage | Required next independent evidence |
| --- | --- | --- |
| Receipt payload drift | 828 single claim; 830 batch (unvalidated) | Controlled chain with actual receipts and changes in canonicality |
| Missing/error RPC and canonical header | 829 single/batch (unvalidated) | Network fault injection with real JSON-RPC endpoint |
| Reorg and finality regression | Existing 817 and 829 mocks | Local EVM devnet with reproducible reorg and head regression |
| Crash/restart during SQLite commit | Prior test history; not certified end-to-end | Kill process at defined persistence boundaries, restart and reconcile |
| Lease/fence and multiple processes | Prior tests including 446 | Independent OS processes and SQLite files under contention |
| No duplicate payout/nonce reuse | Unit and mocked recovery invariants | Real signed transaction, restart/reconcile, chain and DB accounting |

## Acceptance commands on Go >= 1.24

```bash
go version
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFencedRecovery(828|829|830)' -timeout 900s
go test -count=1 ./... -timeout 900s
go test -race -count=1 ./... -timeout 900s
```

Tests passing does not certify the EVM scenarios in the final column. Use an isolated devnet; never induce a reorg against production or rebroadcast uncertain payments.

## Release decision

**Do not apply 830 to the user-validated baseline yet**: the cumulative patch contains unexecuted tests and lacks Go 1.24 and chain-backed acceptance. No production logic was modified in 828–830. Once tests pass, review whether to apply the cumulative test/documentation patch; production acceptance remains separately gated.

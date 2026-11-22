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

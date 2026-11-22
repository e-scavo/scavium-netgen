# SCAVIUM Faucet Impl26 — iterations 1677–1680

Baseline: complete 1619 plus cumulative differential 1620–1676. This handoff is additive; do not apply yet.

- **1677:** `RecoverReceivedClaims` uses one `recoveryNow` timestamp for both validation and all resulting `updated_at` writes. Regression `TestRecovery1677BatchUsesSingleTransitionInstant` PASS.
- **1678:** reproduced before fix: received rows with `amount_wei` equal to `0`, `-1`, or nonnumeric text were promoted to `queued`, even when only one candidate was requested. Recovery now validates canonical, strictly positive decimal amounts across all received rows before any mutation. Regression `TestRecovery1678RejectsInvalidAmountAtomically` PASS.
- **1679:** reproduced before fix: a received row with negative `retry_count` was promoted. Recovery now rejects negative retry counts before mutation. Regression `TestRecovery1679RejectsNegativeRetryCountAtomically` PASS.
- **1680:** expanded amount regression to noncanonical `001`, `+1`, and leading whitespace. Focalized recovery/dequeue tests normal PASS and race PASS (two repeated runs of focalized suite).

## Limits and outstanding work

No global `go test ./...` or full SQLite suite was completed in this tranche. Real EVM integration, finality/reorg, fencing multiprocess, and full acceptance remain pending. Contract evidence remains last confirmed 42/46 individual witnesses; no integral certification. Functional progress estimate remains historical 82% / 18% and is not a measurement. No Git/deploy/real funds actions performed.

# Implementation 26 — iterations 2104–2105

- 2104: New SQLite integration regression `TestPrepare2104RestartPreservesSignedJournal` verifies a signed preparation remains exclusive after the original SQLite handle closes and a new process-style handle reopens the same file. The durable journal must contain exactly one matching claim/hash/nonce row.
- 2105: Added reproducible offline runner `scripts/verify-impl26-iter2105-restart.sh` for the restart regression and historical two-connection contention/barrier regressions, normal and race.
- Evidence: focused SQLite race PASS; complete `internal/chain` and `internal/faucet` normal suites PASS.
- No production behavior changed in this block. This evidence does not certify X.7, finality/reorg, full multiprocess lifecycle or formal E2E; 0/46 certified. Historic 82% estimate unchanged. NO APLICAR.

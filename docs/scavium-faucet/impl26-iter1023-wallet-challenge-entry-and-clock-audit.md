# Implementation 26 / Iteration 1023 — Wallet challenge entry and consumption clock

## Productive changes

1. `CreateWalletChallenge` and `ConsumeWalletChallenge` reject typed-nil SQLite stores, nil contexts and pre-canceled contexts before accessing `database/sql`. `GetWalletChallenge` also checks cancellation after its read, prior to returning positive challenge evidence.
2. Standalone `ConsumeWalletChallenge` records the actual UTC server time in `consumed_at`, not a caller-provided timestamp. Its conditional expiry UPDATE uses the same actual time. The caller timestamp still participates in the existing initial validation, so older and future-dated callers cannot bypass the original constraint.

## Validation

- Five repetitions of new and historical wallet challenge regressions: PASS.
- Two repetitions of related challenge/claim/registration regressions: PASS.
- Focal SQLite race detector: PASS.
- Complete `chain`, `faucet`, `httpapi` package tests: PASS.
- Faucet binary build: PASS.
- Full SQLite and global test suites: not certified in this iteration.
- EVM network testing: intentionally deferred.

## Open issues

Continue PhaseX.7 authority/activation role and proxy contracts, SQLite multiprocess recovery and finality, and acceptance matrix X.1–X.7. Historic global PhaseX estimate remains 82% complete / 18% pending, not independently remeasured.

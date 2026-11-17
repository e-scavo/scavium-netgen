# PhaseX / implementation 26 / iteration 907

Base: complete iteration 904 with differential 905 and differential 906 applied in order. This iteration is a differential over 906, not a replacement for 905 or 906.

## New coverage

`TestRecovery907AdversarialReceiptMatrix` uses five independent SQLite databases, physically reopens each database, and subjects the durable signed transaction to an inconsistent RPC response: wrong chain ID, wrong transaction hash, noncanonical block hash, future receipt height, or missing canonical header. Every case requires fail-closed preflight, one unresolved signed attempt, zero confirmation proofs, zero rebroadcasts, and successful fence release.

`verify-impl26-iter907.sh` runs 905-907 targeted acceptance and race repetitions, then the complete inherited 906 chain.

## Verification performed in packaging environment

- `gofmt` applied to new test file.
- `bash -n` passed on new script.
- Go execution blocked: available Go is 1.23.2 while go.mod requires >=1.24.0. No Go PASS is claimed for iteration 907.
- ZIP archive CRC checked at packaging.

## Remaining gates

- User execution of 905/906/907 Go and race suites; any failure requires correction before development acceptance.
- Controlled local EVM node tests, injected process termination after durable signature and before send, ambiguous RPC, chain reorganization, canonical finality, multi-process lease transfer, rollback, idempotency and no double payout.
- X.1/X.2/X.3/X.4/X.6/X.7 functional acceptance and documentation parity.

Historical estimates unchanged: X.5 97%, PhaseX 82%. These are not certified percentages.

Recommendation: do not apply iteration 907 as a closed general acceptance block yet; use in development only if deliberately testing this partial coverage. No production deployment.

# Implementation 26 — iteration 1022 — wallet challenge read authority

## Productive change

`GetWalletChallenge` previously accepted an expired challenge when a caller supplied a historical `now` value. Its validity check now requires both the caller time and the actual current UTC time to precede the durable expiry. A nil store, nil context, or cancelled context fails closed without reading SQLite.

## Regression coverage

`wallet_challenge_read_guard_iter1022_test.go` tests expired challenges with historical caller clocks, non-mutating rejection, fresh challenges, future caller clocks, nil store/context, and cancellation. Compatibility includes 1021 consumption and historical registration rollback.

## Local verification

- Focused regression and compatibility tests: PASS, five repetitions.
- Wider related SQLite tests: PASS, two repetitions.
- Complete chain, faucet, httpapi packages: PASS.
- Focused SQLite race detector: PASS.
- Faucet binary build: PASS.
- Full SQLite and global suites: NOT RUN, not certified.
- Real EVM integration: deferred by project policy.

## Open items

Acceptance of X.1–X.7, complete multiprocess recovery/finality tests, authority transitions and proxy policies, and full normal/race suites remain open. Historic overall PhaseX estimate stays 82% complete / 18% pending; this is not a newly measured figure.

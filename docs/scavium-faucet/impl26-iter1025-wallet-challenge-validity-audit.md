# Impl26 iteration 1025 — Wallet challenge validity

## Productive change

`GetWalletChallenge` and `ConsumeWalletChallenge` now share a fail-closed validity predicate. Both reject malformed persisted challenge identity, nonce, message, address, invalid created/expiry interval, future-created challenges, and caller/server timestamps outside the interval. A caller-provided future timestamp cannot authorize a challenge that has not yet been created according to the server clock. No schema or Go module changes.

## Regression and scope

`TestWalletChallenge1025RejectsFutureCreationAndMalformedPersistedRows` exercises future-created challenges with caller clocks before/after creation; malformed nonce, message, inverted persisted timestamps; recovery to a valid row; successful read/consume. Existing challenge, registration and claim tests are exercised by the verification script.

## Pending

This is not complete PhaseX acceptance. Full SQLite/global suites, process-level restart/finality tests, X.7 policy/proxy authority and all X.1–X.7 acceptance remain outstanding. Real EVM tests remain deferred. Percentages are unchanged historical estimates (PhaseX global 82%).

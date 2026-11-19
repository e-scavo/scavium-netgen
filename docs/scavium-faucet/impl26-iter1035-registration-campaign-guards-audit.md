# Implementation 26 — Iteration 1035: registration and campaign transactional guards

Baseline: complete 1004 plus cumulative 1034. This is a cumulative patch, not a new implementation.

## Productive changes

1. Registration review rejects empty reviewing actor and zero timestamp before beginning a transaction. A canceled context is rejected before opening the transaction and rechecked before committing the decision, token insertion, and audit.
2. All four campaign creation and update paths (audited and direct) include SQLite-time expiration checks for enabled campaigns, in addition to pre-write validation. SQLite `julianday` is used to avoid comparing RFC3339 strings lexically.
3. Added focused regressions for invalid review provenance, canceled context, and activation of an expired campaign through multiple routes.

## Validation

- Focused SQLite tests, five repetitions: PASS.
- chain, faucet, httpapi packages: PASS.
- Full SQLite suite: attempted but execution timed out; NOT certified.
- Global suite and full race suite: NOT certified.

## Remaining

Full X.7 authority/activation transitions, multi-process recovery, signed journal/finality concurrency, X.1-X.7 acceptance and global tests. No real EVM tests performed.

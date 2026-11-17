# PhaseX implementation 26 / incremental 873 — signed journal identity

Base: full ZIP 864 plus cumulative partial incrementals 865–872. Delivery: cumulative partial 865–873 relative to full 864.

## Adversarial audit passes
1. Inspected signed preparation, historic claim replay and historical nonce reuse gates.
2. Identified that a resolved journal row with malformed sender, chain ID or nonce could evade equality-based historical nonce checks.
3. Added an in-transaction fail-closed historical identity check before any new signed attempt is persisted.
4. Added table-driven regressions for malformed sender, whitespace, noninteger chain and nonce, asserting no journal mutation.
5. Rechecked formatting, Bash syntax, packaging and diff scope. Go execution requires the user's Go >=1.24 environment.

## Remaining P0
Validate cumulative suites, review chain/nonce identity under corruption and SQLite affinity, recovery/fencing, crash/restart, RPC ambiguity, reorg/finality and double-payout invariants. E2E blockchain remains deferred.

Do not apply in production before acceptance. Implementation number remains 26.

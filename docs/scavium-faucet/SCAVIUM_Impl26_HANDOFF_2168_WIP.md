# SCAVIUM Faucet impl26 — WIP cut 2168

Applied base: full 2136. Cumulative differential: 2137–2168. **DO NOT APPLY** until integration approval.

New 2167: expired reconciliation token cannot regain authority via renewed durable expiry; commit-time expiry rechecked.

New 2168: regression fixture corrected to respect previously enforced future-token restriction.

Tests: targeted reconciliation tests PASS, go vet sqlite PASS, offline Go 1.23.2. Global/race and real blockchain/wallet deferred.

Remaining: X.7 cross-process fencing/handoff/revocation; crash recovery and uncertain payments; signed journal; SQLite concurrency and rollback; memory parity; 46 E2E contracts; API/config; final docs. Estimate remains 82% implemented, 18% remaining; not formally measured.

Continue at 2169, prioritizing substantive X.7 and recovery changes; preserve cumulative audit and differential packaging against 2136.

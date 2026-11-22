# PhaseX / Impl26 — iterations 1709–1710

Baseline: complete 1619 plus cumulative differential 1620–1708. Output remains cumulative relative to 1619; do not apply yet.

## 1709: unsigned sending inventory chronology

`ListStuckSending` previously checked `updated_at < created_at` but did not reject future `created_at` or `updated_at`. A future update could be silently skipped by the cutoff and therefore disappear from the operator's unsigned recovery inventory. A future creation with an old update would be rejected by inversion, but future creation and update together could also disappear. Both timestamps are now compared against one captured inventory instant, before age filtering and pagination. Zero instants are rejected.

Regression `TestStuckSending1709RejectsFutureChronologyGlobally` covers future creation, future update, malformed creation and malformed update with a healthy peer and a page limit of one. Parsing failures are expected to return their original error; no partial results may be returned.

## 1710: compatibility and offline verification

- Focused unsigned sending inventory and historical regression selection: PASS.
- `-race -count=2` for the inventory tests and 1705/1706 watcher chronology: PASS.
- Normal `config`, `chain`, and `frontend` package suites: PASS.
- Full SQLite suite, global normal/race suite, and offline 1576 acceptance: NOT certified in this iteration.

## Outstanding

Do not mistake these inventory safeguards for end-to-end multiprocess fencing, on-chain finality/reorg, SQLite/in-memory parity, or full PhaseX acceptance. Remaining test evidence: historical estimate 42/46 individual witnesses, not re-audited here. Next priority is broader integrated verification and the other unsigned recovery invariants.

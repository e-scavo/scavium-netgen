# Impl26 iterations 1980–1982: recovery storage integrity

Baseline: complete iteration 1955 plus cumulative differential 1956–1979.

- 1980: reject non-TEXT SQLite `id` and `reason` across all unsigned `sending` reservations, including rows outside LIMIT.
- 1981: reject a non-TEXT `status` that casts to `sending`, because SQLite's type-sensitive `status = 'sending'` predicate otherwise hides the row from recovery.
- 1982: validate detection across committed writes from a separate connection and recovery after repair.

All changes are confined to read-only `ListStuckSending` checks and tests; no transaction broadcasting or payout authorization is changed.

Validation: Go 1.23.2, offline GOMODCACHE; focal `TestStuckSending(198[012]|197[589])` PASS; `TestStuckSending` PASS. Full Go suite and race suite not executed in this cut. No live chain E2E certification.

# PhaseX impl26 — iterations 1662–1664: process-crash SQLite recovery

Baseline: complete 1619 with cumulative incremental 1620–1661. All tests are offline, Go 1.23.2 compatible.

## 1662 — SIGKILL while SQLite transaction is uncommitted

An OS child process opens a real SQLite transaction, creates and writes a test-only table, signals that its write is pending (without committing), then blocks. The parent kills it with SIGKILL, opens the database from another process, verifies the uncommitted table is absent, and creates/replays a real faucet claim. This establishes SQLite journal recovery and post-crash claim admission. It does **not** inject a crash inside the production claim admission SQL transaction or exercise RPC transaction broadcasts.

## 1663 — SIGKILL after daily budget commit

The existing process helper now supports remaining alive after a budget-admission commit. A parent kills it and independently attempts a different idempotency key with the same daily budget. The successor must be denied. This establishes persistence of the budget accounting across a killed process, not distributed fencing guarantees.

## 1664 — verification

- `go test -count=2 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter166[123]|TestIter1659|TestIter1660'`: PASS.
- Same command with `-race -timeout=150s`: PASS (two repetitions).
- `python3 scripts/verify-impl26-iter1461-contract-evidence.py --output ...`: PASS; 42/46 individually witnessed, four without individual witnesses, zero fully certified.

No production runtime files changed in 1662–1664. Still pending: crash during production claim transaction, worker leases/fencing takeover, on-chain finality/reorg, global normal/race and offline acceptance 1576. No real EVM calls were made.

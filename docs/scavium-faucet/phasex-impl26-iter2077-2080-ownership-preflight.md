# Iter2077-2080 — Live ownership preflight before watcher inventory reads

- **2077:** `watchReceipts` now checks cancellation and live ownership before reading pending SQLite inventory. Previously, ownership was checked only after the store read. This does not substitute for the existing check after the read or before terminal persistence.
- **2078:** `reconcileStuck` performs the same pre-read cancellation/ownership checks before diagnostic inventory access.
- **2079:** `watcher_ownership_preflight_iter2079_test.go` verifies four scenarios: revoked lease and canceled context, each for pending and stuck inventory. An instrumented store proves no inventory read occurred; all PASS. Full `internal/chain` suite PASS; full `internal/chain` and `internal/faucet` race suites PASS.
- **2080:** All Go packages except `internal/store/sqlite` PASS (`impl26-iter2080-nonsqlite.log` in local verification environment). SQLite complete suite and repo-wide race not repeated.

## Scope and limits

Production change: only `internal/chain/watcher.go`. This is a fail-closed preflight hardening of multiprocess fencing, not an end-to-end certification of the ownership lease, finality, or X.7. The underlying lease guard must be correctly installed by the application. Historical SQLite batch evidence is from iter2049 and is not claimed for this code tree.

**Decision:** do not apply until broader subsystem acceptance.

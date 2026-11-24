# SCAVIUM Faucet — Impl26 handoff iter2314

Applied baseline: **2242**. Cumulative incremental: **2243–2314**. **NO APLICAR TODAVÍA**.

## Completed
- 2312: production signed-journal prepare committed in child; process exits before RPC; restart preserves hash and signed bytes.
- 2313: restart refuses a different payout and a same-claim reprepare while unresolved signed evidence remains.
- 2314: exact-hash Ack resolves the durable journal and writes exactly one transfer; duplicate Ack and signing an already paid claim rejected.
- New integration test `journal_prepare_restart_iter2312_test.go`. Normal and race PASS, including selected recovery and SIGKILL regressions. No production code changed.

## Next
- 2315+: integrate ambiguous RPC receipt, canonical/finality verification and recovery authority with actual process boundaries. Compare SQLite and in-memory semantics, then full X.1–X.7 acceptance and snapshot benchmarks. Avoid repetitive Ack-only scenarios; fix production code when an invariant fails.
- No real blockchain/Wallet E2E or full-suite certification performed. Historical progress estimate 82% complete, 18% pending, not independently recalculated.

## Offline Go
Go >= 1.23.2; GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GOMODCACHE from `scavium-go123-dependencies-impl26-v2.zip` (166 modules). Do not downgrade go.mod.

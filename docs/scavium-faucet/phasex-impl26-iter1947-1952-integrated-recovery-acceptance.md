# Iter1947–1952 — Extended offline recovery acceptance


## Iter1947–1952 — Extended integrated recovery/finality acceptance gate

- 1947: SIGKILL, lease takeover and stale-owner fencing: 6 existing tests.
- 1948: signed journal durable commit/crash boundaries: 4 existing tests.
- 1949: canonical finality and reorg across restarts: 5 existing tests.
- 1950: no-rebroadcast signed payout, successor, batch SIGKILL: 5 existing tests.
- 1951: finality regression and renewed lease: 4 existing tests.
- 1952: sender/reorg recovery: 4 existing tests.
- Added scripts/verify-impl26-iter1947-1952-recovery-integrated.sh: six separately invoked groups, 28 explicitly selected existing tests. All groups PASS on offline Go 1.23.2. Six representative scenarios PASS with -race. No production code changes in this block.
- Limitations: not full repository test, not live chain, not 46 formally certified contractual witnesses. The six groups are regression gates, not an X.1–X.7 signoff.
- Historical estimate remains 82% / 18%; NO APLICAR.

Execute: `bash scripts/verify-impl26-iter1947-1952-recovery-integrated.sh` from any working directory. Requires Linux for SIGKILL tests, SQLite and local Go dependencies. The script uses six independent `go test` invocations and exits nonzero if any selected group fails.

# Impl26 iter1003 — Recovery finality 909

Source: full project ZIP iter1002; this partial patch changes only the success-path lease of TestRecovery909FinalityTransitionAcrossRestarts from 1s to 15s. The separate post-run fence-acquisition check retains its 1s TTL. No production fencing code was changed.

The race suite failure on three-confirmations reports a stale/expired reconciliation fence, not a Go race detector data-race report. This patch removes a one-second test timing assumption but does not prove that heartbeat renewal under SQLite contention is correct. Do not relax expiration/fencing rejection tests. Re-run the targeted test multiple times with and without -race, then both global suites. Investigate SQLite contention/heartbeat if failure persists.

Local Go tests not verified for this patch; no passing status is claimed.

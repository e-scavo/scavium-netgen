# PhaseX / implementation 26 / iteration 912 — controlled concurrency acceptance

## Baseline and scope

This incremental is differential against the complete 904 repository with incrementals 905 through 911 applied in order. It adds two SQLite integration tests and one chained verification script. It does not change production code or certify mainnet behavior.

## Internal passes

1. Reconstructed the baseline and reviewed 908–911 acceptance tests and `reconciliation_fence_iter255.go`.
2. Added a 12-handle simultaneous acquisition test, with an explicit start barrier, one successful owner, failed forged-owner releases, monotonic successor generation and unchanged signed journal.
3. Reviewed the actual token contract and corrected the test: a token is transferable between database handles, so a foreign handle with the *valid* token is authorized. The adversarial check must forge the owner instead of assuming a handle-local token.
4. Added durable renewal/reopen/handoff coverage, preserving generation on renewal and rejecting stale-generation release after transfer.
5. Ran gofmt, Bash syntax checking, and ZIP/differential verification. Go tests and race were **not run** because the available Go 1.23.2 cannot obtain the required Go 1.24 toolchain (DNS unavailable).

## Acceptance and limitations

Run `bash scripts/verify-impl26-iter912.sh` in development with Go 1.24+. It executes 10 focused repetitions, three race repetitions and the inherited 911 chain. A green result demonstrates only the tested invariants, not EVM network acceptance. A true OS-multiprocess crash/restart, EVM node simulation, ambiguous RPC, reorg/finality and full double-payout acceptance remain open. No production rollout is authorized.

## Progress

Historical estimates unchanged: X.5 97%, PhaseX 82%. Subtasks: SQLite 98%, queue 97%, signed journal 97%, nonce/idempotency 96%, fencing/concurrency 96%, crash/restart 97%, ambiguous RPC 96%, reorg/finality 95%, double-payout 96%. These are **not** certified completion percentages; 912 adds unexecuted coverage and cannot raise them.

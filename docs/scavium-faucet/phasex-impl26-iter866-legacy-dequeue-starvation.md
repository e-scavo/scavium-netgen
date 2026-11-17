# PhaseX implementation 26 — incremental 866

Base: full repository ZIP with incremental 864 applied, plus partial 865.
This patch is **cumulative over 864** and includes changes from 865 and 866.

The legacy SQLite `DequeueBatch` uses a single active sending lane. Iter865
introduced a precise Go schedule check but returned an error if SQLite's
millisecond `julianday` rounded a future retry into the eligible set. Iter866
eliminates the premature head-of-line failure by scanning queued candidates
in deterministic creation order, skipping future schedules using Go precision,
and reserving only the first eligible claim. It removes the SQL time eligibility
filter to avoid losing precision before the Go check.

This patch is for development verification only until the user executes
`scripts/verify-impl26-iter866.sh` with Go 1.24+ (30 targeted repetitions,
vet, full suite, race). No production deployment, `.env` changes, commits or
real-chain E2E validation were performed.

Remaining P0: adversarial end-to-end review of signed transaction journal,
nonce, fencing, crash/restart, reorg/finality and double-payout invariants.

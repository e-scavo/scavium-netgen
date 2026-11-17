# PhaseX / Implementation 26 / Iter891 — atomic confirmation failure injection

Baseline: full implementation 26 ZIP 864, cumulative overlay 865–891. No implementation renumbering.

`TestRecovery891AtomicRollbackAndPhysicalRestart` injects SQLite `RAISE(ABORT)` failures at four successive write boundaries of `ResolveConfirmedSignedAttemptFenced`: confirmation proof insertion, request status transition, confirmed transaction insertion, and signed journal resolution. Each subtest exercises the complete two-inspection RPC recovery, checks rollback leaves the claim sending and without a proof, physically closes/reopens the database, retries the **same** signed transaction hash, and requires exactly one confirmation proof, zero unresolved journal rows and zero new broadcasts.

This specifically targets transaction atomicity after a successful canonical receipt, rather than merely validating individual journal fields. The trigger is removed before retry, and fence ownership is released and reacquired by a new owner. The tests are new and **have not been executed** in the available Go 1.23.2 environment (project requires Go >=1.24); `gofmt`, Bash syntax and ZIP integrity are structural checks only.

Remaining acceptance: run Go 1.24+ suite and race, analyze any failures, inject process termination/SQLite IO faults at WAL commit boundaries, cross-process lease expiry and ambiguous RPC, reorg/finality and real-chain E2E. Do not recommend applying until a broader P0 block is verified. Historical estimates remain X.5 97% and PhaseX 82%, not acceptance figures.

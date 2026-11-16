# PhaseX implementation 26 — incremental 621

## Internal iterations

- **619:** Watcher validates the complete pending batch before any receipt RPC: nonempty claim ID, nonzero transaction hash, unique claim ID and unique hash. Ambiguous durable inventory is a fail-stop condition, never silently finalized.
- **620:** Watcher validates stuck-reservation batch identity and rechecks live ownership immediately after both store reads, before RPC/diagnostic processing.
- **621:** Added focused regression tests, corrected an older test fixture which intentionally reused a hash while testing an unrelated persistence error, and consolidated cumulative patch.

## Scope and limitations

This is an additional in-process guard, not a replacement for database constraints or a distributed signer lease. It checks only the current batch; duplicates across pages are not guaranteed to be detected. It does not requeue, rebroadcast, reuse a nonce, or mark an ambiguous payment terminal. Race, build, EVM acceptance and Go tests still require Go >=1.24.

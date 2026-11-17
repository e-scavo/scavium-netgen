# PhaseX implementation 26 — internal incremental 872

Base: full ZIP 864 plus cumulative changes 865–871. Delivery: cumulative partial ZIP 865–872 relative to 864. Implementation number remains 26.

## Audit passes
1. Inspected the signed journal schema and preparation transaction, including the existing global unresolved-attempt barrier and per-claim resolved-history barrier.
2. Found that a resolved attempt belonging to another claim did not block reuse of the same `(chain_id, sender_address, nonce)`; this could overwrite or conflict with a historical payout.
3. Added a transactional, case-insensitive sender / chain / nonce history check before inserting signed bytes. This is fail-closed and does not delete or reinterpret historical records.
4. Added regression covering a resolved historical attempt with a different hash, case-insensitive sender, rejection without mutation, and distinct-nonce acceptance.
5. Rechecked gofmt, Bash syntax, archive layout, and cumulative overlay paths. Go 1.24+ acceptance is intentionally deferred to the user's environment.

## Remaining
Audit journal/reconciliation consistency, nonce management across workers and chains, crash/restart, reorg/finality, ambiguous RPC, and no-double-payout. E2E controlled chain deferred. No production application recommended.

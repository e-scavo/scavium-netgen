# PhaseX implementation 26 — incremental 850

Base: complete iteration 827, cumulative overlay 828–850. Never renumber implementation 26.

## Finding and fix

After iteration 849, administrative cancellation was idempotent, but administrative
retry could still requeue a rejected request cancelled by an administrator.
The non-audited and audited retry paths now atomically disallow rejected rows
whose trimmed reason is `cancelled by admin`. Other rejected requests remain
eligible, preserving existing retry behavior.

## Verification

New regression matrix covers seven status/reason cases through both entrypoints,
including spaced cancellation reasons, normal rejection, failure, and protected
sent/confirmed requests; checks state, reason and audit count.

Run `bash scripts/verify-impl26-iter850.sh` with Go 1.24 or later. This runtime
has Go 1.23.2; tests and vet are not certified. Operational chain acceptance
remains deferred. Do not recommend application until suite is validated.

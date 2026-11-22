# Impl26 1785–1788: atomic invitation consumption integrity

- 1785: `ConsumeInvitationCode` now enforces SQLite INTEGER storage for `uses`, `max_uses`, and `enabled`, nonnegative counters, and `uses < MaxInt64` within the same conditional UPDATE. This prevents malformed persisted values from being coerced by SQLite and prevents overflow for unlimited invitations (`max_uses=0`).
- 1786: regression tests cover eight corruption variants, no partial mutation, and the valid `MaxInt64-1` to `MaxInt64` boundary.
- 1787: two independent SQLite handles consuming a one-use invitation concurrently yield exactly one success and one exhaustion; the persisted counter remains one.
- 1788: focused normal/race regression and cumulative packaging. These checks do not substitute for full acceptance, finality/reorg, on-chain authority, or PhaseX contractual witnesses.

The guarded UPDATE remains atomic and preserves the existing `ErrNotFound` behavior for disabled, exhausted, missing, or malformed invitations. Existing rows are not automatically repaired: corruption is deliberately fail-closed pending operator intervention.

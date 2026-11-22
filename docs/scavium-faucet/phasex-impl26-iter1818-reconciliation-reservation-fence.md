# Impl26 iteration 1818 — reconciliation reservation fence precision

## Finding
The exclusive payout reservation previously checked the canonical reconciliation fence using `rejectLiveReconciliationFence356` in its SQLite transaction snapshot, then repeated the expiry test in the conditional UPDATE using `julianday(expires_at)>julianday('now')`. SQLite date rounding can contradict the nanosecond-precision Go validation near the expiry boundary.

## Change
Removed only the redundant SQL time comparison. The transaction-scoped Go check continues to validate generation, owner, physical types, canonical UTC timestamp and active lease. SQLite WAL read-to-write snapshot conflicts trigger a whole-transaction retry, including rechecking the fence. The UPDATE still enforces sending exclusivity and signed-journal blockers. No on-chain activity was performed.

## Evidence
`TestReservation1818CanonicalFenceExpiryAndExclusivePayout` exercises live fence rejection, expired canonical lease and sending-state exclusivity. Focused normal and race Go tests PASS for 1818 and selected 95/358/359/362 regressions. This is a targeted safety/availability correction, not a complete multi-process E2E certification.

## Status
Historical implementation estimate remains 82% / 18%; 0/46 formal E2E certificates. Full repository suite and real blockchain/Wallet remain pending. Do not apply this WIP alone.

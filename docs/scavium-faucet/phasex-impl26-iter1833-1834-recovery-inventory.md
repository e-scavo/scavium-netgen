# Iter1833–1834: Recovery inventory chronology and corruption rejection


## Iter1833–1834 — Recovery inventory authoritative chronology and corrupt-row refusal

- Iter1833: `ListStrandedSendingReservations` reads the full `sending` inventory in stable ID order, parses every timestamp as `time.RFC3339Nano`, and only then sorts with Go `time.Time.Before` plus claim-ID tie-break. SQLite date arithmetic is no longer used to determine recovery inventory order. The operation remains read-only and never authorizes rebroadcast.
- Iter1834: adversarial corrupt later timestamp rejects the entire inventory without returning a partial list or changing the valid sending claim.
- Offline focal Go 1.23.2 tests: `TestStrandedInventory1833ChronologyAndTieBreak`, `TestStrandedInventory1834CorruptLaterRowFailsClosed`, and recovery regressions 1807/1811/99 PASS, normal and `-race`.
- Full suite, integrated crossphase acceptance and real EVM/Wallet remain pending; 82%/18% historical estimate unchanged; NO APLICAR.

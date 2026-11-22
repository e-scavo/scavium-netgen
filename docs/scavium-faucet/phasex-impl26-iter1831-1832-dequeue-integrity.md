# Iterations 1831–1832: legacy payout dequeue integrity



## Iter1831–1832 — Legacy payout dequeue: authoritative chronology and fail-closed inventory

- Iter1831: `DequeueBatch` no longer orders queued rows using SQLite `julianday(created_at)`, which rounds at millisecond precision. Its existing Go full-inventory scan and nanosecond-precision comparison remain authoritative; the SQL scan now uses stable `ORDER BY id ASC`. No payout permission, transaction, fence, or journal constraint was relaxed.
- Iter1831 witness: `TestLegacyDequeue1831OldestAcrossSecondAndOffset` exercises RFC3339Nano timestamps straddling a second boundary, offsets and nanosecond ties. The oldest eligible claim is selected, and the others remain queued.
- Iter1832 witness: `TestLegacyDequeue1832MalformedLaterInventoryBlocksReservation` verifies a later corrupt queued record blocks the entire reservation without mutating an earlier eligible claim.
- Offline Go 1.23.2, module cache isolated: `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestLegacyDequeue183[12]|TestDequeue1053|TestLegacyDequeue866'` PASS (5 tests); same selection with `-race` PASS.
- Full SQLite suite, complete crossphase acceptance and real EVM/Wallet remain unverified/differed; no change to historical 82% / 18% estimate, no new contractual closure claimed. NO APLICAR.

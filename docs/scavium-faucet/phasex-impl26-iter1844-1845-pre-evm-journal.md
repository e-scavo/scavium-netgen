# Iter1844–1845 — Pre-EVM journal chronology


## Iter1844–1845 — Pre-EVM signed journal chronology fails closed

- Iter1844: `rejectNonCanonicalSignedTimestamps896` rejects parsed RFC3339Nano journal preparation/resolution with year < 2000. The parser accepts year zero; an impossible historical date must not be considered trusted recovery evidence.
- Iter1845: `inspectPayoutReservationBlockers` applies the same pre-EVM check within the reservation transaction before a queued claim can become `sending`.
- New `TestSignedJournal1844PreEVMTimestampsFailClosed` covers year zero and pre-EVM preparation, and year-zero resolution; existing 1828 chronology and 935 review tests PASS. Focused race PASS.
- This is a defensive correction, not an E2E contractual closure. Historical progress remains 82%/18%; multiprocess recovery, fencing, finality/reorg, on-chain authority X.7 and X.1–X.7 acceptance remain open. NO APLICAR.

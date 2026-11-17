# Implementation 26 — iteration 879: signed resolution chronology

The previous guard validated the syntax and storage class of `resolved_at` but did not reject an impossible chronological relationship with `prepared_at`. A signed journal record marked resolved before its preparation must not authorize a new payout.

`rejectMalformedSignedResolution878` now additionally rejects missing, malformed or noncanonical `prepared_at` on resolved rows, and `resolved_at` earlier than `prepared_at`. The check remains inside the signed preparation transaction and also runs in the startup unresolved counter. The existing function name is retained for compatibility.

Regression: `TestSignedResolution879ChronologyBlocksPreparationAndStartup` covers backwards chronology and invalid, empty and noncanonical preparation timestamps; each case checks both entrypoints and absence of a new journal row.

This is a targeted static change. Full Go 1.24+ test, race, RPC and blockchain E2E acceptance remain pending. Do not apply the cumulative patch yet.

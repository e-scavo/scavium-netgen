# PhaseX / Implementation 26 / Iteration 878

## Signed journal resolution evidence

A historical signed transaction whose `resolved_at` is non-NULL but malformed must not be considered reconciled. The signed preparation transaction now rejects non-text, blank, noncanonical exterior-whitespace, or SQLite-unparseable resolution timestamps before permitting another signature. Startup's unresolved-count check uses the same fail-closed gate. A corrupt resolved row must not silently reduce the unresolved count to zero.

Regression: `TestSignedResolution878CorruptHistoryBlocksPreparationAndStartup` covers four corruption modes, checks startup and preparation rejection and verifies no new journal row was persisted. This does not assert correctness of a valid-looking but fraudulent resolution timestamp, which still requires independent reconciliation authority and E2E validation.

Go 1.24+ and race acceptance pending. Script: `scripts/verify-impl26-iter878.sh`.

# Iteration 881 — resolved journal corruption blocks recovery reads

Implementation 26; cumulative over full ZIP 864, including increments 865–880.

The 878–879 resolution integrity barrier was enforced during preparation and startup counting, but not during `SignedTransactionAttempt` or bounded/full `ListUnresolvedSignedAttempts`. This allowed a corrupt *resolved* row to disappear from recovery reads while another unresolved attempt was inspected.

Both recovery read paths now invoke the same fail-closed resolution gate before returning journal evidence. Regression `TestSignedRecovery881RejectsCorruptResolvedHistoryAcrossReadPaths` covers invalid, chronologically impossible and wrong SQLite storage-class resolution values, with a distinct valid unresolved journal row. It checks listing, lookup, startup and read-only behavior.

The checks are sequential SQLite reads, not a shared snapshot; cross-process mutation consistency, RPC ambiguity, reorg/finality and E2E remain open. Go 1.24+ and race acceptance were not executed in this environment.

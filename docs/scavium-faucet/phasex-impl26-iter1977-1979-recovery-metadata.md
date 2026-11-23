# Impl26 iterations 1977–1979 — unsigned recovery metadata

The unsigned `sending` recovery inventory is fail-closed when SQLite metadata fields `token_id`, `token_symbol`, `campaign_id`, or `invitation_code` have non-TEXT storage classes, even if a driver could scan BLOB bytes into a Go string. This applies before pagination.

Regression coverage: `TestStuckSending1978RejectsBlobMetadataOutsidePage` (four fields, repair) and `TestStuckSending1979CommittedMetadataCorruptionCrossHandle` (cross-connection committed corruption and repair). Focused tests PASS using Go 1.23.2 with offline module cache. Full suite timed out; race and E2E not certified. No live chain operations.

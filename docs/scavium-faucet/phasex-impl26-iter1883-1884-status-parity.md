# Iter1883–1884 — Status cancellation parity


## Iter1883–1884 — Status cancellation parity (SQLite / memory)

- Iter1883 (production): PersistentReadService.Status now checks context cancellation before returning a successful status, matching InMemoryReadService.Status. Previously the persistent route ignored context.Context entirely.
- Iter1884: new direct parity test compares both public Status responses under identical injected clocks and confirms context.Canceled for both adapters. TestParity1883StatusAndCancellation and TestParity1881HistoryPaginationAndCancellation PASS; selected -race PASS.
- Unresolved: historical AddressHistory UpdatedAt mismatch remains; no timestamp rewriting or silent normalization was introduced. Full repo suite and acceptance X.1–X.7 not executed. Historical estimate 82% implemented /18% pending; NO APLICAR.

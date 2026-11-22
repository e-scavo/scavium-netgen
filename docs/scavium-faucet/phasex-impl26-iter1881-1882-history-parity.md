# Iter1881–1882 — History parity and cancellation


## Iter1881–1882 — SQLite/in-memory history parity and cancellation

- Iter1881: direct backend comparison of public AddressHistory pagination (first page, beyond end, default and negative limits), matching stable claim fields and cancellation behavior. The test exposed an unresolved UpdatedAt discrepancy: durable status transition stamps wall-clock update time while in-memory service retains injected clock. Explicitly excluded UpdatedAt from stable-field comparison and documented this parity debt rather than claiming full parity.
- Iter1882 (production): persistent AddressHistory now rechecks ctx.Err after converting the page and before returning success, matching in-memory cancellation semantics.
- Focused tests TestParity1881 and TestParity1635 PASS, including -race. Full repository suite and acceptance X.1–X.7 not executed. Historical 82%/18% estimate unchanged. NO APLICAR.

# Iter1896 — Clock contract and parity


## Iter1896 — Clock contract: public SQLite versus in-memory queue transition

- Added `TestParity1896WallClockQueueTransitionWindow` to compare both public CreateClaim adapters under a shared wall-clock fixture, assert durable queue transition lies within the real operation window, and preserve the in-memory injected clock.
- The durable queue timestamp is intentionally generated at SQLite enqueue, not by the service clock; this is necessary for recovery chronology and was independently protected by iterations 1893–1895. Exact UpdatedAt parity remains unresolved and must not be falsely certified.
- Verified: `go test ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/admin` PASS; focused parity `-race` PASS (3.267s). No production changes.
- Contractual X.1–X.7 acceptance, full repository suite and the four missing witnesses remain pending. Historical 82%/18% unchanged. NO APLICAR.

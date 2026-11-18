# Impl26 iter967–968 — signed batch preflight

Base: full iter945 plus cumulative incremental 946–966. This cumulative delivery retains all 946–966 changes.

## Productive change

`InspectDurableAttempts` now validates each eligible immutable signed transaction's binary envelope, hash, protected ChainID and recoverable sender signature **before the first RPC**. Per-claim errors remain isolated; malformed records cannot become confirmed and cannot trigger a provider call. This complements the existing per-item revalidation inside `InspectSignedAttempt` (no removal of existing checks).

## Validation

- Local `go test ./cmd/scavium-faucet/internal/chain -count=30`: PASS.
- Local race test of batch regressions 959–963 and 967–968, `-count=3`: PASS.
- Local `go vet ./cmd/scavium-faucet/internal/chain`: PASS.
- Go module download from shared offline dependency ZIP: PASS.
- Whole-repository tests and live EVM acceptance: NOT RUN. Real-node tests remain deferred by user instruction.

## Pending

Broader SQLite/worker integration, durable recovery and fencing, canonicality/finality acceptance, X.7 on-chain authority and X.1–X.7 acceptance matrix. Historical estimates unchanged: X.5 97%, PhaseX 82% (not objectively certified).

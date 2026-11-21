# PhaseX impl26 - iter1496-1498: catalog pagination safety

Base: cumulative 1495 (not applied by operator). These changes are cumulative and must be applied over the operator's 1471 checkout, not over 1495 separately.

## Productive change

The fallback `faucetTokenCatalogStore.ListFaucetTokens` paging path in `PersistentReadService.runtimeTokens` previously trusted a store to honor its offset. A faulty store returning the same full page indefinitely could cause an unbounded loop, hang request processing, and accumulate memory. The service now detects a full page with zero previously unseen dynamic token IDs and returns an explicit error (fail closed). It also checks cancellation before each page request. The preferred `fullEnabledTokenCatalogStore` snapshot path remains unchanged. No `go.mod`, `go.sum`, or database schema changes.

## Internal passes

- 1496: duplicate full-page no-progress guard and regression.
- 1497: canceled context pre-query guard and regression.
- 1498: cancellation between pages regression; confirms no second store query.

## Verified locally (Go 1.23.2, GOPROXY=off, GOSUMDB=off, GOTOOLCHAIN=local)

- `go test -count=1 ./cmd/scavium-faucet/internal/faucet`: PASS.
- `go test -race -count=1 ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/iputil ./cmd/scavium-faucet/internal/abuse`: PASS (before final 1498 test addition; final 1498 test passed without race).
- `go test -count=1 ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/config`: PASS.
- Full acceptance 1396 on cumulative 1498: NOT RUN.

## Remaining

Full PhaseX certification, browser-wallet, EVM integration, reorg/finality, recovery and full acceptance of cumulative state remain open. Overall 82% is a historical estimate, not recalculated from this change. 20/46 offline witnesses mapped and 0/46 fully certified as of baseline 1479.

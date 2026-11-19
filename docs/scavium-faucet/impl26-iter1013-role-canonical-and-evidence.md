# Impl26 iteration 1013 — role canonical consistency and evidence timestamp

Base: full iteration 1004 plus cumulative partial iteration 1012. This is a cumulative partial release, not a full repository.

## Changes

- Added regressions for stable and reorged AccessControl role verification, and Ownable-to-role fallback during a same-height canonical hash change.
- Changed positive authority evidence `VerifiedAt` assignment to occur **after** the final network, confirmation-depth and pinned-block-hash recheck, rather than before it. Rejections still return zero evidence.
- Clarified the comment describing the canonical hash recheck. This is a point-in-time check, not a guarantee against future reorgs or a substitute for live acceptance.

## Locally observed validation

- `go test -count=3 -timeout 180s ./cmd/scavium-faucet/internal/chain`: PASS.
- `go test -race -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain`: PASS.
- `go build ./cmd/scavium-faucet`: PASS (offline proxy used to hydrate missing modules first).
- `go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi`: PASS.
- `go test -count=1 -timeout 900s ./...`: INTERRUPTED by external execution limit, not PASS; output preserved locally for diagnosis.
- Live EVM tests: intentionally DEFERRED by user until all implementations are complete.

## Outstanding

X.7 complete role/proxy and activation acceptance; SQLite/worker/finality multiprocess and physical restart; X.1–X.6 acceptance matrix; full Go normal/race regression and eventual EVM integration. No production authorization. Historical global estimate remains 82% complete / 18% outstanding, not newly measured.

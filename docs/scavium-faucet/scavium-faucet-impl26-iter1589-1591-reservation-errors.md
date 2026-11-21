# Implementation 26 — iterations 1589–1591

Baseline: cumulative differential 1588, applied to full source tree 1471.

## Functional regression hardening

- 1589: Preserve `context.Canceled` alongside an independent adapter failure when dequeue returns already-reserved claims. Cleanup uses a bounded context detached from cancellation. Neither failure may be hidden.
- 1590: Verify that an error response with a reservation lacking a durable ID fails closed, does not send a payout, and reports the impossibility of releasing that reservation.
- 1591: Verify that cleanup attempts every distinct returned ID even after a release failure, preserving the original adapter error and the cleanup error.

## Validation evidence

- `go test -count=1 ./cmd/scavium-faucet/internal/worker`: PASS.
- `go test -race -count=1 ./cmd/scavium-faucet/internal/worker`: PASS.
- `go test -count=1 ./cmd/scavium-faucet/internal/faucet`: PASS.
- `go test -count=1 -timeout=900s ./...`: attempted, interrupted by execution timeout; NOT certified as PASS.
- Full PhaseX acceptance, SQLite complete in this specific pass, and complete race suite: NOT certified.

The 82% functional implementation estimate remains historical and unchanged. Do not apply the differential until more milestones have been accumulated and complete acceptance is established.

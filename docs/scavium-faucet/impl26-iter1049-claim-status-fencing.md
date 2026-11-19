# Implementation 26 / Iteration 1049 — legacy claim status transition fence

## Finding

`Store.UpdateClaimStatus` performed an unrestricted `UPDATE requests SET status=? WHERE id=?` and read the result after commit. Its public ClaimStore interface could therefore change an in-flight or terminal payout state without observing the reconciliation lease or the signed transaction journal. This is an unsafe alternate transition path independent of the dedicated worker/recovery state machines.

## Implemented

- Only an unsigned `received` or `queued` request can be rejected through this legacy interface. Other target states, terminal states, `sending` and any request with signed history are rejected without mutation.
- Live reconciliation lease and corrupt durable lease are checked in the same SQLite transaction as the conditional update. Two independent handles share the fence.
- The updated claim snapshot is read inside the transaction, prior to commit. Missing IDs retain `ErrNotFound`; context/store errors fail closed.
- Existing queued->rejected compatibility is preserved. Worker payout, signed journal and confirmation paths remain owned by their dedicated APIs.

## Verification

- New `claim_status_fence_iter1049_test.go` covers unsafe transitions, live fence, release, corruption, cross-handle lease, nil/cancelled contexts, terminal rejections, missing IDs, and sending-state immutability.
- Five targeted repetitions passed with offline Go dependencies; related queue/fence/admin tests passed; `chain`, `admin`, `httpapi`, `faucet` package suites passed.
- Full SQLite suite, full `go test ./...`, race and live EVM tests were not certified by this iteration.

## Next priorities

Complete full end-to-end multiprocess recovery and finality acceptance; audit remaining alternate state mutation paths; certify full SQLite/global/race tests. Do not treat these targeted tests as overall PhaseX acceptance.

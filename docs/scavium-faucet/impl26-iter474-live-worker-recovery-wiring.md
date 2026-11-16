# Implementation 26, cumulative iteration 474: live worker recovery wiring

## Iteration 472 — production worker gate

The production application now attaches `WithConfirmedRecovery422` to **live** workers. Every payout batch must first pass the canonical-receipt SQLite preflight with a renewable reconciliation fence. Dry-run workers remain unchanged. Failure stops the worker, which is supervised by the application (iteration 471).

## Iteration 473 — startup fence

After the existing startup journal checks, live startup additionally runs the same fenced preflight before enabling a worker. This closes the gap between startup checks and the first payout poll. The old startup checks are retained for compatibility and defense in depth. A failure aborts startup and closes the store/RPC client.

## Iteration 474 — binding tests and contract

The production callback requires a non-nil store, chain client, canonical-header capability and positive confirmation threshold. Each binding uses a random 128-bit lease owner, a three-second renewable lease and a bounded 1,000-attempt scan. Tests cover invalid binding, empty journal preflight and repeated successful passes without issuing an RPC call.

## Limitations and safety

- The callback is not a persistent lease held during broadcasting. Existing SQLite payout reservation barriers and signed-attempt journal rules remain the authority for send safety.
- Canonical RPC uncertainty, malformed evidence, unresolved attempts or lost fences must fail closed. No automatic rebroadcast or requeue was added.
- Tests and build could not be executed in this environment: Go 1.23.2 is installed but go.mod requires >=1.24.0.
- Run full `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s`, and live EVM restart/fault-injection tests before application.

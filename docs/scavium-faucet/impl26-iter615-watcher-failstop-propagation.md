# Implementation 26 — incremental 615: watcher fail-stop propagation

## Iteration 613: propagate ownership loss

`watchReceipts` now returns an error if live ownership fails within the receipt batch, and `Run` propagates it immediately. Previously, a guard failure before a terminal write returned from the batch but `Run` could continue to its next polling cycle. Existing receipt validation and RPC-error logging remain unchanged.

## Iteration 614: diagnostic batch ownership

`reconcileStuck` also returns ownership errors and rechecks ownership before logging each stuck reservation. This remains diagnostic-only: no requeue, rebroadcast, nonce reuse, or terminal state change is introduced.

## Iteration 615: deterministic regressions

Tests verify that loss during a receipt batch and during a stuck batch escapes `Run`, rather than waiting for the next poll. Tests have **not** been executed in the current container: Go 1.23.2 is installed, while go.mod requires Go >=1.24.0. Run `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` in a supported environment.

## Limits

Guard checks are not atomic with the subsequent SQLite commit. They cannot guarantee distributed exclusivity between hosts. Do not deploy live until full Go, race, crash/restart, and EVM acceptance testing passes.

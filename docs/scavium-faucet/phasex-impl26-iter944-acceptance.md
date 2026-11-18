# PhaseX / implementation 26 / iteration 944

## Scope

Integration regression using the actual `chain.EthSender.Send` and production
`sqlite.Store.PrepareSignedTransaction` in an independent child process.
The child exits inside the test RPC's `SendTransaction` after validating the
SQLite signed attempt. A new process connection verifies the persisted hash,
nonce and signed payload, rejects ambiguous RPC evidence, then confirms exactly
once using canonical receipt evidence. No recovery rebroadcast is permitted.

This is a real process termination, but the RPC client is a local test double;
it does **not** demonstrate acceptance by a live EVM node. No production logic
was changed. No complete PhaseX acceptance is claimed.

## Verification performed in authoring environment

- New SQLite integration regression and related recovery regression: PASS, 30 runs.
- New regression with Go race detector: PASS, 3 runs.
- `go vet` SQLite and chain: PASS.
- `go mod verify`: PASS.
- Go 1.23.2 with offline modules.

## Still open

- End-to-end real EVM node accepted-then-disconnected broadcast and restart.
- Real concurrent successor workers and reorganization/finality acceptance.
- Full repository `go test ./...`, full `go vet ./...`, and broader race suite
  must be executed in the target environment.

Run `bash scripts/verify-impl26-iter944.sh` after applying the incremental.

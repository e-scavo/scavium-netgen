# PhaseX / Implementation 26 / Iteration 943

## Scope

Added `TestSender943CrashInsideProductionSendAfterDurablePreparation` in `internal/chain`. A separate operating-system process calls the real `EthSender.Send`, with mandatory durable journal safety. A test-only file journal persists signed transaction bytes with `Sync` before the mock RPC `SendTransaction` boundary is entered. The mock verifies the persisted transaction hash and terminates the process with `os.Exit(0)` inside `SendTransaction`. The parent verifies persisted transaction identity, chain ID, nonce and the RPC-boundary witness. This proves real sender sequencing through abrupt process termination, not the production SQLite journal or actual RPC acceptance.

## Evidence

- 30 repetitions of 943 and 940 sender regressions: PASS.
- `go vet ./cmd/scavium-faucet/internal/chain`: PASS.
- `go mod verify`: PASS.
- Full project and race verification: require independent execution; not claimed here.

## Remaining

Production SQLite journal integration in the same subprocess, real RPC accept-before-disconnect crash, startup reconciliation and multi-process successor safety, reorg/finality and cross-phase acceptance.

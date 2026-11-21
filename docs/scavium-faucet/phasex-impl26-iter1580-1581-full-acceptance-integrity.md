# Impl26 1580–1581 — End-to-end acceptance snapshot and failure gates

Base: cumulative differential 1579 over full repository 1471. No user application requested.

## Iter1580

The full acceptance coordinator `scripts/verify-impl26-iter1576-resumable-full-acceptance.sh` now computes a repository/toolchain/package snapshot before the inventory, normal/race, and transversal stages, and compares it after every stage completes. The package-level snapshot alone was insufficient: source or Go configuration could change during the subsequent multiprocess/owner stages without invalidating the final success marker. A mismatch fails closed. The snapshot includes relevant source/fixture/script content, `go version`, selected Go build environment, and `go list ./...`.

The old success marker is now removed **after** acquiring the exclusive runner lock, preventing an unrelated contending invocation from deleting another runner's evidence.

## Iter1581

`verify-impl26-iter1580-acceptance-snapshot-test.py` checks source, scripts, package inventory, Go toolchain and environment changes. `verify-impl26-iter1581-full-acceptance-gate-test.py` runs the actual coordinator while stubbing expensive subcommands, covering successful completion, transversal failure and source snapshot change. A failed or interrupted run cannot leave a stale success marker.

## Validation / limitations

- PASS: snapshot adversarial test; full coordinator gate adversarial test; `bash -n` of coordinator.
- PASS: offline `go test -count=1 -timeout=240s ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/faucet` with Go 1.23.2.
- NOT CERTIFIED: complete normal/race SQLite and all packages, transversal and 1396 acceptance, external Wallet/EVM/finality.
- Historical estimate remains 82% implemented / 18% pending, 20/46 individually mapped offline witnesses, 26 unmapped. No new contract certified by this tooling change.

Do not apply this cumulative ZIP yet. Keep the Go 1.23.2 offline dependency archive separate; use `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local` without changing go.mod or go.sum.

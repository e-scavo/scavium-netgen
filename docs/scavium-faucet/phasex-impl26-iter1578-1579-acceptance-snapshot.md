# Implementation 26, iterations 1578-1579: acceptance snapshot integrity

Cumulative base: full repository iter1471 plus cumulative changes through iter1577.

## Iteration 1578: source and Go environment stability

The resumable package runner now recomputes its source and Go environment fingerprint after all packages have completed. If the fingerprint differs from the initial one, it deletes the aggregate evidence and invalidates the cached fingerprint, returning failure rather than an aggregate PASS. A fake Go runner mutates a source fixture during package execution to verify rejection.

## Iteration 1579: package inventory stability

The runner now recomputes `go list ./...` after the package loop. A changed package inventory invalidates aggregate evidence and cached fingerprint. A fake Go runner changes its listed packages after execution begins to verify rejection.

## Actual verification

- `python3 scripts/verify-impl26-iter1570-resumable-test.py`: PASS (includes original resume, corrupt cache, compiler and environment changes, fixture invalidation, lock contention, source mutation and package-list mutation).
- `bash -n scripts/verify-impl26-iter1569-resumable-go-tests.sh`: PASS.
- `go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/faucet`: PASS.
- `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/worker`: PASS.
- Full normal/race acceptance and transversal 1396: NOT certified in this iteration. Normal package-by-package execution progressed through 15 packages and entered SQLite; no final aggregate PASS.

Use Go 1.23.2 with the project's separate offline dependency cache and `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local`; do not alter go.mod or go.sum.

Remaining: 46 PhaseX contracts require complete acceptance, 26 lack individually mapped offline witnesses, and Wallet/browser, EVM, finality/reorg and process interruption acceptance remain open. Historical 82% estimate is unchanged and not a newly measured completion percentage. Do not apply this cumulative ZIP until more milestones have been gathered.

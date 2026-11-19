# Implementation 26 / Iteration 1032 — ERC20 metadata consistency

## Productive change

The authority verifier re-reads the canonical ERC20 name, symbol and decimals at the pinned confirmed block before issuing positive evidence. Mismatch, malformed ABI, RPC error and canceled context fail closed. Applied to Ownable, configured AccessControl and combined policy.

## Regression coverage

`token_authority_metadata_iter1032_test.go` checks name/symbol/decimals drift and final-read RPC failure; no evidence is returned. Existing chain tests remain green.

## Verified locally

- `go test -count=5 -timeout 120s ./cmd/scavium-faucet/internal/chain`: PASS
- `go test -race -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain`: PASS
- `go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi`: PASS

## Limitations

RPC consistency checks do not prove honest RPC data or live authority at activation. SQLite full suite, global suite, live EVM and cross-process acceptance remain outstanding. This is not a complete X.7 closure.

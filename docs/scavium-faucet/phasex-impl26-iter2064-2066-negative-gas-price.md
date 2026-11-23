# Iter2064–2066 — Negative gas-price RPC evidence

## Scope

`validateReceiptEvidence676` rejects negative EVM effective or blob gas prices on both independent RPC observations, before finality/persistence. An untrusted provider may return a signed `big.Int` even though the EVM quantity is unsigned. The watcher must fail closed for both success and revert receipts.

## Verification

- Iter2064: four first-read adversarial cases PASS.
- Iter2065: four second-read adversarial cases PASS.
- Iter2066: `go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet` PASS.
- No claim of full SQLite rerun, broad repository race, X.7 acceptance, or real-chain E2E.

## Deployment

Accumulated differential from iter1955; **NO APLICAR** pending broader subsystem closure.

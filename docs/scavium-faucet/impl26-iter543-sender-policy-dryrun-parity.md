# PhaseX implementation 26 — iterations 541–543

## 541 — Stable gas-policy ownership
`NewEthSender` copies the caller-provided `MinGasPrice` big integer. The existing per-send snapshot is retained. This prevents post-construction changes through the caller's pointer from changing the sender's gas policy.

## 542 — Dry-run input parity
`DryRunSender.Send` now rejects missing claim IDs, zero recipient addresses, unsupported token types, and invalid ERC20 contract/decimal metadata, matching the pre-RPC live sender checks. No chain ID, gas or balance validation is implied by simulation.

## 543 — Regression tests
Added constructor policy isolation and dry-run invalid/valid native/ERC20 tests. No production payments, RPC or journal behavior changed.

## Acceptance caveat
The execution environment provides Go 1.23.2 while `go.mod` requires Go 1.24+. Tests were added but cannot be certified without a compatible toolchain and EVM integration testing. This block does not close restart reconciliation or the single-writer guarantee.

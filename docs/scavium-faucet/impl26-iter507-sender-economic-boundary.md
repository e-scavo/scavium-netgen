# PhaseX implementation 26 — internal iterations 505–507

Base: full repository iteration 421, cumulative patch 504. This cumulative patch includes all earlier edits.

## 505 — claim identity

`EthSender.Send` rejects an empty claim ID before RPC, nonce reservation, signing or broadcast. This prevents bypassing journal identity constraints through direct sender invocation.

## 506 — native total cost

The sender rejects native transfer requests whose combined gas cost plus value exceeds uint256, even when the value alone fits uint256. This check runs before nonce reservation.

## 507 — ERC20 gas total

The same uint256 bound is enforced for ERC20 gas expenditure. Regression tests cover native total overflow, ERC20 gas overflow and missing claim identity.

## Validation and operational status

`gofmt` applied. ZIP CRC and cumulative content checks performed. Go tests and race tests **not executed successfully** because local Go is 1.23.2 while go.mod requires >=1.24. Do not apply to production until full tests, race tests and EVM integration tests pass. This is not a claim of functional certification.

Functional completion estimates remain PhaseX 80%, X.5 97%. Outstanding work: end-to-end EVM reconciliation, restart and nonce tests, X.7 on-chain authority, X.4 Wallet integration, X.6 OpenAPI, X.3 stores/catalog, X.1/X.2 administrative acceptance.

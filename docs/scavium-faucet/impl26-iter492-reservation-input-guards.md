# PhaseX implementation 26 — cumulative iterations 490–492

Baseline: full repository iteration 421, cumulative overlay through 489. No implementation renumbering.

## 490 — typed-nil runtime dependencies
Worker validation now detects typed-nil QueueStore and Sender interfaces before Run starts a ticker or processBatch attempts payout operations. Plain nil remains rejected. No RPC or persistence action is performed for these invalid dependencies.

## 491 — reserved payout identity and amount
After the queue reserves a claim but before calling any Sender implementation, the worker rejects missing claim ID, zero recipient, nil/zero/negative amount, or amount wider than uint256. This is a fail-stop state: do not invoke Fail or requeue a potentially inconsistent reservation; operator investigation is required.

## 492 — token routing and regression matrix
The reservation guard also rejects unknown token types and ERC20 payouts without a contract address. Table-driven regression tests cover typed-nil queue/sender and eight malformed reservations. Tests verify no sender call, Ack, Fail or next claim processing. No new automatic retry, rebroadcast, or nonce release.

## Validation and release gate
Go source formatted using gofmt; cumulative archive CRC checked against full 421 baseline. The available Go toolchain is 1.23.2, but go.mod requires 1.24.0; Go tests, race tests, build and EVM integration remain unverified. Do not apply to live payout runtime until tests and restart/reconciliation scenarios pass. Progress estimates remain PhaseX 79%, X.5 96%; these are implementation estimates, not certified test coverage.

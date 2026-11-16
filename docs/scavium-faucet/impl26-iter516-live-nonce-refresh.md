# PhaseX implementation 26 — cumulative iterations 514–516

## 514 — Production pending-nonce refresh

The production `NonceManager` now requests `PendingNonceAt` for **each** reservation rather than only its first seed. This closes a nonce collision window where a second wallet/process consumes pending nonces after the faucet's first local reservation. The new observation advances the manager to the larger of the RPC pending nonce and its local next nonce. The confirmed-nonce compatibility path remains cached for non-live fixtures.

## 515 — Monotonic reservation under lagging RPC

A lagging RPC may report a pending nonce below the sender's already reserved local nonce. In that case the manager keeps its higher local next nonce, preventing duplicate local reservations. Tests cover both external pending advancement and RPC lag.

## 516 — Outage and concurrency regression

If the production pending-nonce RPC fails on a later reservation, the manager returns an error without consuming its cached nonce. Concurrent reservations are serialized and unique; the tests assert a pending RPC query per live reservation. No broadcast, automatic nonce release or automatic recovery was added.

## Limitations and acceptance

Pending RPC is not a distributed nonce lock. Independent senders can still race between observing a pending nonce and broadcasting. The production operational model must continue to enforce a single writer and durable signed transaction journaling. Reconciliation, restart/reorg integration and real EVM acceptance remain outstanding. The local Go 1.23.2 environment cannot execute this module's Go 1.24+ test suite. Do not apply to production before tests/build/race and EVM acceptance.

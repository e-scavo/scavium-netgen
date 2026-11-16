# PhaseX implementation 26 — cumulative increment 669 (passes 667–669)

## 667: Initial receipt RPC classification

Watcher treats only `ethereum.NotFound` (including wrapped errors) as a pending transaction. Other receipt RPC errors fail the cycle and propagate to `Run`; they are not mistaken for not-yet-mined. The initial head RPC error likewise propagates instead of silently ending a cycle. No retry, rebroadcast, or nonce reuse is introduced.

## 668: Canonical recheck RPC classification

Failures to fetch canonical headers, rechecked receipts, rechecked headers, or rechecked confirmation height stop the cycle. An explicit receipt NotFound on recheck continues to defer finalization safely; an inconsistent but successfully fetched receipt/header also defers finalization. Ownership and receipt-bound terminal fences remain unchanged.

## 669: Regression and cumulative packaging

`watcher_rpc_failstop_iter669_test.go` exercises initial receipt NotFound vs transport errors, initial head failure, and RPC failures during both canonical header and receipt/head rechecks. Existing watcher fake now returns the canonical go-ethereum `ethereum.NotFound` sentinel to model the real RPC contract. `gofmt` applied. The environment's Go 1.23.2 cannot run this project's Go 1.24+ tests; tests/race/build remain unverified. Run them before operational application.

## Safety and outstanding work

No automatic resend, requeue, or nonce recycle. Still required: end-to-end crash and ambiguous broadcast recovery, distributed signer exclusivity, reorg integration tests, Go 1.24+ test/race/build and operational acceptance. Conservative estimates: PhaseX 82%, X.5 97%. Not approved for production.

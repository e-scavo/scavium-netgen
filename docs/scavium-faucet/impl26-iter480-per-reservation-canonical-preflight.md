# Implementation 26 — incremental 480: canonical preflight per reservation

## Iteration 478 — safety correction

The production worker's `processBatch` previously ran the canonical, lease-renewed signed-journal preflight once before a batch, while `BatchSize` defaults to 10. Consequently, multiple independently reserved/sent payouts could share stale preflight evidence. The worker now reruns the configured callback **before each subsequent reservation**, after persisting the previous send outcome. A failure or context cancellation blocks the next reservation and propagates as a terminal worker error. The first reservation retains the existing initial preflight. A conservative extra check can occur before discovering that the queue is empty.

## Iteration 479 — regression coverage

Added `worker_per_reservation_recovery_iter479_test.go` covering (1) a failed second preflight preventing the second send, (2) one gate before each reservation in a multi-claim batch, and (3) cancellation during the second preflight. Updated older one-claim per-batch tests to explicitly use `BatchSize=1` so their original per-batch assertions remain meaningful.

## Iteration 480 — cumulative review and release gate

This change does not retry ambiguous broadcasts, release uncertain nonces, requeue signed transactions or bypass SQLite reconciliation fencing. The production callback is already connected by incremental 474 and fenced startup by 477. The additional check adds SQLite/RPC work per claim and may stop a batch after the first payout if a signed journal cannot be reconciled; this is intentional fail-closed behavior.

**Verification:** `gofmt` and cumulative archive integrity only. Local Go 1.23.2 cannot compile the Go 1.24 module; Go tests, race, build and real-EVM acceptance must be executed before deployment. Do not apply to production yet.

**Engineering estimates (not measured coverage):** PhaseX 77% implemented, 23% remaining; X.5 96% implemented, 4% remaining. Historical baseline 70% / 88%. Confidence ±5 points; runtime validation remains uncertified.

**Outstanding:** restart/real RPC fault injection and chain reorg/nonce tests; EVM end-to-end, operational acceptance; X.7 authority, X.4 Wallet, X.6 HTTP/OpenAPI, X.3 catalog, X.1/X.2 administrative acceptance. No renumbering of implementation 26.

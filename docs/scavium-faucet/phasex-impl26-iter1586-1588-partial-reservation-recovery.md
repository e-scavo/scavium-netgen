# PhaseX impl26: iterations 1586-1588 - partial reservation error safety

## Confirmed failure mode
A queue adapter can return a nonempty set of reserved claims and an error in the same call. Previously `worker.processBatch` processed only the error and ignored the claims. A persisted reservation could remain in `sending` with no attempt to release it. The ordinary reconciliation-fence branch could also incorrectly treat this malformed response as healthy contention.

## Changes
- **1586**: When a dequeue call returns both an error and claims, fail closed before sender invocation and attempt `ReleaseUnsentClaim` for each distinct durable claim ID, using the existing bounded cancellation-independent cleanup context.
- **1587**: Never treat a fence error accompanied by reserved claims as a healthy deferral. Preserve the underlying error for `errors.Is` callers.
- **1588**: Preserve cleanup failures alongside the original dequeue error using `errors.Join`; deduplicate returned claim IDs to avoid repeated release.

## Safety boundaries
A release is attempted only on the explicitly returned unsent reservations. The change does not alter normal successful dequeue, existing signed-transaction reconciliation, or the policy that invalid reservations without a dequeue error remain held for investigation. If an adapter supplies no durable claim ID or cannot release the reservation, the worker reports a failure; it does not send or requeue a potentially signed payout.

## Tests executed
- `go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/faucet` - PASS.
- `go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite` - PASS (52.818s).
- Full normal/race acceptance and cross-process certification remain open; this is not an end-to-end live RPC/Wallet certificate.

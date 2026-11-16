# Implementation 26 — incremental 486 (internal 484–486)

## Safety gap closed

The worker's first canonical preflight previously ran before `RecoverReceivedClaims`. If the repair changed the queue (`received` to `queued`), the first reservation could proceed without checking canonical evidence *after* that mutation. The worker now reruns preflight on nonzero recovery before reserving a payout. A failure or cancellation blocks sending. No rebroadcast, nonce release, or retry is introduced.

## Internal iterations

- 484: canonical revalidation after nonempty received-claim recovery.
- 485: success and canonical-evidence-change tests.
- 486: invalid recovery count and cancellation tests; cumulative review.

## Release gate

Run `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s` with Go >=1.24, build the faucet, and run controlled EVM recovery/restart tests. This environment has Go 1.23.2; none of these Go tests are certified. Keep the patch unapplied in production until verification.

# SCAVIUM Faucet PhaseX / Implementation 26 / Iteration 937

## Baseline and delivery

The last explicitly confirmed applied baseline is iteration 930. This incremental is cumulative over 930, incorporating 931-936 and the changes below. Implementation 26 and `go.mod` are unchanged. The offline module archive is not part of this incremental.

## Scope

Adds a durable recovery acceptance regression with two interruption points:

1. A successor takes the SQLite reconciliation fence after the first canonical RPC observation but before the second inspection / commit.
2. The second receipt RPC fails ambiguously after the first observation has been persisted.

Both cases must fail closed: request remains `sending`, no resolved journal row, no confirmation proof, no rebroadcast. A physical SQLite close/reopen follows; the legitimate owner recovers with fresh canonical evidence, exactly one confirmation and no send. A repeated or stale recovery must not create another proof.

This is a **new acceptance regression**, not a modification of the production payout state machine. It models a second worker taking the fence using a separate ownership generation; the handover callback runs in-process, while the recovery reopens the physical database. The existing true subprocess test 812 remains part of the verification script.

## Execution evidence in this environment

- Go 1.23.2 and offline module proxy: available.
- `go mod verify`: PASS.
- New focused test, 10 repetitions after the final assertions: PASS.
- `go vet` / race and full suite: **not certified**; the combined static/race command exceeded the available execution window.

## Remaining acceptance

Full regression, race, multiprocess with real simultaneous writers, interruption between signing and network broadcast, ambiguous send outcomes, reorg/finality and X.1-X.7 transversal certification.

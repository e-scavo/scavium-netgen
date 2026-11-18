# PhaseX implementation 26 — iteration 941 acceptance

## Scope

Real operating-system child process terminates with exit status 73 inside the recovery RPC call, in two independent stages: transaction receipt retrieval and canonical header retrieval. Parent opens the same SQLite file, checks unresolved journal and zero confirmations, checks a still-valid crashed lease cannot be taken over, advances lease expiry, and completes canonical recovery once. A repeated recovery must not add another confirmation or send another transaction.

This exercises process termination during **recovery RPC inspection**, not during the initial `SendTransaction` broadcast. It does not prove the full broadcast crash matrix. No production payout logic changed.

## Local verification

- Go 1.23.2, offline modules (`GOPROXY=off`, `GOTOOLCHAIN=local`): 20 repetitions of TestRecovery941 PASS.
- `go test -race -count=3 ... -run '^TestRecovery941'`: PASS.
- Full `go mod verify`/vet command did not finish within the execution limit; no global PASS claimed.
- Full suite not executed to completion in this iteration.

## Next

Validate crash at initial signed broadcast boundary using durable journal and independent RPC acceptance evidence, add concurrent successor process takeover, full regression and race acceptance, cross-phase X.1–X.7 audit.

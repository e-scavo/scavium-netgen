# PhaseX implementation 26 — iterations 649–651

## Scope

- 649: `ListPendingTransactions` rejects any `sent` request with an unresolved signed attempt, scanning the whole snapshot before pagination. A normal atomic `Ack` resolves its journal when it creates the sent transaction; an unresolved journal at this stage indicates inconsistent/ambiguous durable evidence.
- 650: `validateTerminalEvidence637` now requires the signed attempt to have `resolved_at` set before permitting any terminal transition. This check runs within the same SQLite write transaction as the status mutation, and applies to both receipt-bound and legacy terminal methods. The preexisting rollback semantics remain intact.
- 651: regression test exercises a second-page unresolved journal after SQLite close/reopen, all four terminal paths and a resolved control case.

## Safety limits

These checks intentionally **fail closed**. They do not repair journal rows, infer transaction broadcast success, retransmit, requeue, or reuse nonces. A matching transaction hash alone is not proof that `Ack` completed. Tests require Go >=1.24 and are not certified as passing in the authoring environment. A read snapshot does not fence remote signers or replace canonical receipt verification. Existing legacy sent rows without journal remain supported.

## Follow-up

Run `go test -count=1 ./... -timeout 300s`, `go test -race -count=1 ./... -timeout 300s` and build using Go >=1.24; exercise crash/RPC ambiguity and chain reorg acceptance with a controlled EVM node. Resolve multi-host signer fencing separately.

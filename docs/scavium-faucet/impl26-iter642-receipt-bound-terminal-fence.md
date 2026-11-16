# Implementation 26 — Incremental 642: receipt-bound terminal fence

## Internal passes 640–642

- **640**: Add hash-bound terminal SQLite operations that compare the exact observed canonical receipt hash against the persisted sent transaction within the same write transaction. Preserve the existing unresolved-signed-journal fail-closed check for reversions.
- **641**: Wire watcher receipt processing to the hash-bound API; require it explicitly in production application startup. Older fake stores retain a compatibility path for existing isolated tests, while production rejects a store without the API.
- **642**: Add disk-backed reopen regression tests for stale observed hashes (success and revert), plus matching-hash cases. Update audit and cumulative patch.

## Security boundary

The canonical receipt's transaction hash must still match the durable sent row at terminal commit. A transaction changed between the inventory snapshot and commit is rejected and the request update rolls back. The signed journal consistency check runs in the same transaction. This is not a distributed signer lock, nor does it prove canonical finality across a future reorg. Do not automatically rebroadcast or recycle a nonce on ambiguous RPC results.

## Acceptance

Execute `go test -count=1 ./... -timeout 300s` and `go test -race -count=1 ./... -timeout 300s` with Go >= 1.24, followed by RPC/reorg and multi-host integration acceptance. Local Go 1.23.2 cannot run this module.

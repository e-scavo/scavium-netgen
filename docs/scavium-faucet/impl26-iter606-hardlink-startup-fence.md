# PhaseX implementation 26 — iterations 604–606

## Iteration 604: SQLite database hardlink aliases

The live database lock is pathname-based. Two hardlinks to the same SQLite inode would have different `.sender.lock` files. Reject an existing live database whose inode has more than one hardlink, and reject non-regular database files. This check is performed before the database is opened. It is not a distributed lock, and filesystem mutation after the check is outside this guarantee.

## Iteration 605: startup lock continuity

After fenced canonical startup recovery and before live components are initialized, verify that both the signer and SQLite lock paths still refer to their held inodes and retain safe metadata. On failure, close SQLite and RPC and abort startup. This does not provide atomic fencing against malicious races during recovery.

## Iteration 606: regression and consolidation

Add Linux regression tests for hardlink alias rejection, ordinary single-link databases, and non-regular database paths. Keep implementation number 26 and accumulate all changes relative to baseline 421. No automatic resend, nonce release or requeue is introduced.

## Verification and limitations

`gofmt` executed. Go tests could not execute in this environment: installed Go 1.23.2, project requires >=1.24.0. Full `go test`, race, build, EVM crash/reorg/RPC ambiguity and multi-host fencing remain pending. Do not deploy to live operations until acceptance.

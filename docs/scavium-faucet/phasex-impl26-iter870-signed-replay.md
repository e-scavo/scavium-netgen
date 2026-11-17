# PhaseX / Implementation 26 / Iteration 870

Base: complete iteration 864 plus cumulative partial changes 865–869. Delivery 870 remains cumulative over 864, **not** a production acceptance.

## Review passes
1. Reconstructed the complete source tree by overlaying 869 onto 864; verified the patch uses repository-relative paths.
2. Inspected the exclusive reservation path, legacy queue path, signed preparation, durable journal and existing signed-attempt tests.
3. Identified a missing explicit per-claim signed-history guard in `PrepareSignedTransaction`: an externally corrupted `sending` state after a resolved attempt could reach the insertion path. Added a transaction-snapshot guard independent of schema uniqueness constraints.
4. Added regression for a resolved, acknowledged attempt whose claim is erroneously returned to `sending`; verify no additional journal row is persisted.
5. Added invalid-store, nil-context and cancelled-context rejection before decoding or database access; regression included.
6. Checked formatting, script syntax, archive structure; Go 1.24+ functional tests remain to be executed on the user's host.

## Remaining P0
Deep cross-process fencing, nonce collision, crash/restart and canonical reorg/finality audit; controlled-chain E2E deferred. Do not treat a successful local unit test as production acceptance.

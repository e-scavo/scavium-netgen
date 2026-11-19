# Implementation 26 — iteration 1043 — rollback and audit lifecycle

## Production changes

- Direct campaign deletion is limited to unaudited creation rollback; an existing `campaign_create` audit blocks deletion.
- Direct token deletion is limited to unaudited creation rollback with no campaign or token registration references. An existing `token_create` audit blocks deletion.
- Direct token deletion now reports `ErrNotFound` when no row was deleted instead of silently succeeding.
- Campaign disable and campaign/token deletion reject nil stores, nil contexts, canceled contexts and empty identifiers before issuing SQL.

## Tests

- `lifecycle_rollback_iter1043_test.go`: audited history preservation, provisional rollback, reference protection, cancellation, nil stores and contexts.
- Focused regression suite: PASS (3 repetitions and 5 repetitions via verifier).
- `internal/chain` and `internal/httpapi`: PASS.
- Expanded SQLite/admin/faucet/chain/httpapi command: exceeded execution limit, **not certified**.

## Remaining

Authority and activation transitions, SQLite multiprocess recovery/finality, acceptance matrix X.1–X.7, global and race suites. No real EVM testing in this iteration.

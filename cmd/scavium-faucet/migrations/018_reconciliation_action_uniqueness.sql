-- Last-resort database enforcement of the operator-action idempotency invariant.
-- Prevent duplicate (review, action) records even if multiple writers bypass the Go API.
-- Existing duplicate records intentionally fail this migration and require manual audit.
CREATE UNIQUE INDEX IF NOT EXISTS uq_reconciliation_review_actions_once
 ON reconciliation_review_actions(review_id,action);

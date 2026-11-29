-- migration:single-statement
-- Preserve policy idempotency receipts permanently; pruning requires tombstones.
CREATE TRIGGER IF NOT EXISTS admin_policy_receipt_no_update
BEFORE UPDATE ON admin_runtime_policy_request_results
BEGIN SELECT RAISE(ABORT,'policy request receipts are immutable'); END;
CREATE TRIGGER IF NOT EXISTS admin_policy_receipt_no_delete
BEFORE DELETE ON admin_runtime_policy_request_results
BEGIN SELECT RAISE(ABORT,'policy request receipts cannot be pruned'); END;

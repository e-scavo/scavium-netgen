-- migration:single-statement
-- Claim retry/cancel receipts are permanent replay guards. Never remove or
-- rewrite them unless a durable tombstone retains the same unique key.
CREATE TRIGGER IF NOT EXISTS admin_claim_control_receipt_no_update
BEFORE UPDATE ON admin_claim_control_results
BEGIN SELECT RAISE(ABORT, 'claim control idempotency receipts are immutable'); END;
CREATE TRIGGER IF NOT EXISTS admin_claim_control_receipt_no_delete
BEFORE DELETE ON admin_claim_control_results
BEGIN SELECT RAISE(ABORT, 'claim control idempotency receipts cannot be pruned'); END;

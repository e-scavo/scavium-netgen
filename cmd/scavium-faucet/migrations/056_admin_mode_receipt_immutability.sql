-- migration:single-statement
-- Mode idempotency receipts must remain reserved, including after supersession.
CREATE TRIGGER IF NOT EXISTS admin_mode_receipt_no_update
BEFORE UPDATE ON admin_mode_request_results
BEGIN SELECT RAISE(ABORT,'mode request receipts are immutable'); END;
CREATE TRIGGER IF NOT EXISTS admin_mode_receipt_no_delete
BEFORE DELETE ON admin_mode_request_results
BEGIN SELECT RAISE(ABORT,'mode request receipts cannot be pruned'); END;

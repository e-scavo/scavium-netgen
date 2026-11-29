-- migration:single-statement
-- Idempotency receipts must survive operator cleanup and accidental updates.
-- An immutable receipt is a permanent replay guard; never prune without a
-- separately durable tombstone and a migration that preserves key uniqueness.
CREATE TRIGGER IF NOT EXISTS admin_blocklist_receipt_no_update
BEFORE UPDATE ON admin_blocklist_request_results
BEGIN SELECT RAISE(ABORT, 'blocklist idempotency receipts are immutable'); END;
CREATE TRIGGER IF NOT EXISTS admin_blocklist_receipt_no_delete
BEFORE DELETE ON admin_blocklist_request_results
BEGIN SELECT RAISE(ABORT, 'blocklist idempotency receipts cannot be pruned'); END;
CREATE TRIGGER IF NOT EXISTS admin_allowlist_receipt_no_update
BEFORE UPDATE ON admin_allowlist_request_results
BEGIN SELECT RAISE(ABORT, 'allowlist idempotency receipts are immutable'); END;
CREATE TRIGGER IF NOT EXISTS admin_allowlist_receipt_no_delete
BEFORE DELETE ON admin_allowlist_request_results
BEGIN SELECT RAISE(ABORT, 'allowlist idempotency receipts cannot be pruned'); END;

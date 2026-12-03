-- migration:single-statement
-- Admin token idempotency receipts reserve actor/request_key permanently.
-- Reject ordinary DELETE; old receipts keep their original content.
CREATE TRIGGER IF NOT EXISTS trg_admin_token_receipt_no_delete_080
BEFORE DELETE ON admin_token_request_results
BEGIN SELECT RAISE(ABORT, 'token receipt cannot be deleted'); END;

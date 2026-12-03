-- migration:single-statement
-- Do not free durable invitation creation keys by deleting a receipt.
CREATE TRIGGER IF NOT EXISTS trg_admin_invitation_receipt_no_delete_081
BEFORE DELETE ON admin_invitation_request_results
BEGIN SELECT RAISE(ABORT, 'invitation receipt cannot be deleted'); END;

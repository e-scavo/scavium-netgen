-- migration:single-statement
-- Both update and disable receipts reserve their (operation,request_key).
CREATE TRIGGER IF NOT EXISTS trg_admin_campaign_mutation_receipt_no_delete_082
BEFORE DELETE ON admin_campaign_mutation_results
BEGIN SELECT RAISE(ABORT, 'campaign mutation receipt cannot be deleted'); END;

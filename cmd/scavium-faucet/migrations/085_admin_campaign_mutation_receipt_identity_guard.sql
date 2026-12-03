-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_admin_campaign_mutation_receipt_identity_085
BEFORE UPDATE OF operation,request_key ON admin_campaign_mutation_results
WHEN NEW.operation <> OLD.operation OR NEW.request_key <> OLD.request_key
BEGIN SELECT RAISE(ABORT, 'campaign mutation receipt identity immutable'); END;

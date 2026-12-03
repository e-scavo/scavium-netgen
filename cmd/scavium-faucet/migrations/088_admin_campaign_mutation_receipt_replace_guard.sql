-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_admin_campaign_mutation_receipt_no_replace_088
BEFORE INSERT ON admin_campaign_mutation_results
WHEN EXISTS (SELECT 1 FROM admin_campaign_mutation_results WHERE operation=NEW.operation AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT, 'campaign mutation receipt key already reserved'); END;

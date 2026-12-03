-- migration:single-statement
-- Existing receipt identities are permanently reserved. SQLite REPLACE
-- may bypass DELETE triggers when recursive_triggers=OFF. Deny insertion
-- before its UNIQUE conflict resolution can delete the original receipt.
CREATE TRIGGER IF NOT EXISTS trg_activation_receipt_no_replace_095
BEFORE INSERT ON admin_verified_activation_results
WHEN EXISTS (SELECT 1 FROM admin_verified_activation_results WHERE kind=NEW.kind AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT, 'activation receipt key already reserved'); END;

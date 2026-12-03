-- migration:single-statement
-- Existing receipt identities are permanently reserved. SQLite REPLACE
-- may bypass DELETE triggers when recursive_triggers=OFF. Deny insertion
-- before its UNIQUE conflict resolution can delete the original receipt.
CREATE TRIGGER IF NOT EXISTS trg_policy_receipt_no_replace_092
BEFORE INSERT ON admin_runtime_policy_request_results
WHEN EXISTS (SELECT 1 FROM admin_runtime_policy_request_results WHERE actor=NEW.actor AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT, 'policy receipt key already reserved'); END;

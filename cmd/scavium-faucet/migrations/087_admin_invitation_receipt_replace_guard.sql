-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_admin_invitation_receipt_no_replace_087
BEFORE INSERT ON admin_invitation_request_results
WHEN EXISTS (SELECT 1 FROM admin_invitation_request_results WHERE actor=NEW.actor AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT, 'invitation receipt key already reserved'); END;

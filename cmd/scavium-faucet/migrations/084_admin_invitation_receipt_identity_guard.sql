-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_admin_invitation_receipt_identity_084
BEFORE UPDATE OF actor,request_key ON admin_invitation_request_results
WHEN NEW.actor <> OLD.actor OR NEW.request_key <> OLD.request_key
BEGIN SELECT RAISE(ABORT, 'invitation receipt identity immutable'); END;

-- migration:single-statement
-- A key move is equivalent to deleting the old namespace. Existing test
-- fixtures can still tamper with result_json/request_hash to test replay.
CREATE TRIGGER IF NOT EXISTS trg_admin_token_receipt_identity_083
BEFORE UPDATE OF actor,request_key ON admin_token_request_results
WHEN NEW.actor <> OLD.actor OR NEW.request_key <> OLD.request_key
BEGIN SELECT RAISE(ABORT, 'token receipt identity immutable'); END;

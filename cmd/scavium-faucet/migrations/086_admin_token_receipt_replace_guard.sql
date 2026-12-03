-- migration:single-statement
-- With recursive_triggers=OFF SQLite REPLACE can bypass BEFORE DELETE.
CREATE TRIGGER IF NOT EXISTS trg_admin_token_receipt_no_replace_086
BEFORE INSERT ON admin_token_request_results
WHEN EXISTS (SELECT 1 FROM admin_token_request_results WHERE actor=NEW.actor AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT, 'token receipt key already reserved'); END;

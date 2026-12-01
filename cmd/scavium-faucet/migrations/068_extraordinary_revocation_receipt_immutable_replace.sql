-- A REPLACE can delete an existing row without invoking DELETE triggers when
-- recursive_triggers=OFF. Deny nonce replacement in BEFORE INSERT instead.
-- This remains effective for INSERT OR REPLACE on independent SQLite clients.
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS extraordinary_revocation_immutable_nonce_replacement
BEFORE INSERT ON admin_extraordinary_token_revocations
WHEN EXISTS (SELECT 1 FROM admin_extraordinary_token_revocations WHERE nonce=NEW.nonce)
BEGIN SELECT RAISE(ABORT, 'extraordinary revocation nonce already consumed'); END;

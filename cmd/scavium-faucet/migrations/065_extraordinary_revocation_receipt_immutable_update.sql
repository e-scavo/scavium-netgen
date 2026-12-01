-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS extraordinary_revocation_immutable_update
BEFORE UPDATE ON admin_extraordinary_token_revocations
BEGIN SELECT RAISE(ABORT, 'extraordinary revocation receipt immutable'); END;

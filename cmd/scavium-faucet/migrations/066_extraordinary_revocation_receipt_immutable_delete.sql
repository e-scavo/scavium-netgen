-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS extraordinary_revocation_immutable_delete
BEFORE DELETE ON admin_extraordinary_token_revocations
BEGIN SELECT RAISE(ABORT, 'extraordinary revocation receipt immutable'); END;

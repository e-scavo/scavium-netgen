-- A consumed independent approval is recorded in the same transaction as
-- the token cascade and audit; the global nonce constraint spans actors/tokens.
CREATE TABLE IF NOT EXISTS admin_extraordinary_token_revocations (
 nonce TEXT PRIMARY KEY NOT NULL,
 approval_digest TEXT NOT NULL,
 token_id TEXT NOT NULL,
 actor TEXT NOT NULL,
 signed_version TEXT NOT NULL,
 result_version TEXT NOT NULL,
 chain_id TEXT NOT NULL,
 created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_extraordinary_revocations_token ON admin_extraordinary_token_revocations(token_id);

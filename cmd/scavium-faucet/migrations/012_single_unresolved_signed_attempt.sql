-- A single unresolved payout per SQLite database is an invariant across
-- processes, not merely an application-level SELECT followed by INSERT.
-- The constant-expression unique index rejects concurrent unresolved inserts
-- even when independent processes race through the preflight query.
CREATE UNIQUE INDEX IF NOT EXISTS idx_signed_attempts_single_unresolved
ON signed_transaction_attempts ((1)) WHERE resolved_at IS NULL;

-- Repair databases where migration 012 was recorded but its leading-comment
-- statement was silently skipped by the old migration parser.
-- If multiple unresolved signed attempts already exist, fail closed; do not
-- silently delete or resolve any evidence.
CREATE UNIQUE INDEX IF NOT EXISTS idx_signed_attempts_single_unresolved
ON signed_transaction_attempts ((1)) WHERE resolved_at IS NULL;

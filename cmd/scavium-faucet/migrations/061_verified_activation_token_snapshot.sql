-- Immutable receipts bind to the original token payout policy and identity.
-- Preexisting receipts without a hash cannot authorize replay.
ALTER TABLE admin_verified_activation_results ADD COLUMN token_snapshot_hash TEXT NOT NULL DEFAULT '';

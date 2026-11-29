-- Bind a campaign activation receipt to its original campaign configuration.
-- Legacy receipts without a snapshot must fail closed on replay.
ALTER TABLE admin_verified_activation_results ADD COLUMN campaign_snapshot_hash TEXT NOT NULL DEFAULT '';

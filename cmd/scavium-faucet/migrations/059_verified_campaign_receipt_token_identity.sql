-- Bind campaign receipts to the verified token identity. Legacy receipts
-- intentionally have an empty binding and cannot be replayed as a grant.
ALTER TABLE admin_verified_activation_results ADD COLUMN verified_token_id TEXT NOT NULL DEFAULT '';

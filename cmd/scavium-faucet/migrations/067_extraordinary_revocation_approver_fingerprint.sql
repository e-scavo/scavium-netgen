-- Record which independent approver public key verified each durable approval.
-- Legacy receipts predate key fingerprints and remain marked with empty string.
-- Existing immutable receipts are never backfilled or rewritten.
ALTER TABLE admin_extraordinary_token_revocations ADD COLUMN approver_key_sha256 TEXT NOT NULL DEFAULT '';

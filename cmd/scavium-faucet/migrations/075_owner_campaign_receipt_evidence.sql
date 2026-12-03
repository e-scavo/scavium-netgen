-- Aditive: do not infer origin for pre-075 owner-campaign request receipts.
-- New receipts record their operation and a digest over the response and
-- stable receipt metadata, atomically with the mutation and audit.
ALTER TABLE owner_campaign_request_results ADD COLUMN receipt_kind TEXT NOT NULL DEFAULT '';
ALTER TABLE owner_campaign_request_results ADD COLUMN receipt_sha256 TEXT NOT NULL DEFAULT '';

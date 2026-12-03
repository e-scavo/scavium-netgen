-- A new keyed allowlist receipt explicitly records whether it inserted an
-- entry or only observed a matching existing entry. Existing receipts keep
-- the empty marker and their historical compatibility checks (no backfill).
ALTER TABLE admin_allowlist_request_results ADD COLUMN receipt_kind TEXT NOT NULL DEFAULT '';

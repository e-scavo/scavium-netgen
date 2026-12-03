-- Iter5915: replay of a no-op allowlist receipt may need to locate the
-- original keyed insertion. Avoid an unbounded receipt-table scan on large
-- installations; retain existing receipt rows, hashes, and immutability.
CREATE INDEX IF NOT EXISTS idx_admin_allowlist_receipt_origin_5915
ON admin_allowlist_request_results(campaign_id,address,state_generation,created_at,actor);

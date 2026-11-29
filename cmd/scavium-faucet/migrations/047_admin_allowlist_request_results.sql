-- Durable idempotency receipts for administrative campaign allowlist writes.
-- Never prune without a permanent tombstone preserving (actor, request_key).
CREATE TABLE IF NOT EXISTS admin_allowlist_request_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 request_hash TEXT NOT NULL,
 campaign_id TEXT NOT NULL,
 address TEXT NOT NULL,
 note TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor, request_key)
);

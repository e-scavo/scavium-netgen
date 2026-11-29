-- Durable blocklist request results. Do not prune without permanent tombstones.
CREATE TABLE IF NOT EXISTS admin_blocklist_request_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 request_hash TEXT NOT NULL,
 operation TEXT NOT NULL,
 key_type TEXT NOT NULL,
 key_value TEXT NOT NULL,
 result_reason TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor, request_key)
);

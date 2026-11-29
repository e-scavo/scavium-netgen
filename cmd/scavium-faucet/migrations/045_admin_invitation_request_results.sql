-- Durable invitation creation results. Never prune without a replay tombstone.
CREATE TABLE IF NOT EXISTS admin_invitation_request_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 request_hash TEXT NOT NULL,
 result_json TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor, request_key)
);

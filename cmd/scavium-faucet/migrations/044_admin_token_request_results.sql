-- Persistent, non-prunable replay ledger for administrator token mutations.
-- The actor namespace prevents different administrators sharing a key.
CREATE TABLE IF NOT EXISTS admin_token_request_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 request_hash TEXT NOT NULL,
 result_json TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY (actor, request_key)
);

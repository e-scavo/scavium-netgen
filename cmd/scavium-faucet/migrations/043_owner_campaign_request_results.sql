-- Durable replay ledger for owner campaign CAS updates.
CREATE TABLE IF NOT EXISTS owner_campaign_request_results (
 owner_address TEXT NOT NULL,
 request_key TEXT NOT NULL,
 request_hash TEXT NOT NULL,
 result_json TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY (owner_address, request_key)
);

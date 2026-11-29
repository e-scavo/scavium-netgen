-- Iter4245: immutable request receipts for privileged claim retry/cancel.
CREATE TABLE IF NOT EXISTS admin_claim_control_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 operation TEXT NOT NULL,
 claim_id TEXT NOT NULL,
 result_status TEXT NOT NULL,
 result_updated_at TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor, request_key)
);

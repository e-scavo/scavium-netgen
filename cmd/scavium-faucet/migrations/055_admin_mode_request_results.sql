-- Immutable idempotency receipts for administrative mode transitions (iter4272).
CREATE TABLE IF NOT EXISTS admin_mode_request_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 requested_mode TEXT NOT NULL CHECK(requested_mode IN ('active','paused','maintenance')),
 audit_id INTEGER NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor,request_key)
);

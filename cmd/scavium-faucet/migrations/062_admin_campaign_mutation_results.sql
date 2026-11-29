-- Immutable receipts for keyed administrative campaign mutations.
CREATE TABLE IF NOT EXISTS admin_campaign_mutation_results (
 operation TEXT NOT NULL CHECK (operation IN ('disable','update')),
 request_key TEXT NOT NULL,
 campaign_id TEXT NOT NULL,
 actor TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY (operation,request_key)
);

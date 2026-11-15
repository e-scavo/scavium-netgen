-- Durable operator review marker only. It NEVER authorizes a payout transition.
CREATE TABLE IF NOT EXISTS reconciliation_reviews (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 observation_id INTEGER NOT NULL UNIQUE REFERENCES reconciliation_observations(id),
 claim_id TEXT NOT NULL,
 tx_hash TEXT NOT NULL,
 fence_generation INTEGER NOT NULL CHECK (fence_generation > 0),
 decision TEXT NOT NULL CHECK (decision = 'manual_review_required'),
 recorded_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_reviews_claim ON reconciliation_reviews(claim_id,id);

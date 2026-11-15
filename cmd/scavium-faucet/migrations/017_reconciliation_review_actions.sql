-- Append-only operator triage events. No payout state transitions are permitted here.
CREATE TABLE IF NOT EXISTS reconciliation_review_actions (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 review_id INTEGER NOT NULL REFERENCES reconciliation_reviews(id),
 action TEXT NOT NULL CHECK(action IN ('acknowledged','escalated')),
 actor TEXT NOT NULL CHECK(length(actor) BETWEEN 1 AND 256),
 note TEXT NOT NULL CHECK(length(note) <= 2048),
 recorded_at TEXT NOT NULL,
 fence_generation INTEGER NOT NULL CHECK(fence_generation > 0)
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_review_actions_review ON reconciliation_review_actions(review_id,id);

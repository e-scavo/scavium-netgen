-- Diagnostic observations only. No payout state transition or rebroadcast authorization.
CREATE TABLE IF NOT EXISTS reconciliation_observations (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 claim_id TEXT NOT NULL,
 tx_hash TEXT NOT NULL,
 fence_generation INTEGER NOT NULL CHECK (fence_generation > 0),
 fence_owner TEXT NOT NULL,
 receipt_found INTEGER NOT NULL CHECK (receipt_found IN (0,1)),
 confirmed INTEGER NOT NULL CHECK (confirmed IN (0,1)),
 reverted INTEGER NOT NULL CHECK (reverted IN (0,1)),
 observed_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_reconciliation_observations_claim ON reconciliation_observations(claim_id,id);

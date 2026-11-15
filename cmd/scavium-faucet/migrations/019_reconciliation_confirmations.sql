-- Durable audit of successful fenced recoveries; never authorizes a broadcast.
-- A confirmed recovery and its proof are committed in the same SQLite transaction.
CREATE TABLE IF NOT EXISTS reconciliation_confirmations (
  claim_id TEXT PRIMARY KEY NOT NULL,
  observation_id INTEGER NOT NULL UNIQUE,
  tx_hash TEXT NOT NULL,
  block_hash TEXT NOT NULL,
  block_number INTEGER NOT NULL CHECK (block_number >= 0),
  gas_used INTEGER NOT NULL CHECK (gas_used >= 0),
  confirmations INTEGER NOT NULL CHECK (confirmations > 0),
  fence_generation INTEGER NOT NULL CHECK (fence_generation > 0),
  fence_owner TEXT NOT NULL,
  resolved_at TEXT NOT NULL,
  FOREIGN KEY (observation_id) REFERENCES reconciliation_observations(id)
);

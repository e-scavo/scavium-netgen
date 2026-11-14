CREATE TABLE IF NOT EXISTS signed_transaction_attempts (
 claim_id TEXT PRIMARY KEY REFERENCES requests(id),
 tx_hash TEXT NOT NULL UNIQUE,
 signed_tx BLOB NOT NULL,
 nonce INTEGER NOT NULL,
 sender_address TEXT NOT NULL,
 chain_id INTEGER NOT NULL,
 prepared_at TEXT NOT NULL,
 resolved_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_signed_attempts_unresolved ON signed_transaction_attempts(resolved_at);

CREATE TABLE IF NOT EXISTS faucet_tokens (
    id TEXT PRIMARY KEY,
    symbol TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    token_type TEXT NOT NULL,
    token_address TEXT NOT NULL DEFAULT '',
    decimals INTEGER NOT NULL DEFAULT 18,
    amount_wei TEXT NOT NULL,
    daily_budget_wei TEXT NOT NULL DEFAULT '',
    enabled INTEGER NOT NULL DEFAULT 1,
    owner_address TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'admin',
    metadata TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_faucet_tokens_enabled ON faucet_tokens(enabled);
CREATE INDEX IF NOT EXISTS idx_faucet_tokens_owner ON faucet_tokens(owner_address);

CREATE TABLE IF NOT EXISTS token_registrations (
    id TEXT PRIMARY KEY,
    token_id TEXT NOT NULL,
    symbol TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    token_type TEXT NOT NULL,
    token_address TEXT NOT NULL DEFAULT '',
    decimals INTEGER NOT NULL DEFAULT 18,
    amount_wei TEXT NOT NULL,
    daily_budget_wei TEXT NOT NULL DEFAULT '',
    owner_address TEXT NOT NULL,
    status TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    wallet_challenge_id TEXT NOT NULL,
    remote_ip TEXT NOT NULL DEFAULT '',
    fingerprint TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_token_registrations_token_id ON token_registrations(token_id);
CREATE INDEX IF NOT EXISTS idx_token_registrations_owner ON token_registrations(owner_address);
CREATE INDEX IF NOT EXISTS idx_token_registrations_status ON token_registrations(status);

ALTER TABLE campaigns ADD COLUMN owner_address TEXT NOT NULL DEFAULT '';

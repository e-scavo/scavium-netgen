-- Implementacion 26 / 6562: one-to-one, confirmed on-chain campaign funding.
-- TEXT decimal balances are evaluated in Go big.Int, never SQLite REAL/INTEGER.
CREATE TABLE IF NOT EXISTS owner_campaign_funding_deposits_6562 (
  tx_hash TEXT PRIMARY KEY NOT NULL CHECK(length(tx_hash)=66 AND substr(tx_hash,1,2)='0x'),
  campaign_id TEXT NOT NULL REFERENCES campaigns(id),
  token_id TEXT NOT NULL,
  asset TEXT NOT NULL CHECK(asset IN ('erc20','scv')),
  amount_wei TEXT NOT NULL CHECK(length(amount_wei)>0 AND amount_wei NOT GLOB '*[^0-9]*' AND amount_wei != '0'),
  source_address TEXT NOT NULL,
  distributor_address TEXT NOT NULL,
  chain_id INTEGER NOT NULL CHECK(chain_id>0),
  block_number INTEGER NOT NULL CHECK(block_number>=0),
  block_hash TEXT NOT NULL,
  credited_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_owner_funding_campaign_6562 ON owner_campaign_funding_deposits_6562(campaign_id,asset);

CREATE TABLE IF NOT EXISTS owner_campaign_funding_claims_6562 (
  claim_id TEXT PRIMARY KEY REFERENCES requests(id),
  campaign_id TEXT NOT NULL REFERENCES campaigns(id),
  token_id TEXT NOT NULL,
  reserved_token_wei TEXT NOT NULL,
  reserved_gas_wei TEXT NOT NULL,
  gas_spent_wei TEXT NOT NULL DEFAULT '0',
  gas_settled INTEGER NOT NULL DEFAULT 0 CHECK(gas_settled IN (0,1)),
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_owner_funding_claim_campaign_6562 ON owner_campaign_funding_claims_6562(campaign_id);

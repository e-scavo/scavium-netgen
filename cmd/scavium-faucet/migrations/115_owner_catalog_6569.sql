-- Publication is not authorization to distribute. No automatic backfill of
-- previously disabled tokens: they may have been disabled for safety reasons.
CREATE TABLE IF NOT EXISTS wallet_token_publication_6569 (
  token_id TEXT PRIMARY KEY REFERENCES faucet_tokens(id),
  owner_address TEXT NOT NULL,
  token_address TEXT NOT NULL,
  listed INTEGER NOT NULL CHECK(listed IN (0,1)),
  curation_status TEXT NOT NULL CHECK(curation_status IN ('provisional','curated','legacy','suspended')),
  description TEXT NOT NULL DEFAULT '',
  website TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL
);
-- A listing withdrawal/suspension cannot silently circumvent the existing
-- verified-distribution disable policy. Disable through that policy first.
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_publication_6569_insert_guard
BEFORE INSERT ON wallet_token_publication_6569
WHEN (NEW.listed=0 OR NEW.curation_status='suspended')
AND EXISTS(SELECT 1 FROM faucet_tokens WHERE id=NEW.token_id AND enabled=1)
BEGIN SELECT RAISE(ABORT,'disable distribution before unlisting'); END;
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_publication_6569_update_guard
BEFORE UPDATE ON wallet_token_publication_6569
WHEN (NEW.listed=0 OR NEW.curation_status='suspended')
AND EXISTS(SELECT 1 FROM faucet_tokens WHERE id=NEW.token_id AND enabled=1)
BEGIN SELECT RAISE(ABORT,'disable distribution before unlisting'); END;
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_publication_6569_enable_guard
BEFORE UPDATE OF enabled ON faucet_tokens
WHEN NEW.enabled=1 AND EXISTS(SELECT 1 FROM wallet_token_publication_6569
  WHERE token_id=NEW.id AND (listed=0 OR curation_status='suspended'))
BEGIN SELECT RAISE(ABORT,'publication is suspended or withdrawn'); END;
-- Identity changes must not transfer publication metadata to another owner.
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_publication_6569_identity_guard
BEFORE UPDATE OF owner_address, token_address, token_type ON faucet_tokens
WHEN EXISTS(SELECT 1 FROM wallet_token_publication_6569 WHERE token_id=OLD.id)
AND (lower(NEW.owner_address)!=lower(OLD.owner_address)
 OR lower(NEW.token_address)!=lower(OLD.token_address) OR NEW.token_type!=OLD.token_type)
BEGIN SELECT RAISE(ABORT,'publication identity immutable'); END;
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_publication_6569_no_delete
BEFORE DELETE ON wallet_token_publication_6569
BEGIN SELECT RAISE(ABORT,'publication history retained'); END;

CREATE TABLE IF NOT EXISTS wallet_owner_resource_receipts_6569 (
  owner_address TEXT NOT NULL,
  request_key TEXT NOT NULL,
  request_sha256 TEXT NOT NULL CHECK(length(request_sha256)=64),
  state_sha256 TEXT NOT NULL CHECK(length(state_sha256)=64),
  created_at TEXT NOT NULL,
  PRIMARY KEY(owner_address,request_key)
);
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_owner_receipt_6569_no_update
BEFORE UPDATE ON wallet_owner_resource_receipts_6569
BEGIN SELECT RAISE(ABORT,'owner resource receipt immutable'); END;
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_owner_receipt_6569_no_delete
BEFORE DELETE ON wallet_owner_resource_receipts_6569
BEGIN SELECT RAISE(ABORT,'owner resource receipt immutable'); END;

CREATE INDEX IF NOT EXISTS idx_wallet_public_campaigns_6569 ON campaigns(token_id,scope,id);
CREATE INDEX IF NOT EXISTS idx_wallet_owner_registrations_6569 ON token_registrations(lower(owner_address),id);
CREATE INDEX IF NOT EXISTS idx_wallet_owner_tokens_6569 ON faucet_tokens(lower(owner_address),id);
CREATE INDEX IF NOT EXISTS idx_wallet_campaign_history_6569 ON requests(campaign_id,id);

-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_owner_receipt_6569_no_replace
BEFORE INSERT ON wallet_owner_resource_receipts_6569
WHEN EXISTS(SELECT 1 FROM wallet_owner_resource_receipts_6569 WHERE owner_address=NEW.owner_address AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT,'owner resource receipt immutable'); END;

-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS wallet_publication_6569_no_replace
BEFORE INSERT ON wallet_token_publication_6569
WHEN EXISTS(SELECT 1 FROM wallet_token_publication_6569 WHERE token_id=NEW.token_id)
AND (lower(NEW.owner_address)!=(SELECT lower(owner_address) FROM wallet_token_publication_6569 WHERE token_id=NEW.token_id)
 OR lower(NEW.token_address)!=(SELECT lower(token_address) FROM wallet_token_publication_6569 WHERE token_id=NEW.token_id))
BEGIN SELECT RAISE(ABORT,'publication identity immutable'); END;

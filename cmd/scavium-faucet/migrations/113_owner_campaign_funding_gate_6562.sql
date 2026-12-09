-- migration:single-statement
-- Prevent a legacy claim writer from bypassing the funding gate. Restrict to
-- wallet-registered ERC20 assets; legacy native/configured faucets are unchanged.
CREATE TRIGGER IF NOT EXISTS trg_owner_funded_claim_insert_6562
BEFORE INSERT ON requests
WHEN EXISTS(SELECT 1 FROM faucet_tokens t WHERE t.id=NEW.token_id AND t.source='wallet_registration' AND t.token_type='erc20')
BEGIN
  SELECT CASE WHEN NEW.campaign_id='' OR NOT EXISTS (
    SELECT 1 FROM campaigns c WHERE c.id=NEW.campaign_id AND c.token_id=NEW.token_id AND c.enabled=1
  ) THEN RAISE(ABORT,'owner_campaign_required_6562') END;
END;

-- Managed lifecycle barriers. Preserve existing legacy routes and settlement.
CREATE TABLE owner_lifecycle_write_permit_6572 (
 id INTEGER PRIMARY KEY CHECK(id=1),
 token_id TEXT NOT NULL,
 resource_id TEXT NOT NULL,
 operation TEXT NOT NULL CHECK(operation IN ('campaign_create','campaign_update','campaign_disable','token_enable_verified','campaign_enable_verified','token_disable','funding_deposit','extraordinary_revocation')),
 challenge_id TEXT NOT NULL
);

CREATE TABLE owner_lifecycle_runtime_6572 (
 id INTEGER PRIMARY KEY CHECK(id=1),
 active INTEGER NOT NULL CHECK(active IN (0,1)),
 chain_id TEXT NOT NULL,
 role_hash TEXT NOT NULL,
 audience TEXT NOT NULL,
 distributor TEXT NOT NULL,
 confirmations TEXT NOT NULL
);
INSERT INTO owner_lifecycle_runtime_6572(id,active,chain_id,role_hash,audience,distributor,confirmations) VALUES(1,0,'','','','','');

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_permit_insert_6572 BEFORE INSERT ON owner_lifecycle_write_permit_6572
WHEN NEW.operation<>'extraordinary_revocation' AND NOT EXISTS(SELECT 1 FROM owner_intent_attempts_6572 a WHERE a.challenge_id=NEW.challenge_id AND a.state='running' AND a.token_id=NEW.token_id AND a.resource_id=NEW.resource_id AND a.operation=NEW.operation)
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_permit_no_update_6572 BEFORE UPDATE ON owner_lifecycle_write_permit_6572
WHEN 1
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_token_raw_insert_6572 BEFORE INSERT ON faucet_tokens
WHEN EXISTS(SELECT 1 FROM faucet_tokens t WHERE (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 l WHERE l.token_id=t.id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 b WHERE b.token_id=t.id)) AND (lower(t.id)=lower(NEW.id) OR lower(t.token_address)=lower(NEW.token_address)))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_token_raw_update_6572 BEFORE UPDATE ON faucet_tokens
WHEN ((EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=OLD.id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=OLD.id)) AND NOT EXISTS(SELECT 1 FROM owner_lifecycle_write_permit_6572 p WHERE p.id=1 AND p.token_id=OLD.id AND (p.resource_id=OLD.id) AND p.operation IN ('token_enable_verified','token_disable','extraordinary_revocation') )) OR ((NEW.id<>OLD.id OR lower(NEW.token_address)<>lower(OLD.token_address)) AND EXISTS(SELECT 1 FROM faucet_tokens t WHERE t.id<>OLD.id AND (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 l WHERE l.token_id=t.id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 b WHERE b.token_id=t.id)) AND (lower(t.id)=lower(NEW.id) OR lower(t.token_address)=lower(NEW.token_address))))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_token_raw_delete_6572 BEFORE DELETE ON faucet_tokens
WHEN (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=OLD.id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=OLD.id))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_reg_insert_6572 BEFORE INSERT ON token_registrations
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE lower(token_id)=lower(NEW.token_id) OR token_contract=lower(NEW.token_address) OR registration_id=NEW.id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 b JOIN faucet_tokens t ON t.id=b.token_id WHERE lower(t.id)=lower(NEW.token_id) OR lower(t.token_address)=lower(NEW.token_address))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_reg_update_6572 BEFORE UPDATE ON token_registrations
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE registration_id=OLD.id OR registration_id=NEW.id OR lower(token_id)=lower(NEW.token_id) OR token_contract=lower(NEW.token_address)) OR ((lower(NEW.token_id)<>lower(OLD.token_id) OR lower(NEW.token_address)<>lower(OLD.token_address)) AND EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 b JOIN faucet_tokens t ON t.id=b.token_id WHERE lower(t.id)=lower(NEW.token_id) OR lower(t.token_address)=lower(NEW.token_address)))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_reg_delete_6572 BEFORE DELETE ON token_registrations
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE registration_id=OLD.id)
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_campaign_raw_insert_6572 BEFORE INSERT ON campaigns
WHEN (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=NEW.token_id)) AND NOT EXISTS(SELECT 1 FROM owner_lifecycle_write_permit_6572 p WHERE p.id=1 AND p.token_id=NEW.token_id AND (p.resource_id=NEW.id) AND p.operation IN ('campaign_create') )
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_campaign_raw_update_6572 BEFORE UPDATE ON campaigns
WHEN ((EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=OLD.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=OLD.token_id)) OR (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=NEW.token_id))) AND (OLD.token_id<>NEW.token_id OR OLD.id<>NEW.id OR lower(OLD.owner_address)<>lower(NEW.owner_address) OR NOT EXISTS(SELECT 1 FROM owner_lifecycle_write_permit_6572 p WHERE p.id=1 AND p.token_id=OLD.token_id AND (p.resource_id=OLD.id AND p.operation IN ('campaign_update','campaign_disable','campaign_enable_verified') OR p.resource_id=OLD.token_id AND p.operation IN ('token_disable','extraordinary_revocation')) AND p.operation IN ('campaign_update','campaign_disable','campaign_enable_verified','token_disable','extraordinary_revocation') ))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_campaign_raw_delete_6572 BEFORE DELETE ON campaigns
WHEN (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=OLD.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=OLD.token_id))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_deposit_raw_insert_6572 BEFORE INSERT ON owner_campaign_funding_deposits_6562
WHEN (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=NEW.token_id)) AND NOT EXISTS(SELECT 1 FROM owner_lifecycle_write_permit_6572 p WHERE p.id=1 AND p.token_id=NEW.token_id AND (p.resource_id=NEW.campaign_id) AND p.operation IN ('funding_deposit') )
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_required'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_publication_fence_6572 AFTER UPDATE ON wallet_token_publication_6569
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id) AND (OLD.listed<>NEW.listed OR (OLD.curation_status='suspended')<>(NEW.curation_status='suspended'))
BEGIN UPDATE owner_lifecycle_tokens_6572 SET generation=generation+1,state=CASE WHEN state='blocked' THEN 'blocked' ELSE 'resume_required' END,updated_at=NEW.updated_at WHERE token_id=NEW.token_id; UPDATE owner_lifecycle_campaigns_6572 SET generation=generation+1,token_authorization_generation=0,state=CASE WHEN state='blocked' THEN 'blocked' ELSE 'resume_required' END,updated_at=NEW.updated_at WHERE token_id=NEW.token_id; END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_claim_insert_6572 BEFORE INSERT ON requests
WHEN (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=NEW.token_id)) AND NOT (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 lc_l JOIN faucet_tokens lc_t ON lc_t.id=lc_l.token_id JOIN wallet_token_publication_6569 lc_p ON lc_p.token_id=lc_l.token_id JOIN token_registrations lc_r ON lc_r.id=lc_l.registration_id WHERE lc_l.token_id=NEW.token_id AND lc_l.state='enabled' AND lc_l.held=0 AND EXISTS(SELECT 1 FROM owner_lifecycle_runtime_6572 rt WHERE rt.id=1 AND rt.active=1 AND rt.chain_id=lc_l.chain_id AND (lc_l.authority_mechanism='owner()' OR lc_l.authority_mechanism='access_control:'||rt.role_hash)) AND lc_t.enabled=1 AND lc_t.source='wallet_registration' AND lc_t.token_type='erc20' AND lower(lc_t.owner_address)=lc_l.owner_address AND lower(lc_t.token_address)=lc_l.token_contract AND lc_p.listed=1 AND lc_p.curation_status IN ('provisional','curated') AND lower(lc_p.owner_address)=lc_l.owner_address AND lower(lc_p.token_address)=lc_l.token_contract AND lc_r.status='approved' AND lc_r.token_id=lc_l.token_id AND lower(lc_r.owner_address)=lc_l.owner_address AND lower(lc_r.token_address)=lc_l.token_contract) AND EXISTS(SELECT 1 FROM owner_lifecycle_campaigns_6572 lc_c JOIN campaigns lc_b ON lc_b.id=lc_c.campaign_id JOIN owner_lifecycle_tokens_6572 lc_l ON lc_l.token_id=lc_c.token_id WHERE lc_c.campaign_id=NEW.campaign_id AND lc_c.token_id=NEW.token_id AND lc_c.state='enabled' AND lc_c.held=0 AND lc_b.enabled=1 AND lc_b.token_id=lc_c.token_id AND lower(lc_b.owner_address)=lc_c.owner_address AND lc_c.owner_address=lc_l.owner_address AND lc_c.token_authorization_generation=lc_l.generation))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_blocked'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_signed_insert_6572 BEFORE INSERT ON signed_transaction_attempts
WHEN EXISTS(SELECT 1 FROM requests r WHERE r.id=NEW.claim_id AND (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=r.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=r.token_id)) AND NOT (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 lc_l JOIN faucet_tokens lc_t ON lc_t.id=lc_l.token_id JOIN wallet_token_publication_6569 lc_p ON lc_p.token_id=lc_l.token_id JOIN token_registrations lc_r ON lc_r.id=lc_l.registration_id WHERE lc_l.token_id=r.token_id AND lc_l.state='enabled' AND lc_l.held=0 AND EXISTS(SELECT 1 FROM owner_lifecycle_runtime_6572 rt WHERE rt.id=1 AND rt.active=1 AND rt.chain_id=lc_l.chain_id AND (lc_l.authority_mechanism='owner()' OR lc_l.authority_mechanism='access_control:'||rt.role_hash)) AND lc_t.enabled=1 AND lc_t.source='wallet_registration' AND lc_t.token_type='erc20' AND lower(lc_t.owner_address)=lc_l.owner_address AND lower(lc_t.token_address)=lc_l.token_contract AND lc_p.listed=1 AND lc_p.curation_status IN ('provisional','curated') AND lower(lc_p.owner_address)=lc_l.owner_address AND lower(lc_p.token_address)=lc_l.token_contract AND lc_r.status='approved' AND lc_r.token_id=lc_l.token_id AND lower(lc_r.owner_address)=lc_l.owner_address AND lower(lc_r.token_address)=lc_l.token_contract) AND EXISTS(SELECT 1 FROM owner_lifecycle_campaigns_6572 lc_c JOIN campaigns lc_b ON lc_b.id=lc_c.campaign_id JOIN owner_lifecycle_tokens_6572 lc_l ON lc_l.token_id=lc_c.token_id WHERE lc_c.campaign_id=r.campaign_id AND lc_c.token_id=r.token_id AND lc_c.state='enabled' AND lc_c.held=0 AND lc_b.enabled=1 AND lc_b.token_id=lc_c.token_id AND lower(lc_b.owner_address)=lc_c.owner_address AND lc_c.owner_address=lc_l.owner_address AND lc_c.token_authorization_generation=lc_l.generation)))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_blocked'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_broadcast_insert_6572 BEFORE INSERT ON broadcast_inflight
WHEN EXISTS(SELECT 1 FROM requests r WHERE r.id=NEW.claim_id AND (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=r.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=r.token_id)) AND NOT (EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 lc_l JOIN faucet_tokens lc_t ON lc_t.id=lc_l.token_id JOIN wallet_token_publication_6569 lc_p ON lc_p.token_id=lc_l.token_id JOIN token_registrations lc_r ON lc_r.id=lc_l.registration_id WHERE lc_l.token_id=r.token_id AND lc_l.state='enabled' AND lc_l.held=0 AND EXISTS(SELECT 1 FROM owner_lifecycle_runtime_6572 rt WHERE rt.id=1 AND rt.active=1 AND rt.chain_id=lc_l.chain_id AND (lc_l.authority_mechanism='owner()' OR lc_l.authority_mechanism='access_control:'||rt.role_hash)) AND lc_t.enabled=1 AND lc_t.source='wallet_registration' AND lc_t.token_type='erc20' AND lower(lc_t.owner_address)=lc_l.owner_address AND lower(lc_t.token_address)=lc_l.token_contract AND lc_p.listed=1 AND lc_p.curation_status IN ('provisional','curated') AND lower(lc_p.owner_address)=lc_l.owner_address AND lower(lc_p.token_address)=lc_l.token_contract AND lc_r.status='approved' AND lc_r.token_id=lc_l.token_id AND lower(lc_r.owner_address)=lc_l.owner_address AND lower(lc_r.token_address)=lc_l.token_contract) AND EXISTS(SELECT 1 FROM owner_lifecycle_campaigns_6572 lc_c JOIN campaigns lc_b ON lc_b.id=lc_c.campaign_id JOIN owner_lifecycle_tokens_6572 lc_l ON lc_l.token_id=lc_c.token_id WHERE lc_c.campaign_id=r.campaign_id AND lc_c.token_id=r.token_id AND lc_c.state='enabled' AND lc_c.held=0 AND lc_b.enabled=1 AND lc_b.token_id=lc_c.token_id AND lower(lc_b.owner_address)=lc_c.owner_address AND lc_c.owner_address=lc_l.owner_address AND lc_c.token_authorization_generation=lc_l.generation)))
BEGIN SELECT RAISE(ABORT,'owner_lifecycle_blocked'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_legacy_campaign_key_6572 BEFORE INSERT ON owner_campaign_request_results
WHEN EXISTS(SELECT 1 FROM owner_intent_attempts_6572 WHERE owner_address=lower(NEW.owner_address) AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT,'request_key_conflict'); END;

-- migration:single-statement
CREATE TRIGGER owner_lifecycle_legacy_resource_key_6572 BEFORE INSERT ON wallet_owner_resource_receipts_6569
WHEN EXISTS(SELECT 1 FROM owner_intent_attempts_6572 WHERE owner_address=lower(NEW.owner_address) AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT,'request_key_conflict'); END;

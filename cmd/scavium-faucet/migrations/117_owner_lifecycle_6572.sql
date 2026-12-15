-- 6572-r2 development: owner lifecycle control (no new money ledger).
-- Bootstrap and all transitions are performed under the intent writer.
CREATE TABLE owner_lifecycle_tokens_6572 (
 token_id TEXT PRIMARY KEY REFERENCES faucet_tokens(id),
 registration_id TEXT NOT NULL UNIQUE REFERENCES token_registrations(id),
 owner_address TEXT NOT NULL CHECK(length(owner_address)=42 AND owner_address=lower(owner_address)),
 token_contract TEXT NOT NULL UNIQUE CHECK(length(token_contract)=42 AND token_contract=lower(token_contract)),
 chain_id TEXT NOT NULL,
 authority_mechanism TEXT NOT NULL,
 approval_audit_id INTEGER NOT NULL UNIQUE REFERENCES admin_audit_logs(id),
 identity_sha256 TEXT NOT NULL CHECK(length(identity_sha256)=64),
 generation INTEGER NOT NULL CHECK(typeof(generation)='integer' AND generation>0),
 state TEXT NOT NULL CHECK(state IN ('preparation','enabled','owner_disabled','resume_required','blocked')),
 held INTEGER NOT NULL CHECK(held IN (0,1)),
 updated_at TEXT NOT NULL,
 CHECK(held=0 OR state='resume_required')
);
CREATE TABLE owner_lifecycle_campaigns_6572 (
 campaign_id TEXT PRIMARY KEY REFERENCES campaigns(id),
 token_id TEXT NOT NULL REFERENCES owner_lifecycle_tokens_6572(token_id),
 owner_address TEXT NOT NULL CHECK(length(owner_address)=42 AND owner_address=lower(owner_address)),
 generation INTEGER NOT NULL CHECK(typeof(generation)='integer' AND generation>0),
 token_authorization_generation INTEGER NOT NULL CHECK(typeof(token_authorization_generation)='integer' AND token_authorization_generation>=0),
 state TEXT NOT NULL CHECK(state IN ('draft','enabled','owner_disabled','resume_required','blocked')),
 held INTEGER NOT NULL CHECK(held IN (0,1)),
 updated_at TEXT NOT NULL,
 CHECK(held=0 OR state='resume_required'),
 CHECK(state<>'enabled' OR token_authorization_generation>0)
);
CREATE TABLE owner_lifecycle_blocked_6572 (
 token_id TEXT PRIMARY KEY REFERENCES faucet_tokens(id),
 reason TEXT NOT NULL CHECK(reason IN ('registration_ineligible','authority_conflict','publication_suspended','publication_withdrawn')),
 recorded_at TEXT NOT NULL
);
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_token_no_delete_6572 BEFORE DELETE ON owner_lifecycle_tokens_6572
BEGIN SELECT RAISE(ABORT,'owner lifecycle retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_token_no_replace_6572 BEFORE INSERT ON owner_lifecycle_tokens_6572
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id OR registration_id=NEW.registration_id OR token_contract=NEW.token_contract OR approval_audit_id=NEW.approval_audit_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=NEW.token_id)
BEGIN SELECT RAISE(ABORT,'owner lifecycle identity retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_token_transition_6572 BEFORE UPDATE ON owner_lifecycle_tokens_6572
WHEN OLD.token_id<>NEW.token_id OR OLD.registration_id<>NEW.registration_id OR OLD.owner_address<>NEW.owner_address OR OLD.token_contract<>NEW.token_contract OR OLD.chain_id<>NEW.chain_id OR OLD.authority_mechanism<>NEW.authority_mechanism OR OLD.approval_audit_id<>NEW.approval_audit_id OR OLD.identity_sha256<>NEW.identity_sha256 OR NEW.generation<>OLD.generation+1 OR OLD.state='blocked' AND NEW.state<>'blocked'
BEGIN SELECT RAISE(ABORT,'invalid owner lifecycle transition'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_campaign_no_delete_6572 BEFORE DELETE ON owner_lifecycle_campaigns_6572
BEGIN SELECT RAISE(ABORT,'owner campaign lifecycle retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_campaign_no_replace_6572 BEFORE INSERT ON owner_lifecycle_campaigns_6572
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_campaigns_6572 WHERE campaign_id=NEW.campaign_id)
BEGIN SELECT RAISE(ABORT,'owner campaign lifecycle retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_campaign_transition_6572 BEFORE UPDATE ON owner_lifecycle_campaigns_6572
WHEN OLD.campaign_id<>NEW.campaign_id OR OLD.token_id<>NEW.token_id OR OLD.owner_address<>NEW.owner_address OR NEW.generation<>OLD.generation+1 OR OLD.state='blocked' AND NEW.state<>'blocked'
BEGIN SELECT RAISE(ABORT,'invalid owner campaign lifecycle transition'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_blocked_no_update_6572 BEFORE UPDATE ON owner_lifecycle_blocked_6572
BEGIN SELECT RAISE(ABORT,'blocked lifecycle retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_blocked_no_delete_6572 BEFORE DELETE ON owner_lifecycle_blocked_6572
BEGIN SELECT RAISE(ABORT,'blocked lifecycle retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_blocked_no_replace_6572 BEFORE INSERT ON owner_lifecycle_blocked_6572
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_blocked_6572 WHERE token_id=NEW.token_id) OR EXISTS(SELECT 1 FROM owner_lifecycle_tokens_6572 WHERE token_id=NEW.token_id)
BEGIN SELECT RAISE(ABORT,'blocked lifecycle retained'); END;
CREATE TABLE owner_lifecycle_bootstrap_6572 (
 id INTEGER PRIMARY KEY CHECK(id=1),
 completed_at TEXT NOT NULL
);
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_bootstrap_no_update_6572 BEFORE UPDATE ON owner_lifecycle_bootstrap_6572
BEGIN SELECT RAISE(ABORT,'owner lifecycle bootstrap retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_bootstrap_no_delete_6572 BEFORE DELETE ON owner_lifecycle_bootstrap_6572
BEGIN SELECT RAISE(ABORT,'owner lifecycle bootstrap retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_bootstrap_no_replace_6572 BEFORE INSERT ON owner_lifecycle_bootstrap_6572
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_bootstrap_6572)
BEGIN SELECT RAISE(ABORT,'owner lifecycle bootstrap retained'); END;
CREATE TABLE owner_lifecycle_admin_receipts_6572 (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('token','campaign')),
 resource_id TEXT NOT NULL,
 request_sha256 TEXT NOT NULL CHECK(length(request_sha256)=64),
 result_version TEXT NOT NULL CHECK(length(result_version)=71),
 audit_id INTEGER NOT NULL UNIQUE REFERENCES admin_audit_logs(id),
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor,request_key)
);
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_admin_receipt_no_update_6572 BEFORE UPDATE ON owner_lifecycle_admin_receipts_6572
BEGIN SELECT RAISE(ABORT,'owner lifecycle admin receipt retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_admin_receipt_no_delete_6572 BEFORE DELETE ON owner_lifecycle_admin_receipts_6572
BEGIN SELECT RAISE(ABORT,'owner lifecycle admin receipt retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_lifecycle_admin_receipt_no_replace_6572 BEFORE INSERT ON owner_lifecycle_admin_receipts_6572
WHEN EXISTS(SELECT 1 FROM owner_lifecycle_admin_receipts_6572 WHERE actor=NEW.actor AND request_key=NEW.request_key OR audit_id=NEW.audit_id)
BEGIN SELECT RAISE(ABORT,'owner lifecycle admin receipt retained'); END;

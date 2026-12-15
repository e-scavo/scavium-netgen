-- Impl26/6572 r2: durable owner-intent control; no balances or legacy rewrites.
-- An independent singleton UPDATE is the first writer statement, before any
-- read of attempts/receipts. All authorizations use one serialized SQLite DB.
CREATE TABLE owner_intent_writer_6572 (
 id INTEGER PRIMARY KEY CHECK(id=1),
 guard INTEGER NOT NULL CHECK(guard=1)
);
INSERT INTO owner_intent_writer_6572(id,guard) VALUES(1,1);

CREATE TABLE owner_intent_attempts_6572 (
 owner_address TEXT NOT NULL CHECK(length(owner_address)=42 AND owner_address=lower(owner_address)),
 request_key TEXT NOT NULL CHECK(length(request_key) BETWEEN 1 AND 128),
 generation INTEGER NOT NULL CHECK(typeof(generation)='integer' AND generation>0),
 token_id TEXT NOT NULL,
 operation TEXT NOT NULL CHECK(operation IN ('campaign_create','campaign_update','campaign_disable','token_enable_verified','campaign_enable_verified','token_disable','funding_deposit')),
 resource_id TEXT NOT NULL,
 request_sha256 TEXT NOT NULL CHECK(length(request_sha256)=64),
 intent_sha256 TEXT NOT NULL CHECK(length(intent_sha256)=64),
 challenge_id TEXT NOT NULL UNIQUE CHECK(length(challenge_id)=40),
 nonce TEXT NOT NULL UNIQUE CHECK(length(nonce)=64),
 challenge_json TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('issued','running','aborted','committed','fenced')),
 issued_at TEXT NOT NULL,
 expires_at TEXT NOT NULL,
 deadline_at TEXT NOT NULL,
 admitted_at TEXT,
 terminal_at TEXT,
 PRIMARY KEY(owner_address,request_key,generation),
 CHECK((state='issued' AND admitted_at IS NULL AND terminal_at IS NULL) OR
       (state='running' AND admitted_at IS NOT NULL AND terminal_at IS NULL) OR
       (state='committed' AND admitted_at IS NOT NULL AND terminal_at IS NOT NULL) OR
       (state IN ('aborted','fenced') AND terminal_at IS NOT NULL))
);
CREATE UNIQUE INDEX owner_intent_current_active_key_6572 ON owner_intent_attempts_6572(owner_address,request_key) WHERE state IN ('issued','running');
CREATE UNIQUE INDEX owner_intent_current_active_cycle_6572 ON owner_intent_attempts_6572(owner_address,token_id) WHERE state IN ('issued','running') AND operation<>'funding_deposit';
CREATE UNIQUE INDEX owner_intent_single_commit_6572 ON owner_intent_attempts_6572(owner_address,request_key) WHERE state='committed';
CREATE INDEX owner_intent_cycle_lookup_6572 ON owner_intent_attempts_6572(owner_address,token_id,state);
-- migration:single-statement
CREATE TRIGGER owner_intent_attempt_immutable_6572 BEFORE UPDATE ON owner_intent_attempts_6572
WHEN NEW.owner_address<>OLD.owner_address OR NEW.request_key<>OLD.request_key OR NEW.generation<>OLD.generation OR NEW.token_id<>OLD.token_id OR NEW.operation<>OLD.operation OR NEW.resource_id<>OLD.resource_id OR NEW.request_sha256<>OLD.request_sha256 OR NEW.intent_sha256<>OLD.intent_sha256 OR NEW.challenge_id<>OLD.challenge_id OR NEW.nonce<>OLD.nonce OR NEW.challenge_json<>OLD.challenge_json OR NEW.issued_at<>OLD.issued_at OR NEW.expires_at<>OLD.expires_at
OR NOT ((OLD.state='issued' AND NEW.state IN ('running','fenced','aborted')) OR (OLD.state='running' AND NEW.state IN ('committed','fenced','aborted')) OR (OLD.state='aborted' AND NEW.state='fenced'))
OR (OLD.state<>'issued' AND (NEW.admitted_at IS NOT OLD.admitted_at OR NEW.deadline_at<>OLD.deadline_at))
BEGIN SELECT RAISE(ABORT,'owner intent immutable or invalid transition'); END;
-- migration:single-statement
CREATE TRIGGER owner_intent_attempt_no_delete_6572 BEFORE DELETE ON owner_intent_attempts_6572
BEGIN SELECT RAISE(ABORT,'owner intent history retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_intent_attempt_no_replace_6572 BEFORE INSERT ON owner_intent_attempts_6572
WHEN EXISTS(SELECT 1 FROM owner_intent_attempts_6572 WHERE (owner_address=NEW.owner_address AND request_key=NEW.request_key AND generation=NEW.generation) OR challenge_id=NEW.challenge_id OR nonce=NEW.nonce
 OR (owner_address=NEW.owner_address AND request_key=NEW.request_key AND ((state IN ('issued','running') AND NEW.state IN ('issued','running')) OR (state='committed' AND NEW.state='committed')))
 OR (owner_address=NEW.owner_address AND token_id=NEW.token_id AND operation<>'funding_deposit' AND NEW.operation<>'funding_deposit' AND state IN ('issued','running') AND NEW.state IN ('issued','running')))
BEGIN SELECT RAISE(ABORT,'owner intent history retained'); END;
CREATE TABLE owner_intent_receipts_6572 (
 owner_address TEXT NOT NULL,
 request_key TEXT NOT NULL,
 generation INTEGER NOT NULL,
 committed_at TEXT NOT NULL,
 result_version TEXT,
 audit_id INTEGER REFERENCES admin_audit_logs(id),
 deposit_hash TEXT REFERENCES owner_campaign_funding_deposits_6562(tx_hash),
 PRIMARY KEY(owner_address,request_key),
 FOREIGN KEY(owner_address,request_key,generation) REFERENCES owner_intent_attempts_6572(owner_address,request_key,generation),
 CHECK((audit_id IS NOT NULL AND result_version IS NOT NULL AND deposit_hash IS NULL) OR (deposit_hash IS NOT NULL AND result_version IS NULL AND audit_id IS NULL))
);
-- migration:single-statement
CREATE TRIGGER owner_intent_receipt_no_update_6572 BEFORE UPDATE ON owner_intent_receipts_6572
BEGIN SELECT RAISE(ABORT,'owner intent receipt immutable'); END;
-- migration:single-statement
CREATE TRIGGER owner_intent_receipt_no_delete_6572 BEFORE DELETE ON owner_intent_receipts_6572
BEGIN SELECT RAISE(ABORT,'owner intent receipt immutable'); END;
-- migration:single-statement
CREATE TRIGGER owner_intent_receipt_no_replace_6572 BEFORE INSERT ON owner_intent_receipts_6572
WHEN EXISTS(SELECT 1 FROM owner_intent_receipts_6572 WHERE owner_address=NEW.owner_address AND request_key=NEW.request_key)
BEGIN SELECT RAISE(ABORT,'owner intent receipt immutable'); END;

-- Positive policies are immutable authorization evidence, never credit.
CREATE TABLE owner_funding_policies_6572 (
 policy_id TEXT PRIMARY KEY NOT NULL CHECK(length(policy_id)=36),
 owner_address TEXT NOT NULL CHECK(length(owner_address)=42 AND owner_address=lower(owner_address)),
 campaign_id TEXT NOT NULL,
 token_id TEXT NOT NULL,
 registration_id TEXT NOT NULL,
 revision TEXT NOT NULL CHECK(length(revision)=71),
 issued_at TEXT NOT NULL,
 expires_at TEXT NOT NULL,
 record_json TEXT NOT NULL
);
CREATE INDEX owner_funding_policies_owner_6572 ON owner_funding_policies_6572(owner_address,campaign_id,issued_at);
-- migration:single-statement
CREATE TRIGGER owner_funding_policy_no_update_6572 BEFORE UPDATE ON owner_funding_policies_6572
BEGIN SELECT RAISE(ABORT,'owner funding policy immutable'); END;
-- migration:single-statement
CREATE TRIGGER owner_funding_policy_no_delete_6572 BEFORE DELETE ON owner_funding_policies_6572
BEGIN SELECT RAISE(ABORT,'owner funding policy retained'); END;
-- migration:single-statement
CREATE TRIGGER owner_funding_policy_no_replace_6572 BEFORE INSERT ON owner_funding_policies_6572
WHEN EXISTS(SELECT 1 FROM owner_funding_policies_6572 WHERE policy_id=NEW.policy_id)
BEGIN SELECT RAISE(ABORT,'owner funding policy immutable'); END;

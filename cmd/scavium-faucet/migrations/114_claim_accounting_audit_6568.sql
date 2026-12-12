-- One receipt-bound repair per already-confirmed claim. This records changes
-- to derived accounting only; signed journals and request identity are retained.
CREATE TABLE IF NOT EXISTS claim_accounting_audit_6568 (
  plan_sha256 TEXT PRIMARY KEY NOT NULL CHECK(length(plan_sha256)=64),
  claim_id TEXT NOT NULL UNIQUE REFERENCES requests(id),
  tx_hash TEXT NOT NULL,
  operator TEXT NOT NULL,
  plan_json TEXT NOT NULL,
  before_sha256 TEXT NOT NULL CHECK(length(before_sha256)=64),
  after_sha256 TEXT NOT NULL CHECK(length(after_sha256)=64),
  created_at TEXT NOT NULL
);
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS claim_accounting_audit_no_update_6568
BEFORE UPDATE ON claim_accounting_audit_6568
BEGIN SELECT RAISE(ABORT,'accounting repair audit is append-only'); END;
CREATE TRIGGER IF NOT EXISTS claim_accounting_audit_no_delete_6568
BEFORE DELETE ON claim_accounting_audit_6568
BEGIN SELECT RAISE(ABORT,'accounting repair audit is append-only'); END;

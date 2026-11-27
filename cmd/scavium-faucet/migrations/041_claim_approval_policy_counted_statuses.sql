-- Iter3320: persist the status filter actually used to count budget consumption.
-- Legacy snapshots remain version 0: never synthesize an original status set.
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN counted_statuses_json_3320 TEXT;
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN status_evidence_version_3320 INTEGER NOT NULL DEFAULT 0 CHECK(status_evidence_version_3320 IN (0,1));

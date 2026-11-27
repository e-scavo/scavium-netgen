-- Iter3318: persist pre-approval budget consumption observed under the
-- claim writer's SQLite write lock. NULL means branch not evaluated, not zero.
-- Legacy snapshot rows remain version 0 and MUST NOT be backfilled.
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN daily_used_before_3318 TEXT;
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN campaign_used_before_3318 TEXT;
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN usage_evidence_version_3318 INTEGER NOT NULL DEFAULT 0 CHECK(usage_evidence_version_3318 IN (0,1));

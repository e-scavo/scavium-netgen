-- Iter3304: record the campaign eligibility decision and original validity window.
-- No historical backfill: unknown old policy is not current policy.
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN eligibility_branch_3304 TEXT NOT NULL DEFAULT 'unknown';
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN campaign_starts_at_3304 TEXT;
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN campaign_ends_at_3304 TEXT;

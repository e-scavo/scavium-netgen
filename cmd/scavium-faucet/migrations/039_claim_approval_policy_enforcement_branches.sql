-- Iter3313: capture approval-time budget enforcement and invitation redemption
-- decisions, not guesses based on mutable current campaign configuration.
-- Legacy snapshot rows default to zero; only snapshots created by the new
-- writer may be interpreted as complete for these newly introduced fields.
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN daily_budget_enforced_3313 INTEGER NOT NULL DEFAULT 0 CHECK(daily_budget_enforced_3313 IN (0,1));
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN campaign_budget_enforced_3313 INTEGER NOT NULL DEFAULT 0 CHECK(campaign_budget_enforced_3313 IN (0,1));
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN invitation_redeemed_3313 INTEGER NOT NULL DEFAULT 0 CHECK(invitation_redeemed_3313 IN (0,1));
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN enforcement_evidence_version_3313 INTEGER NOT NULL DEFAULT 0 CHECK(enforcement_evidence_version_3313 IN (0,1));

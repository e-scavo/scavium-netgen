-- Iter3300: immutable, partial approval-time policy provenance for new claims.
-- Legacy requests intentionally have no row; never backfill from mutable policy.
CREATE TABLE IF NOT EXISTS claim_approval_policy_snapshots_3300 (
  claim_id TEXT PRIMARY KEY NOT NULL REFERENCES requests(id) ON DELETE RESTRICT,
  campaign_id TEXT NOT NULL,
  campaign_scope TEXT NOT NULL,
  campaign_token_id TEXT NOT NULL,
  daily_budget_wei TEXT,
  campaign_budget_wei TEXT,
  approved_at TEXT NOT NULL
);

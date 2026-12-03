-- migration:single-statement
-- Approval-time immutable provenance was protected against UPDATE and DELETE,
-- but SQLite REPLACE bypasses DELETE triggers by default. This guard reserves
-- the snapshot claim_id and does not backfill legacy requests without evidence.
CREATE TRIGGER IF NOT EXISTS trg_approval_snapshot_no_replace_097
BEFORE INSERT ON claim_approval_policy_snapshots_3300
WHEN EXISTS (SELECT 1 FROM claim_approval_policy_snapshots_3300 WHERE claim_id=NEW.claim_id)
BEGIN SELECT RAISE(ABORT, 'approval snapshot cannot be replaced'); END;

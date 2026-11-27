-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS approval_snapshot_3300_no_delete
BEFORE DELETE ON claim_approval_policy_snapshots_3300
BEGIN SELECT RAISE(ABORT, 'approval snapshot immutable'); END;

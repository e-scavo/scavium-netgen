-- migration:single-statement
-- Every audited policy change invalidates prior keyed replays.
CREATE TRIGGER IF NOT EXISTS admin_policy_revision_audit_insert
AFTER INSERT ON admin_audit_logs
WHEN NEW.action IN ('set_runtime_policy','clear_runtime_policy')
BEGIN
 UPDATE admin_runtime_policy_revision SET revision=revision+1 WHERE singleton=1;
END;

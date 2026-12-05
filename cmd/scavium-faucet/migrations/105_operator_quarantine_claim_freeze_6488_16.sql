-- migration:single-statement
-- No admin retry/cancel, worker or out-of-band ordinary UPDATE may revive this ID.
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_claim_freeze_6488_16
BEFORE UPDATE ON requests
WHEN EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE q.claim_id=OLD.id)
BEGIN SELECT RAISE(ABORT, 'operator quarantined claim immutable'); END;

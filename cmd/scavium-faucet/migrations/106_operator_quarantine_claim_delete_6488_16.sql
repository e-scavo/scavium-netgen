-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_claim_no_delete_6488_16
BEFORE DELETE ON requests
WHEN EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE q.claim_id=OLD.id)
BEGIN SELECT RAISE(ABORT, 'operator quarantined claim cannot be deleted'); END;

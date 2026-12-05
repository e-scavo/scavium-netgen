-- migration:single-statement
-- No signed journal may be attached to a quarantined claim after review.
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_signed_insert_6488_16
BEFORE INSERT ON signed_transaction_attempts
WHEN EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE q.claim_id=NEW.claim_id)
BEGIN SELECT RAISE(ABORT, 'no signed payout for quarantined claim'); END;

-- migration:single-statement
-- Unknown-outcome quarantine never converts into a transaction via this DB.
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_transaction_insert_6488_16
BEFORE INSERT ON transactions
WHEN EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE q.claim_id=NEW.request_id)
BEGIN SELECT RAISE(ABORT, 'no payout journal for quarantined claim'); END;

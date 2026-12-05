-- migration:single-statement
-- Block ALL new claims to the ambiguous recipient, regardless of token or key.
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_address_insert_6488_16
BEFORE INSERT ON requests
WHEN EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE LOWER(q.recipient)=LOWER(NEW.address))
BEGIN SELECT RAISE(ABORT, 'recipient under manual payout quarantine'); END;

-- migration:single-statement
-- Also stop pre-existing queued claims of this recipient from reserving a payout.
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_address_update_6488_16
BEFORE UPDATE OF address,status ON requests
WHEN NOT EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE q.claim_id=OLD.id)
 AND NEW.status IN ('queued','sending')
 AND EXISTS(SELECT 1 FROM operator_sending_quarantine_6488_16 q WHERE LOWER(q.recipient)=LOWER(NEW.address))
BEGIN SELECT RAISE(ABORT, 'recipient under manual payout quarantine'); END;

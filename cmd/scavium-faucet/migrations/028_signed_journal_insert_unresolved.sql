-- migration:single-statement
-- Iter2591: a versioned payout journal must enter recovery inventory as
-- unresolved. A direct SQL insert with resolved_at prepopulated could bypass
-- the UPDATE-only resolution fences and hide a broadcast from restart logic.
-- Version-0 historical maintenance is deliberately unchanged.
CREATE TRIGGER IF NOT EXISTS signed_journal_insert_unresolved_2591
BEFORE INSERT ON signed_transaction_attempts
FOR EACH ROW
WHEN NEW.resolved_at IS NOT NULL
 AND EXISTS (SELECT 1 FROM requests WHERE id=NEW.claim_id AND signed_payout_reservation_version=1)
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal must be inserted unresolved');
END;

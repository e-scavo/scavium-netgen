-- migration:single-statement
-- Iter2589: once a versioned signed attempt has been resolved, its
-- resolution evidence must never be cleared or rewritten. This protects
-- the durable replay fence across process crashes and direct SQL writers.
-- ACK only transitions NULL to a timestamp; repeated identical writes
-- are harmless. Historical version-0 repair semantics are unchanged.
CREATE TRIGGER IF NOT EXISTS signed_journal_resolution_monotonic_2589
BEFORE UPDATE OF resolved_at ON signed_transaction_attempts
FOR EACH ROW
WHEN OLD.resolved_at IS NOT NULL
 AND NEW.resolved_at IS NOT OLD.resolved_at
 AND EXISTS (SELECT 1 FROM requests WHERE id=OLD.claim_id AND signed_payout_reservation_version=1)
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal resolution is immutable');
END;

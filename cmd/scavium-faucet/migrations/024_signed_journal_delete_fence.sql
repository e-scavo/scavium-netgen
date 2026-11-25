-- migration:single-statement
-- Iter2587: deleting a committed signed attempt would erase the recovery
-- fence and permit an otherwise forbidden second broadcast. The journal
-- must survive ACK and restart for every versioned payout.
CREATE TRIGGER IF NOT EXISTS signed_attempt_delete_fence_2587
BEFORE DELETE ON signed_transaction_attempts
FOR EACH ROW
WHEN EXISTS (SELECT 1 FROM requests WHERE id=OLD.claim_id AND signed_payout_reservation_version=1)
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal cannot be deleted');
END;

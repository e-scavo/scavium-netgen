-- migration:single-statement
-- Iter2588: deleting a versioned request with a signed attempt would orphan
-- its durable authorization and could bypass the journal delete fence.
-- Ordinary state transitions, ACK and legacy maintenance remain allowed.
CREATE TRIGGER IF NOT EXISTS signed_claim_delete_fence_2588
BEFORE DELETE ON requests
FOR EACH ROW
WHEN OLD.signed_payout_reservation_version=1
 AND EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id=OLD.id)
BEGIN
 SELECT RAISE(ABORT, 'versioned claim with signed journal cannot be deleted');
END;

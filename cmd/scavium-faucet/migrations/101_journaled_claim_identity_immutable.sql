-- migration:single-statement
-- The journal's claim_id is durable authority. Direct UPDATE of a journaled
-- request's primary identity or deduplication key can orphan its journal or
-- make previously consumed idempotency keys appear unused. Preserve version-0
-- historic repair and ordinary versioned status/ACK transitions.
CREATE TRIGGER IF NOT EXISTS trg_journaled_claim_identity_immutable_101
BEFORE UPDATE OF id,idempotency_key ON requests
WHEN OLD.signed_payout_reservation_version=1
 AND EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id=OLD.id)
 AND (NEW.id IS NOT OLD.id OR NEW.idempotency_key IS NOT OLD.idempotency_key)
BEGIN SELECT RAISE(ABORT, 'journaled claim identity is immutable'); END;

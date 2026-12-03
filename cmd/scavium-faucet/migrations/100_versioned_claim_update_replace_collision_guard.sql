-- migration:single-statement
-- UPDATE OR REPLACE of a legacy request may delete an unrelated journaled
-- versioned request through UNIQUE(id) or UNIQUE(idempotency_key), bypassing
-- the versioned request DELETE fence when recursive_triggers=OFF.
CREATE TRIGGER IF NOT EXISTS trg_versioned_claim_update_replace_collision_100
BEFORE UPDATE OF id,idempotency_key ON requests
WHEN EXISTS (
 SELECT 1 FROM requests protected
 JOIN signed_transaction_attempts j ON j.claim_id=protected.id
 WHERE protected.id<>OLD.id AND protected.signed_payout_reservation_version=1
 AND (protected.id=NEW.id OR (NEW.idempotency_key IS NOT NULL AND protected.idempotency_key=NEW.idempotency_key))
)
BEGIN SELECT RAISE(ABORT, 'cannot displace another versioned journaled claim'); END;

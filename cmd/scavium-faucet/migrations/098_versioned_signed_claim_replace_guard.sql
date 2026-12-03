-- migration:single-statement
-- A versioned request with a signed attempt must not be deleted implicitly by
-- INSERT OR REPLACE: foreign keys may still be satisfied after the replacement,
-- yet payout economics / immutable reservation could have been rewritten.
-- Guard both PRIMARY KEY(id) and UNIQUE(idempotency_key) collisions.
-- Historical version-0 requests retain their repair semantics.
CREATE TRIGGER IF NOT EXISTS trg_versioned_signed_claim_no_replace_098
BEFORE INSERT ON requests
WHEN EXISTS (
 SELECT 1 FROM requests old
 JOIN signed_transaction_attempts j ON j.claim_id=old.id
 WHERE old.signed_payout_reservation_version=1
   AND (old.id=NEW.id OR (NEW.idempotency_key IS NOT NULL AND old.idempotency_key=NEW.idempotency_key))
)
BEGIN SELECT RAISE(ABORT, 'versioned journaled claim cannot be replaced'); END;

-- migration:single-statement
-- UPDATE OR REPLACE of a legacy attempt's UNIQUE tx_hash or claim_id can
-- implicitly delete ANOTHER claim's versioned journal. BEFORE INSERT guard
-- 096 does not execute for UPDATE, and OLD may itself be legacy. Reject moves
-- colliding with an existing, distinct, versioned signed record.
CREATE TRIGGER IF NOT EXISTS trg_signed_journal_update_replace_collision_099
BEFORE UPDATE OF tx_hash,claim_id ON signed_transaction_attempts
WHEN EXISTS (
 SELECT 1 FROM signed_transaction_attempts protected
 JOIN requests owner ON owner.id=protected.claim_id
 WHERE protected.claim_id<>OLD.claim_id
   AND owner.signed_payout_reservation_version=1
   AND (protected.tx_hash=NEW.tx_hash OR protected.claim_id=NEW.claim_id)
)
BEGIN SELECT RAISE(ABORT, 'cannot displace another versioned signed journal'); END;

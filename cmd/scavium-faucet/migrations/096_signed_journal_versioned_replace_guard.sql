-- migration:single-statement
-- SQLite INSERT OR REPLACE can silently delete an existing signed attempt
-- without firing BEFORE DELETE (recursive_triggers=OFF), bypassing the durable
-- broadcast/recovery fence. Preserve version-0 maintenance, but never let a
-- journal for a versioned claim be displaced by claim_id OR unique tx_hash.
CREATE TRIGGER IF NOT EXISTS trg_signed_journal_versioned_no_replace_096
BEFORE INSERT ON signed_transaction_attempts
WHEN EXISTS (
 SELECT 1 FROM signed_transaction_attempts old
 JOIN requests owner ON owner.id=old.claim_id
 WHERE (old.claim_id=NEW.claim_id OR old.tx_hash=NEW.tx_hash)
 AND (owner.signed_payout_reservation_version=1
      OR EXISTS (SELECT 1 FROM requests n WHERE n.id=NEW.claim_id AND n.signed_payout_reservation_version=1))
)
BEGIN SELECT RAISE(ABORT, 'versioned signed journal key cannot be replaced'); END;

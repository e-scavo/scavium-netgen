-- migration:single-statement
-- Iter2595: a versioned payout journal must not be inserted with absent signed
-- bytes, nonce, chain, hash or sender identity. This SQL boundary covers
-- direct writers; Go still verifies cryptographic signatures and chain IDs.
CREATE TRIGGER IF NOT EXISTS signed_journal_insert_identity_shape_2595
BEFORE INSERT ON signed_transaction_attempts
FOR EACH ROW
WHEN EXISTS (SELECT 1 FROM requests WHERE id=NEW.claim_id AND signed_payout_reservation_version=1)
 AND (typeof(NEW.signed_tx)!='blob' OR length(NEW.signed_tx)=0
  OR typeof(NEW.nonce)!='integer' OR NEW.nonce<0
  OR typeof(NEW.chain_id)!='integer' OR NEW.chain_id<=0
  OR typeof(NEW.tx_hash)!='text' OR trim(NEW.tx_hash)=''
  OR typeof(NEW.sender_address)!='text' OR trim(NEW.sender_address)='')
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal requires nonempty typed identity');
END;

-- migration:single-statement
-- Iter2586: the durable signed payload is the authority for recovery.
-- Once a versioned claim has been prepared, neither another process nor a
-- maintenance SQL writer may rewrite its signature, nonce, sender, chain,
-- hash or preparation timestamp. ACK may still set resolved_at.
-- Legacy rows preserve their existing repair semantics.
CREATE TRIGGER IF NOT EXISTS signed_attempt_identity_immutable_2586
BEFORE UPDATE OF claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id, prepared_at ON signed_transaction_attempts
FOR EACH ROW
WHEN EXISTS (SELECT 1 FROM requests WHERE id=OLD.claim_id AND signed_payout_reservation_version=1)
 AND (NEW.claim_id IS NOT OLD.claim_id
 OR NEW.tx_hash IS NOT OLD.tx_hash
 OR NEW.signed_tx IS NOT OLD.signed_tx
 OR NEW.nonce IS NOT OLD.nonce
 OR NEW.sender_address IS NOT OLD.sender_address
 OR NEW.chain_id IS NOT OLD.chain_id
 OR NEW.prepared_at IS NOT OLD.prepared_at)
BEGIN
 SELECT RAISE(ABORT, 'signed journal identity is immutable');
END;

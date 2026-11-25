-- migration:single-statement
-- Iter2584: once a versioned reservation has a durable signed attempt,
-- its economic identity must not be rewritten by another SQLite connection.
-- Legacy (version 0) rows retain their historical repair contract.
-- IS NOT compares NULL and values safely; reject changes even if status moves.
CREATE TRIGGER IF NOT EXISTS requests_signed_economic_immutable_2584
BEFORE UPDATE OF address, amount_wei, token_type, token_address, token_id, token_decimals, token_symbol ON requests
FOR EACH ROW
WHEN OLD.signed_payout_reservation_version = 1
 AND EXISTS (SELECT 1 FROM signed_transaction_attempts WHERE claim_id = OLD.id)
 AND (NEW.address IS NOT OLD.address
   OR NEW.amount_wei IS NOT OLD.amount_wei
   OR NEW.token_type IS NOT OLD.token_type
   OR NEW.token_address IS NOT OLD.token_address
   OR NEW.token_id IS NOT OLD.token_id
   OR NEW.token_decimals IS NOT OLD.token_decimals
   OR NEW.token_symbol IS NOT OLD.token_symbol)
BEGIN
    SELECT RAISE(ABORT, 'signed payout economic reservation is immutable after journal');
END;

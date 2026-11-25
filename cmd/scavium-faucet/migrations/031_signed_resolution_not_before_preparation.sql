-- migration:single-statement
-- Iter2594: a versioned signed journal cannot be resolved before it was
-- prepared. A retroactive resolution can conceal an ambiguous broadcast
-- from startup reconciliation. The Go reconciliation path still performs
-- nanosecond-precision validation; SQLite julianday is a durable coarse gate.
CREATE TRIGGER IF NOT EXISTS signed_resolution_not_before_preparation_2594
BEFORE UPDATE OF resolved_at ON signed_transaction_attempts
FOR EACH ROW
WHEN NEW.resolved_at IS NOT NULL
 AND EXISTS (SELECT 1 FROM requests WHERE id=OLD.claim_id AND signed_payout_reservation_version=1)
 AND typeof(NEW.resolved_at)='text' AND typeof(OLD.prepared_at)='text'
 AND julianday(NEW.resolved_at) IS NOT NULL
 AND julianday(OLD.prepared_at) IS NOT NULL
 AND julianday(NEW.resolved_at) < julianday(OLD.prepared_at)
BEGIN
 SELECT RAISE(ABORT, 'signed journal resolution precedes preparation');
END;

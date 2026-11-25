-- migration:single-statement
-- Iter2593: the unresolved->resolved transition of a versioned journal must
-- carry a parseable, trimmed timestamp. Merely nonempty arbitrary strings
-- bypass the unresolved inventory while defeating recovery chronology.
-- Canonical RFC3339Nano and nanosecond ordering remain checked in Go.
CREATE TRIGGER IF NOT EXISTS signed_journal_resolution_timestamp_2593
BEFORE UPDATE OF resolved_at ON signed_transaction_attempts
FOR EACH ROW
WHEN NEW.resolved_at IS NOT NULL
 AND EXISTS (SELECT 1 FROM requests WHERE id=OLD.claim_id AND signed_payout_reservation_version=1)
 AND typeof(NEW.resolved_at) = 'text' AND trim(NEW.resolved_at) != ''
 AND (NEW.resolved_at != trim(NEW.resolved_at) OR julianday(NEW.resolved_at) IS NULL)
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal resolution requires parseable timestamp');
END;

-- migration:single-statement
-- Iter2592: direct SQL inserts must not create a versioned signed journal with
-- a missing or obviously malformed preparation timestamp. Such a record can
-- make recovery chronology ambiguous across restarts. Canonical RFC3339Nano
-- validation remains the responsibility of the Go recovery preflight.
CREATE TRIGGER IF NOT EXISTS signed_journal_insert_prepared_timestamp_2592
BEFORE INSERT ON signed_transaction_attempts
FOR EACH ROW
WHEN EXISTS (SELECT 1 FROM requests WHERE id=NEW.claim_id AND signed_payout_reservation_version=1)
 AND (typeof(NEW.prepared_at) != 'text' OR trim(NEW.prepared_at) = ''
      OR NEW.prepared_at != trim(NEW.prepared_at) OR julianday(NEW.prepared_at) IS NULL)
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal requires preparation timestamp');
END;

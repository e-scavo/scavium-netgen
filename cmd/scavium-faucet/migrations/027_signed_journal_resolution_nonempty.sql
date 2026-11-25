-- migration:single-statement
-- Iter2590: an empty or non-text resolution marker must never close a
-- versioned payout. Otherwise a journal can appear resolved while lacking
-- a usable timestamp, bypassing unresolved recovery inventory.
-- NULL remains valid until ACK; historical version-0 repairs are unchanged.
CREATE TRIGGER IF NOT EXISTS signed_journal_resolution_nonempty_2590
BEFORE UPDATE OF resolved_at ON signed_transaction_attempts
FOR EACH ROW
WHEN NEW.resolved_at IS NOT NULL
 AND (typeof(NEW.resolved_at) != 'text' OR trim(NEW.resolved_at) = '')
 AND EXISTS (SELECT 1 FROM requests WHERE id=OLD.claim_id AND signed_payout_reservation_version=1)
BEGIN
 SELECT RAISE(ABORT, 'versioned signed journal resolution must be nonempty text');
END;

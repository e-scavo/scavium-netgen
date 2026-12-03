-- migration:single-statement
-- REPLACE may delete a conflicting row without firing a DELETE trigger when
-- SQLite recursive_triggers is OFF. Prevent overwriting a sealed key even
-- through INSERT OR REPLACE; do not constrain pre-075 unsealed records.
CREATE TRIGGER IF NOT EXISTS trg_owner_campaign_receipt_sealed_replace_079
BEFORE INSERT ON owner_campaign_request_results
WHEN EXISTS (
 SELECT 1 FROM owner_campaign_request_results
 WHERE owner_address=NEW.owner_address AND request_key=NEW.request_key
   AND (receipt_kind <> '' OR receipt_sha256 <> '')
)
BEGIN
 SELECT RAISE(ABORT, 'sealed owner campaign receipt cannot be replaced');
END;

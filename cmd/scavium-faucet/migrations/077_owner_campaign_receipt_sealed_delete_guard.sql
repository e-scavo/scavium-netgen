-- migration:single-statement
-- A sealed idempotency key cannot be freed by DELETE and reused for a
-- different owner campaign operation. Legacy pre-075 unsealed receipts keep
-- their original lifecycle; this is not protection against DROP TRIGGER.
CREATE TRIGGER IF NOT EXISTS trg_owner_campaign_receipt_sealed_delete_077
BEFORE DELETE ON owner_campaign_request_results
WHEN OLD.receipt_kind <> '' OR OLD.receipt_sha256 <> ''
BEGIN
 SELECT RAISE(ABORT, 'sealed owner campaign receipt cannot be deleted');
END;

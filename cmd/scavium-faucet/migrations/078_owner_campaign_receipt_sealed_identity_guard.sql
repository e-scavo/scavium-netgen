-- migration:single-statement
-- Preserve the owner/key namespace of each sealed idempotency receipt.
-- Changing either field is effectively a DELETE from the original namespace.
CREATE TRIGGER IF NOT EXISTS trg_owner_campaign_receipt_sealed_identity_078
BEFORE UPDATE OF owner_address, request_key ON owner_campaign_request_results
WHEN (OLD.receipt_kind <> '' OR OLD.receipt_sha256 <> '')
     AND (NEW.owner_address <> OLD.owner_address OR NEW.request_key <> OLD.request_key)
BEGIN
 SELECT RAISE(ABORT, 'sealed owner campaign receipt identity immutable');
END;

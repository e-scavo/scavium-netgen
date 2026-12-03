-- migration:single-statement
-- Do not allow a newer sealed receipt to masquerade as an unsealed legacy row.
-- This guards ordinary SQL writers, not adversaries able to drop SQLite schema.
CREATE TRIGGER IF NOT EXISTS trg_owner_campaign_receipt_evidence_immutable_075
BEFORE UPDATE OF receipt_kind, receipt_sha256 ON owner_campaign_request_results
WHEN OLD.receipt_kind <> '' OR OLD.receipt_sha256 <> ''
BEGIN
 SELECT RAISE(ABORT, 'owner campaign receipt evidence immutable');
END;

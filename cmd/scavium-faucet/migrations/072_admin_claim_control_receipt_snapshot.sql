-- Iter5947: non-destructive, forward-only snapshot binding for new
-- administrative claim cancel/retry receipts. Historical receipts remain
-- readable with an empty digest (their old safeguards remain in effect).
ALTER TABLE admin_claim_control_results ADD COLUMN claim_snapshot_sha256 TEXT NOT NULL DEFAULT '';

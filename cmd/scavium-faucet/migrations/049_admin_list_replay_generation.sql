-- Persist the mutation generation to reject stale replay after delete/reinsert
-- or replacement with an identical payload. Legacy receipts fail closed.
ALTER TABLE admin_blocklist_request_results ADD COLUMN state_generation TEXT NOT NULL DEFAULT '';
ALTER TABLE admin_allowlist_request_results ADD COLUMN state_generation TEXT NOT NULL DEFAULT '';

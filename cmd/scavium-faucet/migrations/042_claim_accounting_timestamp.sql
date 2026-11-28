-- Impl26 iter3675: additive storage for an independent approval accounting timestamp.
-- Historical records cannot recover their true approval time; use their existing
-- created_at as a documented legacy fallback, not as evidence of approval time.
-- The accounting readers/writers must be migrated together before this field
-- becomes authoritative for budget decisions.
ALTER TABLE requests ADD COLUMN accounting_at_3675 TEXT;
UPDATE requests SET accounting_at_3675 = created_at WHERE accounting_at_3675 IS NULL;
CREATE INDEX IF NOT EXISTS idx_requests_accounting_at_3675 ON requests(accounting_at_3675);

-- Restores the case-insensitive historical claim lookup index described by
-- impl26 iteration 5696. SQLite's legacy BINARY index cannot satisfy
-- address = ? COLLATE NOCASE without a scan.
CREATE INDEX IF NOT EXISTS idx_requests_address_nocase_5696
ON requests(address COLLATE NOCASE);

-- Iter5938: bound legacy IPv6 compatibility scans to IPv6-shaped IP rows.
-- This is index-only: do not normalize, remove, or rewrite historical values.
CREATE INDEX IF NOT EXISTS idx_admin_blocklist_legacy_ipv6_5938
ON admin_blocklist(key_value)
WHERE key_type = 'ip' AND instr(key_value, ':') > 0;

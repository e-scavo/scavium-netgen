-- Monotonic fencing generation; never delete this row on release or expiry.
-- This coordinates processes sharing ONE SQLite database, not separate DB files.
CREATE TABLE IF NOT EXISTS reconciliation_fence (
 id INTEGER PRIMARY KEY CHECK (id = 1),
 generation INTEGER NOT NULL CHECK (generation >= 0),
 owner TEXT NOT NULL,
 expires_at TEXT NOT NULL
);
INSERT OR IGNORE INTO reconciliation_fence(id,generation,owner,expires_at)
VALUES (1,0,'','1970-01-01T00:00:00Z');

-- Durable runtime-policy request results and revision tracking (iter4257).
CREATE TABLE IF NOT EXISTS admin_runtime_policy_request_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 operation TEXT NOT NULL,
 payload_digest TEXT NOT NULL,
 result_revision INTEGER NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor, request_key)
);
CREATE TABLE IF NOT EXISTS admin_runtime_policy_revision (
 singleton INTEGER PRIMARY KEY CHECK(singleton=1),
 revision INTEGER NOT NULL CHECK(revision>=0)
);
INSERT OR IGNORE INTO admin_runtime_policy_revision(singleton,revision) VALUES(1,0);

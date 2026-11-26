-- Iter2695: a persisted RPC-in-flight barrier. A process crash deliberately
-- leaves this barrier set; never infer that a timed-out RPC was not accepted.
CREATE TABLE IF NOT EXISTS broadcast_inflight (
 id INTEGER PRIMARY KEY CHECK(id=1),
 claim_id TEXT NOT NULL,
 tx_hash TEXT NOT NULL
);

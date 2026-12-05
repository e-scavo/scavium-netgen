-- Operator-only conservative containment of an indeterminate network payout.
-- This is NOT a failed payout or permission to replay. Records are permanent.
CREATE TABLE IF NOT EXISTS operator_sending_quarantine_6488_16 (
 claim_id TEXT PRIMARY KEY NOT NULL REFERENCES requests(id),
 recipient TEXT NOT NULL,
 sender_address TEXT NOT NULL,
 chain_id INTEGER NOT NULL CHECK(chain_id > 0),
 original_updated_at TEXT NOT NULL,
 operator_id TEXT NOT NULL,
 evidence_sha256 TEXT NOT NULL CHECK(length(evidence_sha256) = 64),
 backup_sha256 TEXT NOT NULL CHECK(length(backup_sha256) = 64),
 decision TEXT NOT NULL CHECK(decision = 'quarantine_unknown_broadcast_no_journal'),
 decided_at TEXT NOT NULL
);

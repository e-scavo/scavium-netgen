-- migration:single-statement
-- Only a previously paused, journal-free claim can acquire an immutable marker.
CREATE TRIGGER IF NOT EXISTS trg_operator_quarantine_entry_guard_6488_16
BEFORE INSERT ON operator_sending_quarantine_6488_16
WHEN NOT EXISTS (
 SELECT 1 FROM requests r WHERE r.id=NEW.claim_id
 AND r.status='paused' AND r.reason='operator quarantine: network outcome unknown (6488.16)'
 AND LOWER(r.address)=LOWER(NEW.recipient)
 AND NOT EXISTS(SELECT 1 FROM signed_transaction_attempts a WHERE a.claim_id=r.id)
 AND NOT EXISTS(SELECT 1 FROM transactions t WHERE t.request_id=r.id)
)
BEGIN SELECT RAISE(ABORT, 'quarantine entry requires unchanged unsigned paused claim'); END;

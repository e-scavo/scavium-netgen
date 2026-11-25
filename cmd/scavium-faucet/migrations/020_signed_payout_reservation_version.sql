-- Iter2581: legacy claims must not be reinterpreted as semantically verified.
-- New claims created through the store are explicitly versioned at INSERT time.
ALTER TABLE requests ADD COLUMN signed_payout_reservation_version INTEGER NOT NULL DEFAULT 0 CHECK (signed_payout_reservation_version IN (0, 1));

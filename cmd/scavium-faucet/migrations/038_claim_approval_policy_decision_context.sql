-- Iter3309: preserve the actual accounting interval and wallet-proof branch.
-- Legacy snapshots receive NULL windows and false, never fabricated timestamps.
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN budget_window_start_3309 TEXT;
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN budget_window_end_3309 TEXT;
ALTER TABLE claim_approval_policy_snapshots_3300 ADD COLUMN wallet_challenge_verified_3309 INTEGER NOT NULL DEFAULT 0 CHECK(wallet_challenge_verified_3309 IN (0,1));

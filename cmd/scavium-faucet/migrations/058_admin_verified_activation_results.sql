CREATE TABLE IF NOT EXISTS admin_verified_activation_results (
    kind TEXT NOT NULL CHECK(kind IN ('token','campaign')),
    request_key TEXT NOT NULL,
    actor TEXT NOT NULL,
    target_id TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (kind, request_key)
);
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS admin_verified_activation_results_no_update BEFORE UPDATE ON admin_verified_activation_results BEGIN SELECT RAISE(ABORT, 'immutable activation receipt'); END;
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS admin_verified_activation_results_no_delete BEFORE DELETE ON admin_verified_activation_results BEGIN SELECT RAISE(ABORT, 'immutable activation receipt'); END;

-- Immutable receipts for atomic administrative registration decisions.
CREATE TABLE IF NOT EXISTS admin_registration_review_results (
 actor TEXT NOT NULL,
 request_key TEXT NOT NULL,
 registration_id TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('approved','rejected')),
 reason TEXT NOT NULL,
 created_at TEXT NOT NULL,
 PRIMARY KEY(actor,request_key)
);
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS admin_registration_review_receipt_no_update
BEFORE UPDATE ON admin_registration_review_results
BEGIN SELECT RAISE(ABORT,'registration review receipts are immutable'); END;
-- migration:single-statement
CREATE TRIGGER IF NOT EXISTS admin_registration_review_receipt_no_delete
BEFORE DELETE ON admin_registration_review_results
BEGIN SELECT RAISE(ABORT,'registration review receipts cannot be deleted'); END;

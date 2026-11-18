package sqlite

import (
	"context"
	"testing"
)

// A review inventory must not report trusted evidence when its signed journal
// has lost the physical envelope needed for later recovery or audit.
func TestReview931InventoryRejectsCorruptSignedEnvelope(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"signed_tx_text", `UPDATE signed_transaction_attempts SET signed_tx=CAST(signed_tx AS TEXT) WHERE claim_id=?`},
		{"signed_tx_empty", `UPDATE signed_transaction_attempts SET signed_tx=x'' WHERE claim_id=?`},
		{"sender_blob", `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB) WHERE claim_id=?`},
		{"prepared_blob", `UPDATE signed_transaction_attempts SET prepared_at=CAST(prepared_at AS BLOB) WHERE claim_id=?`},
		{"nonce_negative", `UPDATE signed_transaction_attempts SET nonce=-1 WHERE claim_id=?`},
		{"chain_zero", `UPDATE signed_transaction_attempts SET chain_id=0 WHERE claim_id=?`},
		{"nonce_blob", `UPDATE signed_transaction_attempts SET nonce=CAST(nonce AS BLOB) WHERE claim_id=?`},
		{"chain_blob", `UPDATE signed_transaction_attempts SET chain_id=CAST(chain_id AS BLOB) WHERE claim_id=?`},
		{"sender_empty", `UPDATE signed_transaction_attempts SET sender_address='' WHERE claim_id=?`},
		{"sender_nonhex", `UPDATE signed_transaction_attempts SET sender_address='0xzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz' WHERE claim_id=?`},
		{"sender_zero", `UPDATE signed_transaction_attempts SET sender_address='0x0000000000000000000000000000000000000000' WHERE claim_id=?`},
		{"hash_nonhex", `UPDATE signed_transaction_attempts SET tx_hash='0xzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz' WHERE claim_id=?`},
		{"prepared_noncanonical", `UPDATE signed_transaction_attempts SET prepared_at='2026-01-01 00:00:00' WHERE claim_id=?`},
		{"prepared_invalid", `UPDATE signed_transaction_attempts SET prepared_at='not-a-date' WHERE claim_id=?`},
		{"resolved_noncanonical", `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01 00:00:00' WHERE claim_id=?`},
		{"resolved_invalid", `UPDATE signed_transaction_attempts SET resolved_at='not-a-date' WHERE claim_id=?`},
		{"resolved_blob", `UPDATE signed_transaction_attempts SET resolved_at=CAST('2026-01-01T00:00:00Z' AS BLOB) WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, _, _ := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, tc.mutation, claim); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListManualReviews(ctx, 0, 10); err == nil {
				t.Fatalf("corrupt journal accepted: %+v", page)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout changed: %q %v", status, err)
			}
		})
	}
}

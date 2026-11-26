package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// The review write path must not mistake a BLOB claim for an absent journal.
func TestReview925MarkRejectsCorruptSignedIdentity(t *testing.T) {
	for _, mutation := range []struct{ name, query string }{
		{"claim_blob", `UPDATE signed_transaction_attempts SET claim_id=CAST(claim_id AS BLOB) WHERE claim_id=?`},
		{"hash_blob", `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB) WHERE claim_id=?`},
		{"signed_tx_text", `UPDATE signed_transaction_attempts SET signed_tx=CAST(signed_tx AS TEXT) WHERE claim_id=?`},
		{"nonce_text", `UPDATE signed_transaction_attempts SET nonce=-1 WHERE claim_id=?`},
		{"sender_blob", `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB) WHERE claim_id=?`},
		{"prepared_blob", `UPDATE signed_transaction_attempts SET prepared_at=CAST(prepared_at AS BLOB) WHERE claim_id=?`},
		{"prepared_noncanonical", `UPDATE signed_transaction_attempts SET prepared_at='2026-01-01 00:00:00' WHERE claim_id=?`},
		{"prepared_invalid", `UPDATE signed_transaction_attempts SET prepared_at='not-a-date' WHERE claim_id=?`},
		{"resolved_noncanonical", `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01 00:00:00' WHERE claim_id=?`},
		{"sender_zero", `UPDATE signed_transaction_attempts SET sender_address='0x0000000000000000000000000000000000000000' WHERE claim_id=?`},
		{"sender_nonhex", `UPDATE signed_transaction_attempts SET sender_address='0xzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz' WHERE claim_id=?`},
		{"hash_nonhex", `UPDATE signed_transaction_attempts SET tx_hash='0xzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz' WHERE claim_id=?`},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "review-925", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, claim, 2, *fence); err != nil {
				t.Fatal(err)
			}
			var id int64
			if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&id); err != nil {
				t.Fatal(err)
			}
			s.db.SetMaxOpenConns(1)
			if _, err = s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, mutation.query, claim); err != nil {
				// Immutable journal identity is now rejected at the SQLite boundary.
				if mutation.name == "resolved_noncanonical" {
					t.Fatal(err)
				}
				return
			}
			if _, err = s.db.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, id, *fence); err == nil {
				t.Fatal("corrupt journal authorized manual review")
			}
			var reviews int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&reviews); err != nil || reviews != 0 {
				t.Fatalf("review mutated: %d %v", reviews, err)
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout mutated: %q %v", status, err)
			}
		})
	}
}

func TestReview925InventoryRejectsCorruptJournalHash(t *testing.T) {
	s, claim, _, _ := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB) WHERE claim_id=?`, claim); err == nil {
		t.Fatal("immutable journal hash accepted corruption")
	}
	if page, err := s.ListManualReviews(ctx, 0, 10); err != nil || len(page) != 1 {
		t.Fatalf("rejected corruption damaged manual review: %+v %v", page, err)
	}
}

func TestReview925LegitimateJournalStillAccepted(t *testing.T) {
	s, claim, rid, _ := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	count, err := inspectReviewJournalIdentity925(ctx, tx, claim)
	if err != nil || count != 1 {
		t.Fatalf("valid journal count=%d err=%v", count, err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListManualReviews(ctx, 0, 10)
	if err != nil || len(page) != 1 || page[0].ID != rid {
		t.Fatalf("valid inventory: %+v %v", page, err)
	}
}

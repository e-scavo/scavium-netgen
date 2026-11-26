package sqlite

import (
	"context"
	"testing"
)

// Both operator projections must reject a journal that looks like a UTC
// timestamp to SQLite but is invalid or chronologically impossible.
func TestReview934RejectsSemanticJournalTimestampCorruption(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"prepared_invalid_calendar", `UPDATE signed_transaction_attempts SET prepared_at='2026-02-30T12:00:00Z' WHERE claim_id=?`},
		{"prepared_noncanonical_fraction", `UPDATE signed_transaction_attempts SET prepared_at='2026-01-01T00:00:00.000Z' WHERE claim_id=?`},
		{"resolved_invalid_calendar", `UPDATE signed_transaction_attempts SET resolved_at='2026-02-30T12:00:00Z' WHERE claim_id=?`},
		{"resolved_before_prepared", `UPDATE signed_transaction_attempts SET resolved_at='2000-01-01T00:00:00Z' WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, _, _ := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, tc.mutation, claim); err == nil && tc.name != "resolved_invalid_calendar" {
				t.Fatal("immutable or chronologically invalid journal mutation unexpectedly accepted")
			}
			// The database now rejects these fixtures before either operator projection.
			// Verify that the rejected write preserves the readable original journal.
			if _, err := s.ListManualReviews(ctx, 0, 10); tc.name == "resolved_invalid_calendar" {
				if err == nil {
					t.Fatal("invalid calendar date accepted by review inventory")
				}
				tx, txErr := s.db.BeginTx(ctx, nil)
				if txErr != nil {
					t.Fatal(txErr)
				}
				defer tx.Rollback()
				if _, err := inspectReviewJournalIdentity925(ctx, tx, claim); err == nil {
					t.Fatal("invalid calendar date accepted by authorization preflight")
				}
			} else if err != nil {
				t.Fatalf("rejected mutation damaged review inventory: %v", err)
			}

			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout changed: %q %v", status, err)
			}
		})
	}
}

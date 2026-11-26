package sqlite

import (
	"context"
	"testing"
)

// The Go RFC3339 parser accepts year zero, but signed faucet journal events
// cannot predate the EVM era. Both operator-facing paths must fail closed.
func TestReview935RejectsPreEVMJournalDates(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"prepared_year_zero", `UPDATE signed_transaction_attempts SET prepared_at='0000-01-01T00:00:00Z' WHERE claim_id=?`},
		{"resolved_year_zero", `UPDATE signed_transaction_attempts SET resolved_at='0000-01-01T00:00:00Z' WHERE claim_id=?`},
		{"prepared_pre_evm", `UPDATE signed_transaction_attempts SET prepared_at='1999-12-31T23:59:59Z' WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, _, _ := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, tc.query, claim); err != nil {
				// Immutable signed journal rejects corruption at write time.
				return
			}
			if rows, err := s.ListManualReviews(ctx, 0, 10); err == nil {
				t.Fatalf("corrupt journal accepted: %+v", rows)
			}
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := inspectReviewJournalIdentity925(ctx, tx, claim); err == nil {
				t.Fatal("corrupt journal authorized")
			}
		})
	}
}

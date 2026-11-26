package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

func TestReview936InventoryRejectsBlobAndMissingPayout(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"blob-status", `UPDATE requests SET status=x'73656e64696e67' WHERE id=?`},
		{"missing-request", `DELETE FROM requests WHERE id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, _, _ := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if tc.name == "missing-request" {
				// Out-of-band corruption is the only way to create an orphan
				// when foreign keys are enabled in normal operation.
				s.db.SetMaxOpenConns(1)
				if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
					t.Fatal(err)
				}
				defer s.db.ExecContext(context.Background(), `PRAGMA foreign_keys=ON`)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation, claim); err != nil {
				// Versioned claim with a signed journal cannot be deleted.
				if tc.name == "missing-request" {
					return
				}
				t.Fatal(err)
			}
			if page, err := s.ListManualReviews(ctx, 0, 10); err == nil {
				t.Fatalf("corrupt payout accepted: %+v", page)
			}
		})
	}
}

func TestReview936AuthorizationRejectsBlobPayoutStatus(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "status-936", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, claim, 2, *token); err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err := s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=x'73656e64696e67' WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkSendingForManualReview(ctx, oid, *token); err == nil {
		t.Fatal("BLOB payout status authorized manual review")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected review rows=%d err=%v", count, err)
	}
}

package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

func TestManualReviewRecordsUncertainObservationWithoutPayoutMutation272(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "reviewer", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
		t.Fatal(err)
	}
	var observationID int64
	if err = s.db.QueryRowContext(ctx, `SELECT id FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observationID); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, observationID, *fence); err != nil {
		t.Fatal(err)
	}
	var decision, status string
	if err = s.db.QueryRowContext(ctx, `SELECT decision FROM reconciliation_reviews WHERE observation_id=?`, observationID).Scan(&decision); err != nil || decision != "manual_review_required" {
		t.Fatalf("decision %q: %v", decision, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %q: %v", status, err)
	}
	if err = s.MarkSendingForManualReview(ctx, observationID, *fence); err == nil {
		t.Fatal("duplicate review accepted")
	}
}

func TestManualReviewRejectsRevokedFenceAndResolvedJournal273(t *testing.T) {
	for _, tc := range []string{"revoked", "resolved", "changed-state", "confirmed"} {
		t.Run(tc, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "reviewer", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
				t.Fatal(err)
			}
			var observationID int64
			if err = s.db.QueryRowContext(ctx, `SELECT id FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observationID); err != nil {
				t.Fatal(err)
			}
			switch tc {
			case "revoked":
				err = s.ReleaseReconciliationFence(ctx, *fence)
			case "resolved":
				_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, time.Now().UTC().Format(time.RFC3339Nano), id)
			case "changed-state":
				_, err = s.db.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=?`, id)
			case "confirmed":
				_, err = s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET confirmed=1 WHERE id=?`, observationID)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, observationID, *fence); err == nil {
				t.Fatal("accepted invalid review")
			}
			var n int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("reviews %d: %v", n, err)
			}
		})
	}
}

// Iterations 275-278: review evidence must belong to the current owner,
// retain physical SQLite types, and never be superseded by a later observation.
func TestManualReviewRejectsOwnerMismatch275(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "reviewer", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f); err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT id FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE reconciliation_observations SET fence_owner='different' WHERE id=?`, oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err == nil {
		t.Fatal("accepted foreign observation")
	}
}
func TestManualReviewRejectsSupersededObservation276(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "reviewer", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *f); err != nil {
		t.Fatal(err)
	}
	var old int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *f); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, old, *f); err == nil {
		t.Fatal("accepted superseded observation")
	}
	var newest int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&newest); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, newest, *f); err != nil {
		t.Fatal(err)
	}
}
func TestManualReviewRejectsCorruptObservation277(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"blob-hash", `UPDATE reconciliation_observations SET tx_hash=x'0102'`},
		{"blob-owner", `UPDATE reconciliation_observations SET fence_owner=x'0102'`},
		{"blob-date", `UPDATE reconciliation_observations SET observed_at=x'0102'`},
		{"bad-date", `UPDATE reconciliation_observations SET observed_at='invalid'`},
		{"future-date", `UPDATE reconciliation_observations SET observed_at='2999-01-01T00:00:00Z'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			f, err := s.AcquireReconciliationFence(ctx, "reviewer", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f); err != nil {
				t.Fatal(err)
			}
			var oid int64
			if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(tc.sql); err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, oid, *f); err == nil {
				t.Fatal("accepted corrupt observation")
			}
			var n int
			if err = s.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("unexpected reviews %d: %v", n, err)
			}
		})
	}
}

package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter2220: preserving the number and IDs of prior reviews is insufficient:
// an AFTER INSERT trigger can mutate the historical decision in place.
func TestReview2220RejectsMutationOfPriorEvidence(t *testing.T) {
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
	var first int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&first); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, first, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *f); err != nil {
		t.Fatal(err)
	}
	var second int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&second); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER review2220 AFTER INSERT ON reconciliation_reviews BEGIN UPDATE reconciliation_reviews SET decision='altered' WHERE id<>NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, second, *f); err == nil {
		t.Fatal("historical mutation accepted")
	}
	var count int
	var decision string
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*),MIN(decision) FROM reconciliation_reviews`).Scan(&count, &decision); err != nil || count != 1 || decision != "manual_review_required" {
		t.Fatalf("rollback: %d %q %v", count, decision, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER review2220`); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, second, *f); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("retry: %d %v", count, err)
	}
}

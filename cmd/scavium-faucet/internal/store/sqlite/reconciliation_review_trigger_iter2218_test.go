package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter2218: preserving the requested review is not sufficient when a trigger
// inserts an additional, unauthorized review for another observation.
func TestReview2218RejectsInjectedAdditionalReview(t *testing.T) {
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
	if err = s.db.QueryRowContext(ctx, `SELECT id FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER review2218 AFTER INSERT ON reconciliation_reviews BEGIN
 INSERT INTO reconciliation_reviews(observation_id,claim_id,tx_hash,fence_generation,decision,recorded_at)
 VALUES(NEW.observation_id+10000,'forged','0xforged',NEW.fence_generation,'manual_review_required',NEW.recorded_at); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err == nil {
		t.Fatal("unauthorized extra review accepted")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial review inventory: %d %v", count, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER review2218`); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("retry count: %d %v", count, err)
	}
}

// Iter2219: a trigger can delete an older review while inserting a new one.
// Counting only the total delta would accept this loss of audit history.
func TestReview2219RejectsDeletionOfPriorReview(t *testing.T) {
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
	if second <= first {
		t.Fatal("no second observation")
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER review2219 AFTER INSERT ON reconciliation_reviews BEGIN DELETE FROM reconciliation_reviews WHERE observation_id<>NEW.observation_id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, second, *f); err == nil {
		t.Fatal("prior audit deletion accepted")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("history changed: %d %v", count, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER review2219`); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, second, *f); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("history after retry: %d %v", count, err)
	}
}

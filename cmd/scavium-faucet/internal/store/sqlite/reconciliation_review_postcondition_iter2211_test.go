package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

func TestReview2210RejectsMissingStoreAndContext(t *testing.T) {
	var absent *Store
	if err := absent.MarkSendingForManualReview(context.Background(), 1, ReconciliationFence{}); err == nil {
		t.Fatal("nil store accepted")
	}
	s, id := setupSendingRPC235(t)
	defer s.Close()
	_ = id
	if err := s.MarkSendingForManualReview(nil, 1, ReconciliationFence{}); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.MarkSendingForManualReview(ctx, 1, ReconciliationFence{}); err == nil {
		t.Fatal("cancelled context accepted")
	}
}

func TestReview2211RejectsSilentlyDeletedOrIgnoredInsert(t *testing.T) {
	for _, mode := range []string{"after-delete", "before-ignore"} {
		t.Run(mode, func(t *testing.T) {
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
			sql := `CREATE TRIGGER review2211 AFTER INSERT ON reconciliation_reviews BEGIN DELETE FROM reconciliation_reviews WHERE observation_id=NEW.observation_id; END`
			if mode == "before-ignore" {
				sql = `CREATE TRIGGER review2211 BEFORE INSERT ON reconciliation_reviews BEGIN SELECT RAISE(IGNORE); END`
			}
			if _, err = s.db.ExecContext(ctx, sql); err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, oid, *f); err == nil {
				t.Fatal("silently missing review accepted")
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("reviews %d: %v", count, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER review2211`); err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
				t.Fatalf("recovery: %v", err)
			}
		})
	}
}

// Iter2212: a trigger may retain the row but silently change its operator
// decision or proof identity. Both are rejected before committing.
func TestReview2212RejectsMutatedProof(t *testing.T) {
	for _, field := range []string{"decision", "hash", "generation"} {
		t.Run(field, func(t *testing.T) {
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
			mutation := `decision='incorrect'`
			if field == "hash" {
				mutation = `tx_hash='0xdeadbeef'`
			}
			if field == "generation" {
				mutation = `fence_generation=999999`
			}
			query := `CREATE TRIGGER review2212 AFTER INSERT ON reconciliation_reviews BEGIN UPDATE reconciliation_reviews SET ` + mutation + ` WHERE observation_id=NEW.observation_id; END`
			if _, err = s.db.ExecContext(ctx, query); err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, oid, *f); err == nil {
				t.Fatal("mutated review proof accepted")
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("reviews %d: %v", count, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER review2212`); err != nil {
				t.Fatal(err)
			}
			if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
				t.Fatalf("recovery: %v", err)
			}
		})
	}
}

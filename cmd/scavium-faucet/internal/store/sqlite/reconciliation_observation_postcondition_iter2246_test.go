package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// A successful outer INSERT is not evidence that the row survived a trigger.
// The failed transaction must roll back, and a legitimate operator must be
// able to persist the same diagnostic evidence after removing the trigger.
func TestObservation2246RejectsDeletedOrMutatedDurableEvidence(t *testing.T) {
	for _, tc := range []struct{ name, trigger string }{
		{"deleted", `CREATE TRIGGER observation2246 AFTER INSERT ON reconciliation_observations BEGIN DELETE FROM reconciliation_observations WHERE id=NEW.id; END`},
		{"wrong-claim", `CREATE TRIGGER observation2246 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_observations SET claim_id='forged' WHERE id=NEW.id; END`},
		{"wrong-owner", `CREATE TRIGGER observation2246 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_observations SET fence_owner='forged' WHERE id=NEW.id; END`},
		{"wrong-receipt", `CREATE TRIGGER observation2246 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_observations SET receipt_found=1 WHERE id=NEW.id; END`},
		{"bad-time", `CREATE TRIGGER observation2246 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_observations SET observed_at='not-a-time' WHERE id=NEW.id; END`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "observation2246", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, tc.trigger); err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err == nil {
				t.Fatal("corrupted observation was accepted")
			}
			var n int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("rollback failed, count=%d err=%v", n, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER observation2246`); err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
				t.Fatalf("legitimate recovery failed: %v", err)
			}
		})
	}
}

// Iter2247: a trigger may revoke the lease while the observation is inserted.
// The final transactional authority check must reject the whole write, not
// leave an observation attributed to an operator that no longer owns the lease.
func TestObservation2247RejectsLeaseRevokedDuringInsert(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "observation2247", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER observation2247 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_fence SET generation=generation+1,owner='successor' WHERE id=1; END`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err == nil {
		t.Fatal("revoked lease accepted")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("observation was not rolled back: count=%d err=%v", count, err)
	}
	var generation int64
	if err = s.db.QueryRowContext(ctx, `SELECT generation FROM reconciliation_fence WHERE id=1`).Scan(&generation); err != nil || generation != fence.Generation {
		t.Fatalf("fence mutation was not rolled back: generation=%d err=%v", generation, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER observation2247`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
		t.Fatalf("legitimate owner could not resume: %v", err)
	}
}

// Iter2248: an observation INSERT must not succeed if a trigger alters the
// signed journal after its pre-insert validation. Both mutations roll back.
func TestObservation2248RejectsJournalChangedDuringInsert(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"signed-bytes", `UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE claim_id=NEW.claim_id`},
		{"request-state", `UPDATE requests SET status='failed' WHERE id=NEW.claim_id`},
		{"request-time", `UPDATE requests SET updated_at='2020-01-01T00:00:00Z' WHERE id=NEW.claim_id`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "observation2248", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER observation2248 AFTER INSERT ON reconciliation_observations BEGIN `+tc.mutation+`; END`); err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err == nil {
				t.Fatal("mutated journal accepted")
			}
			var n int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("observation persisted: %d %v", n, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER observation2248`); err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
				t.Fatalf("rollback did not restore journal: %v", err)
			}
		})
	}
}

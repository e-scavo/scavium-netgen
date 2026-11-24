package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2249/2250: a trigger must not forge the observation instant or
// manufacture additional evidence for one RPC inspection. Every rejection
// must roll back both the original insert and the trigger's side effects.
func TestObservation2249And2250RejectForgedOrDuplicatedEvidence(t *testing.T) {
	cases := []struct{ name, trigger string }{
		{"forged-canonical-time", `CREATE TRIGGER obs2250 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_observations SET observed_at='2020-01-01T00:00:00Z' WHERE id=NEW.id; END`},
		{"equivalent-time-different-encoding", `CREATE TRIGGER obs2250 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_observations SET observed_at=replace(NEW.observed_at,'Z','+00:00') WHERE id=NEW.id; END`},
		{"duplicate-observation", `CREATE TRIGGER obs2250 AFTER INSERT ON reconciliation_observations WHEN NEW.fence_owner='observation2250' BEGIN INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(NEW.claim_id,NEW.tx_hash,NEW.fence_generation,'duplicate',NEW.receipt_found,NEW.confirmed,NEW.reverted,NEW.observed_at); END`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "observation2250", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.trigger); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err == nil {
				t.Fatal("forged observation accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("rollback failed: count=%d err=%v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER obs2250`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
				t.Fatalf("legitimate observation failed: %v", err)
			}
		})
	}
}

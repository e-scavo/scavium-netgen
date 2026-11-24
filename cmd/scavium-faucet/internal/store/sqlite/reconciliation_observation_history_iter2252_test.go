package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"strconv"
	"testing"
	"time"
)

// Iter2252: a trigger may rewrite a historical row without changing its ID
// or the net observation count. The entire new observation must roll back.
func TestObservation2252RejectsHistoricalInPlaceRewrite(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "observation2252", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err != nil {
		t.Fatal(err)
	}
	var oldID int64
	var original string
	if err := s.db.QueryRowContext(ctx, `SELECT id,fence_owner FROM reconciliation_observations LIMIT 1`).Scan(&oldID, &original); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER observation2252 AFTER INSERT ON reconciliation_observations WHEN NEW.id > `+itoaObservation2252(oldID)+` BEGIN UPDATE reconciliation_observations SET fence_owner='forged-owner' WHERE id=`+itoaObservation2252(oldID)+`; END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err == nil {
		t.Fatal("historical rewrite accepted")
	}
	var count int
	var persisted string
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("rollback count=%d err=%v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT fence_owner FROM reconciliation_observations WHERE id=?`, oldID).Scan(&persisted); err != nil || persisted != original {
		t.Fatalf("historical evidence mutated: %q %v", persisted, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2252`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, id, 2, *fence); err != nil {
		t.Fatalf("legitimate continuation: %v", err)
	}
}

func itoaObservation2252(n int64) string { return strconv.FormatInt(n, 10) }

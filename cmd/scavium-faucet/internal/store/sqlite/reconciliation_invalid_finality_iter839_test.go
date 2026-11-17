package sqlite

import (
	"context"
	"math"
	"testing"
	"time"
)

// An impossible finality threshold must be rejected at the operator boundary,
// without any RPC read or diagnostic observation. SQLite stores confirmations
// as signed int64, so accepting a larger uint64 is not representable.
func TestFencedRecovery839RejectsUnrepresentableFinality(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "finality-839", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, uint64(math.MaxInt64)+1, *fence); err == nil {
		t.Fatal("accepted a finality threshold beyond SQLite integer range")
	}
	var observations, confirmations int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if observations != 0 || confirmations != 0 || rpc.sends != 0 {
		t.Fatalf("invalid finality mutated state: observations=%d confirmations=%d sends=%d", observations, confirmations, rpc.sends)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err != nil {
		t.Fatalf("valid finality rejected: %v", err)
	}
}
